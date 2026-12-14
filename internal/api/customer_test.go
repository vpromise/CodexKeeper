package api

import (
	"context"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"cpa-usage-keeper/internal/entities"
	"cpa-usage-keeper/internal/quota"
	repo "cpa-usage-keeper/internal/repository/dto"
	"cpa-usage-keeper/internal/service"
	dto "cpa-usage-keeper/internal/service/dto"
)

const canary = "private-MUST-NOT-LEAK"
const address = "alphaprivate@example.invalid"

type viewFixture struct {
	service.UsageIdentityProvider
	service.UsageProvider
}

func fixtureUser() entities.UsageIdentity {
	return entities.UsageIdentity{ID: 7,
		Name:             address,
		Alias:            new(canary),
		AuthType:         1,
		Type:             "claude",
		Identity:         canary,
		FileName:         new(canary),
		FilePath:         new(canary),
		Note:             new(canary),
		LookupKey:        canary,
		Prefix:           canary,
		ObservedPlan:     new("max-20x"),
		PlanObservedAtNS: new(int64(10)),
		TotalTokens:      339}
}

func (v viewFixture) ListActiveUsageIdentities(context.Context) ([]entities.UsageIdentity, error) {
	disabled := fixtureUser()
	disabled.ID = 8
	disabled.Disabled = new(true)
	return []entities.UsageIdentity{fixtureUser(), disabled}, nil
}

func (v viewFixture) ListActiveUsageIdentitiesPage(_ context.Context, r service.ListUsageIdentitiesRequest) (service.ListUsageIdentitiesResponse, error) {
	if r.ActiveOnly == nil || !*r.ActiveOnly {
		panic("disabled accounts requested")
	}
	return service.ListUsageIdentitiesResponse{Items: []entities.UsageIdentity{fixtureUser()}, Total: 1}, nil
}

func (v viewFixture) GetUsageIdentity(_ context.Context, id int64) (service.UsageIdentityDetail, error) {
	x := fixtureUser()
	x.IsDeleted = id != 7
	return service.UsageIdentityDetail{Identity: x}, nil
}

func (v viewFixture) GetCachedQuota(_ context.Context, r quota.CacheRequest) (quota.CacheResponse, error) {
	if len(r.AuthIndexes) != 1 || r.AuthIndexes[0] != canary {
		panic("raw request from client")
	}
	return quota.CacheResponse{Items: []quota.CachedQuotaItem{{Status: quota.RefreshTaskStatusCompleted,
		AuthIndex:         canary,
		FileName:          new(canary),
		Error:             canary,
		UpstreamResponses: []quota.UpstreamResponse{{Body: canary}},
		Quota: &quota.CheckResponse{ID: canary,
			Subscription: &quota.SubscriptionInfo{Provider: "claude",
				Plan:     "max-20x",
				TierName: canary},
			ClaudeResetGrants: &quota.ClaudeResetGrantStatus{IneligibleReason: canary},
			Quota: []quota.QuotaRow{{Key: "five_hour",
				Label:            "5h",
				UsedPercent:      new(41.5),
				GroupDescription: canary}, {Key: canary,
				Label: canary}}}}}}, nil
}

func (v viewFixture) GetCodexQuotaHistory(_ context.Context, r quota.CodexQuotaHistoryRequest) (quota.CodexQuotaHistoryResponse, error) {
	if r.AuthIndex != canary {
		panic("not resolved")
	}
	return quota.CodexQuotaHistoryResponse{GeneratedAt: time.Now()}, nil
}

func (v viewFixture) ListUsageEvents(_ context.Context, r dto.UsageFilter) (*dto.UsageEventsPage, error) {
	if r.AuthIndex != canary || r.AuthType != "oauth" {
		panic("unscoped credential events")
	}
	return &dto.UsageEventsPage{Events: []dto.UsageEventRecord{{ID: 17,
		AuthIndex:       canary,
		Model:           "claude-test",
		ModelAlias:      canary,
		ResponseModel:   canary,
		ReasoningEffort: canary,
		ServiceTier:     canary,
		Source:          address,
		RequestID:       canary,
		APIGroupKey:     canary,
		UserAgent:       new(canary),
		ClientIP:        new(canary),
		XForwardedFor:   new(canary),
		Endpoint:        canary,
		TotalTokens:     339}}}, nil
}

func (v viewFixture) GetAnalysis(context.Context, dto.UsageFilter) (*dto.AnalysisSnapshot, error) {
	keys := []dto.AnalysisCompositionItem{{Key: canary, Label: address, TotalTokens: 339}}
	return &dto.AnalysisSnapshot{AuthFilesComposition: keys,
		APIKeyComposition:     keys,
		AIProviderComposition: keys,
		ModelComposition:      keys,
		Heatmap: []dto.AnalysisHeatmapCell{{APIKey: canary,
			Model: "claude-test"}}}, nil
}

func (v viewFixture) GetUsageOverviewRealtime(context.Context, dto.UsageFilter) (*dto.UsageOverviewRealtime, error) {
	keys := []dto.RealtimeUsageTopItem{{Key: canary, Label: address}}
	return &dto.UsageOverviewRealtime{CurrentUsage: dto.RealtimeCurrentUsage{APIKeys: keys, AuthFiles: keys, AIProviders: keys, Models: keys}}, nil
}

func (v viewFixture) GetUsageOverviewComparisons(context.Context, dto.UsageFilter) (*dto.UsageOverviewSnapshot, error) {
	keys := map[string]*repo.UsageComparisonItemRecord{canary: {Key: canary, Label: address}}
	return &dto.UsageOverviewSnapshot{Comparisons: &repo.UsageOverviewComparisonsRecord{APIKeys: keys,
		Models:      keys,
		AuthFiles:   keys,
		AIProviders: keys}}, nil
}

func TestCustomerDashboardBoundary(t *testing.T) {
	f := viewFixture{}
	token := strings.Repeat("b", 64)
	r := NewCustomerRouter(fstest.MapFS{"index.html": {Data: []byte("<head></head>")}}, token, testViewerHash(t), f, f, f, nil)
	var cookie *http.Cookie
	get := func(method, path, body, secret string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-Keeper-View", secret)
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if a := w.Result().Cookies(); len(a) > 0 {
			cookie = a[0]
		}
		s := w.Body.String()
		if w.Code != want {
			t.Fatalf("%s %s: %d wanted %d", method, path, w.Code, want)
		}
		for _, bad := range []string{canary, address, "upstream_responses", "claudeResetGrants", token, "request_id", "file_name", "file_path", "account-8"} {
			if strings.Contains(s, bad) {
				t.Fatalf("%s exposed %q", path, bad)
			}
		}
		return s
	}
	for _, p := range []string{"/", "/auth-files", "/overview", "/request-events", "/analysis", "/realtime", "/ai-provider"} {
		get("GET", p, "", "wrong", 404)
		if !strings.Contains(get("GET", p, "", token, 200), "__KEEPER_VIEWER__") {
			t.Fatal("viewer bootstrap missing")
		}
	}
	const api = "/api/v1"
	get("GET", api+"/usage/identities/page", "", token, 401)
	get("POST", api+"/quota/cache", "{}", token, 401)
	get("POST", api+"/auth/login", `{"password":"viewer-test-secret"}`, token, 204)
	if cookie == nil {
		t.Fatal("no viewer session")
	}
	for _, p := range []string{"/settings", "/keeper/", "/management.html", api + "/auth/sessions", api + "/usage/api-keys/settings", api + "/usage/events/export", api + "/usage/events/7/request-log", api + "/usage/identities/8", api + "/usage/identities/7/errors", api + "/quota/inspection", api + "/quota/reset-credits/account-7"} {
		get("GET", p, "", token, 404)
	}
	for _, p := range []string{"/quota/refresh", "/quota/reset", "/quota/inspection", "/usage/identities/7/stats/reset"} {
		get("POST", api+p, "{}", token, 404)
	}
	get("PATCH", api+"/usage/identities/7", "{}", token, 404)
	get("DELETE", api+"/quota/history/account-7/cycles/1", "", token, 404)
	get("GET", api+"/usage/identities/page", "", "", 404)
	get("GET", api+"/usage/events?range=today&auth_index=raw", "", token, 400)
	get("GET", api+"/usage/events?range=today&source=account-8", "", token, 404)
	for _, p := range []string{"/usage/identities/page?active_only=false", "/usage/identities/7", "/usage/events/filters/sources", "/usage/events?range=today&source=account-7", "/usage/overview/comparisons?range=today", "/usage/overview/realtime?window=15m", "/usage/analysis?range=today"} {
		s := get("GET", api+p, "", token, 200)
		if !strings.Contains(s, "alp***@example.invalid") {
			t.Fatalf("masked name missing from %s", p)
		}
	}
	get("GET", api+"/quota/history/account-7", "", token, 200)
	get("POST", api+"/quota/cache", `{"auth_indexes":["raw"]}`, token, 404)
	s := get(http.MethodPost, api+"/quota/cache", `{"auth_indexes":["account-7"]}`, token, 200)
	for _, want := range []string{"41.5", "five_hour", "max-20x", "account-7"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q", want)
		}
	}
}

func testViewerHash(t *testing.T) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("viewer-test-secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return string(hash)
}

func TestViewerLoginBoundary(t *testing.T) {
	token := strings.Repeat("c", 64)
	hash := testViewerHash(t)
	makeRouter := func() http.Handler { return NewCustomerRouter(nil, token, hash, nil, nil, nil, nil) }
	r := makeRouter()
	const login = `{"password":"viewer-test-secret"}`
	do := func(path, body, origin, ip string, cookie *http.Cookie, code int) *http.Response {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req := httptest.NewRequest(method, "https://read.example.org/api/v1/"+path, strings.NewReader(body))
		req.Header.Set("X-Keeper-View", token)
		req.Header.Set("X-Keeper-Client", ip)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		req.Header.Set("Authorization", "Basic Zm9vOmJhcg==")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != code || w.Header().Get("WWW-Authenticate") != "" || !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
			t.Fatalf("%s got %d, wanted %d or unsafe headers", path, w.Code, code)
		}
		if path == "auth/session" && !strings.Contains(w.Body.String(), `"authenticated":false`) {
			t.Fatal("expected anonymous session")
		}
		return w.Result()
	}
	const valid = "https://read.example.org"
	const other = "https://other.example.org"
	const peer = "192.0.2.1"
	do("auth/session", "", valid, peer, nil, 200)
	do("auth/login", login, other, peer, nil, 403)
	do("version", "", valid, peer, &http.Cookie{Name: viewerCookie, Value: "untrusted"}, 401)
	for i := 0; i < 5; i++ {
		do("auth/login", `{"password":"wrong"}`, valid, "192.0.2.2", nil, 401)
	}
	do("auth/login", login, valid, "192.0.2.2", nil, 429)
	issue := func(prev *http.Cookie) *http.Cookie {
		cookies := do("auth/login", login, valid, peer, prev, 204).Cookies()
		if len(cookies) != 1 {
			t.Fatal("expected a single cookie")
		}
		c := cookies[0]
		if c.Name != viewerCookie || c.Value == "" || !c.HttpOnly || !c.Secure || c.Path != "/" || c.Domain != "" || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 604800 {
			t.Fatal("invalid session cookie")
		}
		return c
	}
	c := issue(nil)
	do("version", "", valid, peer, c, 200)
	do("auth/logout", "{}", other, peer, c, 403)
	do("version", "", valid, peer, c, 200)
	a := r
	r = makeRouter()
	do("version", "", valid, peer, c, 401)
	r = a
	newer := issue(c)
	do("version", "", valid, peer, c, 401)
	do("version", "", valid, peer, newer, 200)
	cleared := do("auth/logout", "{}", valid, peer, newer, 204).Cookies()
	if len(cleared) != 1 || cleared[0].MaxAge >= 0 {
		t.Fatal("cookie not cleared")
	}
	do("version", "", valid, peer, newer, 401)
	do("auth/session", "", valid, peer, newer, 200)
}
