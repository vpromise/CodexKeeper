package board

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"cpa-usage-keeper/internal/config"
	"cpa-usage-keeper/internal/entities"
	"cpa-usage-keeper/internal/repository"
)

func TestCustomerFileOnlyContainsDisplayFields(t *testing.T) {
	db, err := repository.OpenDatabase(config.Config{SQLitePath: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatal(err)
	}
	sql, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()
	const private = "do-not-export@example.invalid"
	plan := "max-20x"
	rows := []entities.UsageIdentity{
		{ID: 2, Type: "claude", Provider: "Claude", AuthType: 1, Identity: "private-index", Name: "abcsecret@gmail.com", Alias: new(private), FilePath: new("/private/accounts/" + private), Note: new("secret-note"), ObservedPlan: &plan, PlanObservedAtNS: new(int64(1234)), TotalTokens: 1234567},
		{ID: 1, Type: "codex", Provider: private, AuthType: 2, Identity: "private-index", LookupKey: "secret-key", Name: private},
		{ID: 3, Type: "codex", AuthType: 1, Identity: "inactive", Disabled: new(true)},
		{ID: 4, Type: "codex", AuthType: 1, Identity: "removed", IsDeleted: true},
		{ID: 5, Type: "codex", AuthType: 1, Identity: "idle", PlanType: new("<script>" + private + "</script>")},
		{ID: 6, Type: "unsupported", AuthType: 1, Identity: "legacy"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	events := []entities.UsageEvent{
		{AuthType: "oauth", AuthIndex: "private-index", Timestamp: now.Add(-time.Minute), Source: private, APIGroupKey: "sk-never-export", RequestID: "request-private"},
		{AuthType: "apikey", AuthIndex: "private-index", Timestamp: now.Add(-time.Minute), Failed: true},
		{AuthType: "oauth", AuthIndex: "private-index", Timestamp: now.Add(-6 * time.Hour), Failed: true},
	}
	if err := db.Create(&events).Error; err != nil {
		t.Fatal(err)
	}
	cache, err := repository.NewUsageRecentEventCache(db, repository.UsageRecentEventCacheOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()
	dir := t.TempDir()
	if err := refresh(t.Context(), db, cache, dir, []string{"https://second.example.org"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, filename)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	html := string(raw)
	for _, bad := range []string{private, "abcsecret", "do-***", "secret-", "private-index", "sk-never", "request-private", "/private/", "#003", "#004", "#006", "/api/", "<script", "ZgotmplZ"} {
		if strings.Contains(html, bad) {
			t.Errorf("unsafe or ineligible field %q appeared", bad)
		}
	}
	for _, want := range []string{"abc***@gmail.com", "Codex #001", "Claude #002", "Codex #005", "Max 20×", "1,234,567", "50.0%", "100%", "0.0%", "—", `href="https://second.example.org"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Count(html, `class="idle" title=`) != 88 || strings.Count(html, `class="failed" title=`) != 1 || strings.Count(html, `class="ok" title=`) != 1 {
		t.Fatal("account health buckets are missing or conflated")
	}
	info, err := os.Stat(path)
	if err != nil || runtime.GOOS != "windows" && info.Mode().Perm()&0007 != 0 {
		t.Fatalf("snapshot should not be world readable: %v %v", info, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := publish(ctx, dir, snapshot{}); err == nil {
		t.Fatal("canceled snapshot replaced previous file")
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != html {
		t.Fatal("previous snapshot lost")
	}
	if err := refresh(t.Context(), db, (*repository.UsageRecentEventCache)(nil), dir, nil); err == nil {
		t.Fatal("unavailable cache shown as idle")
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("temporary files left: %v %v", files, err)
	}
}

func TestEmptyBoardAndRounding(t *testing.T) {
	dir := t.TempDir()
	if err := publish(t.Context(), dir, snapshot{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, filename))
	if err != nil || !strings.Contains(string(data), "暂无启用的账号") || strings.Contains(string(data), "<nav") {
		t.Fatal("invalid empty state")
	}
	if percent(99999, 100000) != ">99.9%" || percent(0, 0) != "—" {
		t.Fatal("incorrect success rate")
	}
}

func TestCustomerMaskedEmail(t *testing.T) {
	for raw, want := range map[string]string{
		"abcdef@gmail.com": "abc***@gmail.com", "ab+work@EXAMPLE.org": "a***@example.org",
		"abc@example.org": "ab***@example.org", "xy@example.org": "x***@example.org", "z@example.org": "***@example.org",
		" alias <abc@example.org> ": "", "example.invalid": "", "x@y": "", "x@bad..mail.com": "",
		"alice@gmail.com.json": "", "abc@foo.com/secret": "", "a@x.test@other.org": "", "bad@a-.com": "",
		"\nabc@example.org": "", "abc..xyz@example.org": "", "abc@foo.invalid\r\n": "", "<b>@example.org": "",
	} {
		if got := maskedEmail(raw); got != want {
			t.Errorf("maskedEmail(%q) = %q, want %q", raw, got, want)
		}
	}
}
