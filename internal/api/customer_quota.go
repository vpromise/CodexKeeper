package api

import (
	"net/http"
	"time"

	"cpa-usage-keeper/internal/entities"
	"cpa-usage-keeper/internal/quota"
	"github.com/gin-gonic/gin"
)

// Never serialize the original cache. It can contain raw upstream responses,
// reset grants, profile identifiers, file names and provider error messages.
func customerQuotaRows(rows []quota.QuotaRow) []quota.QuotaRow {
	out := make([]quota.QuotaRow, 0, len(rows))
	for _, r := range rows {
		switch r.Key {
		case "five_hour", "seven_day", "seven_day_oauth_apps", "seven_day_opus", "seven_day_sonnet", "seven_day_cowork", "iguana_necktie", "extra_usage", "rate_limit.primary_window", "rate_limit.secondary_window", "code_review_rate_limit.primary_window", "code_review_rate_limit.secondary_window":
		default:
			continue
		}
		x := quota.QuotaRow{Key: r.Key,
			Used:              r.Used,
			Limit:             r.Limit,
			Remaining:         r.Remaining,
			UsedPercent:       r.UsedPercent,
			RemainingFraction: r.RemainingFraction,
			Allowed:           r.Allowed,
			LimitReached:      r.LimitReached,
			ResetAfterSeconds: r.ResetAfterSeconds,
			WindowUsageTokens: r.WindowUsageTokens,
			WindowUsageCost:   r.WindowUsageCost}
		switch r.Label {
		case "5h", "Weekly", "Monthly", "Window", "7d OAuth Apps", "7d Opus", "7d Sonnet", "7d Cowork", "Iguana Necktie", "Extra Usage", "Code Review 5h", "Code Review Weekly", "Code Review Monthly", "Primary", "Secondary":
			x.Label = r.Label
		}
		switch r.Scope {
		case "window", "model", "extra_usage", "code_review":
			x.Scope = r.Scope
		}
		if r.Window != nil {
			x.Window = &quota.QuotaWindow{Duration: r.Window.Duration, Seconds: r.Window.Seconds}
			switch r.Window.Unit {
			case "hour", "day", "week", "month", "second", "minute":
				x.Window.Unit = r.Window.Unit
			}
		}
		if _, err := time.Parse(time.RFC3339Nano, r.ResetAt); err == nil {
			x.ResetAt = r.ResetAt
		}
		out = append(out, x)
	}
	return out
}

func (v customerDashboard) cached(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
	var req quotaRequest
	if c.ShouldBindJSON(&req) != nil || len(req.AuthIndexes) == 0 || len(req.AuthIndexes) > 200 {
		c.Status(400)
		return
	}
	a, ok := v.directory(c)
	if !ok {
		return
	}
	refs := map[string]string{}
	var indices []string
	for _, ref := range req.AuthIndexes {
		x, found := a.byID[ref]
		if !found || x.AuthType != entities.UsageIdentityAuthTypeAuthFile || x.Identity == "" {
			c.Status(404)
			return
		}
		refs[x.Identity] = ref
		indices = append(indices, x.Identity)
	}
	data, err := v.quota.GetCachedQuota(c.Request.Context(), quota.CacheRequest{AuthIndexes: indices})
	if err != nil {
		c.Status(500)
		return
	}
	out := quota.CacheResponse{Items: []quota.CachedQuotaItem{}}
	for _, it := range data.Items {
		ref, ok := refs[it.AuthIndex]
		if !ok {
			continue
		}
		x := quota.CachedQuotaItem{AuthIndex: ref, RefreshedAt: it.RefreshedAt, ExpiresAt: it.ExpiresAt, HTTPStatusCode: it.HTTPStatusCode}
		switch it.Status {
		case quota.RefreshTaskStatusCompleted:
			if it.Quota == nil {
				continue
			}
			x.Status = it.Status
			x.Quota = &quota.CheckResponse{ID: ref, Subscription: publicPlan(it.Quota.Subscription), Quota: customerQuotaRows(it.Quota.Quota)}
		case quota.RefreshTaskStatusFailed:
			x.Status = it.Status
			x.Error = "Quota unavailable"
		default:
			continue
		}
		out.Items = append(out.Items, x)
	}
	c.JSON(200, out)
}

func (v customerDashboard) history(c *gin.Context) {
	a, ok := v.directory(c)
	if !ok {
		return
	}
	x, ok := a.byID[c.Param("auth_index")]
	if !ok || x.AuthType != entities.UsageIdentityAuthTypeAuthFile || x.Identity == "" {
		c.Status(404)
		return
	}
	req := quota.CodexQuotaHistoryRequest{AuthIndex: x.Identity}
	if role, ok := c.GetQuery("window_role"); ok {
		if role != "primary" && role != "secondary" {
			c.Status(400)
			return
		}
		req.WindowRole = &role
	}
	// Only numeric cycle usage, time ranges and window roles are returned here.
	rows, err := v.quota.GetCodexQuotaHistory(c.Request.Context(), req)
	if err != nil {
		c.Status(404)
		return
	}
	c.JSON(200, rows)
}
