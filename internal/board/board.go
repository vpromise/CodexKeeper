// Package board renders a stand-alone, shareable status page. The public
// web server needs just the generated file, never access to Keeper's API.
package board

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cpa-usage-keeper/internal/entities"
	"cpa-usage-keeper/internal/providers"
	"cpa-usage-keeper/internal/quota"
	"cpa-usage-keeper/internal/repository"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const filename = "keeper-status.html"

//go:embed status.html
var markup string
var page = template.Must(template.New("board").Parse(markup))

// Do not pass entities, quota payloads, free-form labels or server errors to the template.
type account struct {
	Number                                 int64
	Provider, Plan, Requests, Rate, Tokens string
	Bars                                   []string
}
type snapshot struct {
	Generated               string
	Sites                   []string
	Accounts                []account
	Requests, Success, Rate string
}

func percent(success, total int64) string {
	if total == 0 {
		return "—"
	}
	if success > 0 && float64(success)/float64(total) < 0.0005 {
		return "<0.1%"
	}
	if success == total {
		return "100%"
	}
	if success > 0 && float64(success)/float64(total) >= 0.9995 {
		return ">99.9%"
	}
	return fmt.Sprintf("%.1f%%", float64(success)*100/float64(total))
}

func number(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func planLabel(row entities.UsageIdentity) string {
	if sub := quota.ResolveIdentitySubscription(row); sub != nil {
		// Unknown Codex plans can contain arbitrary upstream text.
		switch sub.Plan {
		case "free":
			return "Free"
		case "plus":
			return "Plus"
		case "team":
			return "Team"
		case "enterprise":
			return "Enterprise"
		case "pro":
			return "Pro"
		case "pro-5x":
			return "Pro 5×"
		case "pro-20x":
			return "Pro 20×"
		case "max":
			return "Max"
		case "max-5x":
			return "Max 5×"
		case "max-20x":
			return "Max 20×"
		}
	}
	return ""
}

type healthReader interface {
	CredentialHealth(string, string, time.Time) (repository.CredentialHealthSnapshot, bool)
}

func build(rows []entities.UsageIdentity, cache healthReader, now time.Time, sites []string) (snapshot, error) {
	out := snapshot{Generated: now.Format("2006-01-02 15:04:05 -07:00"), Sites: sites}
	var requests, success int64
	for _, row := range rows {
		if row.IsDeleted || row.Disabled != nil && *row.Disabled || row.ID <= 0 || strings.TrimSpace(row.Identity) == "" {
			continue
		}
		var provider, kind string
		switch providers.Normalize(row.Type) {
		case "codex":
			provider = "Codex"
		case "claude":
			provider = "Claude"
		default:
			continue
		}
		// For native API-key identities Provider is a free-form display name.
		if p := providers.Normalize(row.Provider); row.AuthType == entities.UsageIdentityAuthTypeAuthFile && p != "" && p != providers.Normalize(row.Type) {
			continue
		}
		switch row.AuthType {
		case entities.UsageIdentityAuthTypeAuthFile:
			kind = "oauth"
		case entities.UsageIdentityAuthTypeAIProvider:
			kind = "apikey"
		default:
			continue
		}
		health, ok := cache.CredentialHealth(kind, row.Identity, now)
		if !ok {
			return snapshot{}, errors.New("health cache unavailable")
		}
		total := health.TotalSuccess + health.TotalFailure
		a := account{Number: row.ID, Provider: provider, Plan: planLabel(row), Requests: number(total), Rate: percent(health.TotalSuccess, total), Tokens: number(row.TotalTokens)}
		for _, b := range health.Buckets {
			state := "idle"
			switch {
			case b.Failure > 0 && b.Success == 0:
				state = "failed"
			case b.Failure > 0:
				state = "mixed"
			case b.Success > 0:
				state = "ok"
			}
			a.Bars = append(a.Bars, state)
		}
		requests += total
		success += health.TotalSuccess
		out.Accounts = append(out.Accounts, a)
	}
	sort.Slice(out.Accounts, func(i, j int) bool { return out.Accounts[i].Number < out.Accounts[j].Number })
	out.Requests, out.Success, out.Rate = number(requests), number(success), percent(success, requests)
	return out, nil
}

// Replace only our own snapshot. A broken render never serves a half-written file.
func publish(ctx context.Context, dir string, data snapshot) error {
	file, err := os.CreateTemp(dir, ".keeper-board-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err = page.Execute(file, data); err != nil {
		return err
	}
	if err = file.Chmod(0640); err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(dir, filename))
}

func refresh(ctx context.Context, db *gorm.DB, cache healthReader, dir string, sites []string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var rows []entities.UsageIdentity
	// Explicit projection keeps email, alias, lookup keys, paths and notes out of this read.
	if err := db.WithContext(ctx).Select("id, identity, auth_type, type, provider, total_tokens, plan_type, observed_plan, plan_observed_at_ns").
		Where("is_deleted = ? AND (disabled IS NULL OR disabled = ?)", false, false).Find(&rows).Error; err != nil {
		return err
	}
	data, err := build(rows, cache, time.Now(), sites)
	if err != nil {
		return err
	}
	return publish(ctx, dir, data)
}

func Run(ctx context.Context, db *gorm.DB, cache *repository.UsageRecentEventCache, dir string, sites []string) {
	if dir == "" {
		return
	}
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if err := refresh(ctx, db, cache, dir, sites); err != nil && ctx.Err() == nil {
			logrus.WithError(err).Warn("customer board update failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
