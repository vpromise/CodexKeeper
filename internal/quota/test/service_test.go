package test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"cpa-usage-keeper/internal/config"
	"cpa-usage-keeper/internal/cpa/dto/apicall"
	"cpa-usage-keeper/internal/entities"
	"cpa-usage-keeper/internal/quota"
	"cpa-usage-keeper/internal/repository"

	"gorm.io/gorm"
)

type recordingProviderHandler struct {
	inputs []quota.ProviderInput
	output quota.ProviderOutput
	err    error
}

func (h *recordingProviderHandler) Check(ctx context.Context, input quota.ProviderInput) (quota.ProviderOutput, error) {
	h.inputs = append(h.inputs, input)
	if h.err != nil {
		return quota.ProviderOutput{}, h.err
	}
	return h.output, nil
}

func TestServiceRejectsEmptyAuthIndex(t *testing.T) {
	service := newQuotaServiceWithRegistry(t, nil, quota.NewProviderRegistry(nil))

	_, err := service.Check(context.Background(), quota.CheckRequest{AuthIndex: "   "})
	if !errors.Is(err, quota.ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestServiceIgnoresProviderOnlyIdentity(t *testing.T) {
	db := openQuotaTestDB(t)
	seedUsageIdentity(t, db, entities.UsageIdentity{AuthType: entities.UsageIdentityAuthTypeAIProvider, Identity: "shared-auth", Type: "codex", Name: "provider"})
	handler := &recordingProviderHandler{}
	service := newQuotaServiceWithRegistry(t, db, quota.NewProviderRegistry(map[string]quota.ProviderHandler{"codex": handler}))

	_, err := service.Check(context.Background(), quota.CheckRequest{AuthIndex: "shared-auth"})
	if !errors.Is(err, quota.ErrNotFound) {
		t.Fatalf("expected not found error, got %v", err)
	}
	if len(handler.inputs) != 0 {
		t.Fatalf("expected provider not to be called, got %d calls", len(handler.inputs))
	}
}

func TestServiceDispatchesAuthFileIdentityByProviderBeforeType(t *testing.T) {
	db := openQuotaTestDB(t)
	seedUsageIdentity(t, db, entities.UsageIdentity{AuthType: entities.UsageIdentityAuthTypeAuthFile, Identity: "codex-auth", Provider: "codex", Type: "unknown", Name: "auth file"})
	handler := &recordingProviderHandler{output: quota.ProviderOutput{Provider: "codex", Result: quota.CodexResult{Usage: &quota.CodexUsagePayload{RateLimit: &quota.CodexRateLimitInfo{PrimaryWindow: &quota.CodexUsageWindow{UsedPercent: 25, LimitWindowSeconds: 18000}}}}}}
	service := newQuotaServiceWithRegistry(t, db, quota.NewProviderRegistry(map[string]quota.ProviderHandler{"codex": handler}))

	response, err := service.Check(context.Background(), quota.CheckRequest{AuthIndex: "codex-auth"})
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if response.ID != "codex-auth" || len(response.Quota) != 1 || response.Quota[0].Key != "rate_limit.primary_window" || response.Quota[0].UsedPercent == nil || *response.Quota[0].UsedPercent != 25 {
		t.Fatalf("unexpected check response: %+v", response)
	}
	if len(handler.inputs) != 1 || handler.inputs[0].Identity.Identity != "codex-auth" || handler.inputs[0].Identity.AuthType != entities.UsageIdentityAuthTypeAuthFile {
		t.Fatalf("unexpected provider inputs: %+v", handler.inputs)
	}
}

func TestServiceResolvesSubscription(t *testing.T) {
	for _, tc := range []struct {
		name, provider, identityPlan, wantPlan string
		result                                 any
	}{
		{"Codex realtime overrides identity", "codex", "plus", "pro-20x", quota.CodexResult{Usage: &quota.CodexUsagePayload{PlanType: "pro", RateLimit: &quota.CodexRateLimitInfo{}}}},
		{"Codex identity fallback", "codex", "team", "team", quota.CodexResult{Usage: &quota.CodexUsagePayload{RateLimit: &quota.CodexRateLimitInfo{}}}},
		{"Claude realtime", "claude", "", "max", quota.ClaudeResult{
			Usage:   &quota.ClaudeUsagePayload{FiveHour: &quota.ClaudeUsageWindow{Utilization: 25}},
			Profile: &quota.ClaudeProfileResponse{Account: &quota.ClaudeProfileAccount{HasClaudeMax: new(true)}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := openQuotaTestDB(t)
			identity := entities.UsageIdentity{AuthType: entities.UsageIdentityAuthTypeAuthFile, Identity: tc.provider + "-auth", Provider: tc.provider, Type: tc.provider, Name: "auth file"}
			if tc.identityPlan != "" {
				identity.PlanType = &tc.identityPlan
			}
			seedUsageIdentity(t, db, identity)
			handler := &recordingProviderHandler{output: quota.ProviderOutput{Provider: tc.provider, Result: tc.result}}
			service := newQuotaServiceWithRegistry(t, db, quota.NewProviderRegistry(map[string]quota.ProviderHandler{tc.provider: handler}))
			response, err := service.Check(context.Background(), quota.CheckRequest{AuthIndex: identity.Identity})
			if err != nil {
				t.Fatal(err)
			}
			if response.Subscription == nil || response.Subscription.Provider != tc.provider || response.Subscription.Plan != tc.wantPlan {
				t.Fatalf("unexpected subscription: %+v", response.Subscription)
			}
			if tc.provider == "antigravity" && (response.Subscription.TierID != "g1-ultra-lite-tier" || response.Subscription.TierName != "Ultra Lite") {
				t.Fatalf("unexpected subscription tier: %+v", response.Subscription)
			}
		})
	}
}

func TestServiceReturnsUnsupportedType(t *testing.T) {
	db := openQuotaTestDB(t)
	seedUsageIdentity(t, db, entities.UsageIdentity{AuthType: entities.UsageIdentityAuthTypeAuthFile, Identity: "unknown-auth", Type: "unknown", Name: "auth file"})
	service := newQuotaServiceWithRegistry(t, db, quota.NewProviderRegistry(nil))

	_, err := service.Check(context.Background(), quota.CheckRequest{AuthIndex: "unknown-auth"})
	if !errors.Is(err, quota.ErrUnsupportedType) {
		t.Fatalf("expected unsupported type error, got %v", err)
	}
}

func TestServiceAllowsCodexQuotaWithoutAccountID(t *testing.T) {
	db := openQuotaTestDB(t)
	seedUsageIdentity(t, db, entities.UsageIdentity{AuthType: entities.UsageIdentityAuthTypeAuthFile, Identity: "codex-auth", Type: "codex", Name: "auth file"})
	caller := &recordingManagementCaller{responses: []*apicall.Response{quotaAPIResponse(200, `{"plan_type":"plus","rate_limit":{"allowed":true,"limit_reached":false},"rate_limit_reset_credits":{"available_count":0}}`)}}
	service := newQuotaServiceWithRegistry(t, db, quota.NewDefaultProviderRegistry(caller, quota.DefaultProviderConfigs()))

	response, err := service.Check(context.Background(), quota.CheckRequest{AuthIndex: "codex-auth"})
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if response.ID != "codex-auth" || len(caller.requests) != 1 {
		t.Fatalf("expected codex quota request without account_id, got response=%+v requests=%d", response, len(caller.requests))
	}
	if response.Subscription == nil || response.Subscription.Provider != "codex" || response.Subscription.Plan != "plus" {
		t.Fatalf("expected codex subscription in check response, got %+v", response.Subscription)
	}
}

func newQuotaServiceWithRegistry(t *testing.T, db *gorm.DB, registry quota.ProviderRegistry) *quota.Service {
	t.Helper()
	service := quota.NewServiceWithRegistry(db, registry, emptyPricingCatalogForTest())
	t.Cleanup(service.StopRefreshTasks)
	return service
}

func newQuotaServiceWithRegistryAndOptions(t *testing.T, db *gorm.DB, registry quota.ProviderRegistry, options quota.ServiceOptions) *quota.Service {
	t.Helper()
	if options.PricingCatalog == nil {
		options.PricingCatalog = emptyPricingCatalogForTest()
	}
	service := quota.NewServiceWithRegistryAndOptions(db, registry, options)
	t.Cleanup(service.StopRefreshTasks)
	return service
}

func openQuotaTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := repository.OpenDatabase(config.Config{SQLitePath: filepath.Join(t.TempDir(), "quota.db")})
	if err != nil {
		t.Fatalf("OpenDatabase returned error: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("load sql db: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Fatalf("close database: %v", err)
		}
	})
	return db
}

func seedUsageIdentity(t *testing.T, db *gorm.DB, identity entities.UsageIdentity) {
	t.Helper()
	if identity.Name == "" {
		identity.Name = identity.Identity
	}
	identity.CreatedAt = time.Date(2026, 5, 9, 0, 0, 0, 0, time.UTC)
	identity.UpdatedAt = identity.CreatedAt
	if err := db.Create(&identity).Error; err != nil {
		t.Fatalf("seed usage identity: %v", err)
	}
}

func TestClaudePlanSurvivesMetadataSyncWithoutCrossingAccounts(t *testing.T) {
	db := openQuotaTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	identity := entities.UsageIdentity{AuthType: entities.UsageIdentityAuthTypeAuthFile, Identity: "shared-index", Name: "first", Provider: "claude", Type: "claude"}
	seedUsageIdentity(t, db, identity)
	handler := &recordingProviderHandler{output: quota.ProviderOutput{Provider: "claude", ObservedAt: now, Result: quota.ClaudeResult{Profile: &quota.ClaudeProfileResponse{Account: &quota.ClaudeProfileAccount{HasClaudeMax: new(true)}, Organization: &quota.ClaudeProfileOrganization{RateLimitTier: "default_claude_max_20x"}}}}}
	svc := newQuotaServiceWithRegistry(t, db, quota.NewProviderRegistry(map[string]quota.ProviderHandler{"claude": handler}))
	refresh := func(src quota.RefreshSource) {
		t.Helper()
		if _, err := svc.Check(ctx, quota.CheckRequest{AuthIndex: identity.Identity, Source: src}); err != nil {
			t.Fatal(err)
		}
	}
	sync := func() {
		t.Helper()
		if err := repository.ReplaceUsageIdentitiesForAuthType(ctx, db, []entities.UsageIdentity{identity}, identity.AuthType, now.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want string) {
		t.Helper()
		row, err := repository.GetActiveAuthFileUsageIdentityByAuthIndex(ctx, db, identity.Identity)
		if err != nil {
			t.Fatal(err)
		}
		plan := quota.ResolveIdentitySubscription(row)
		if want == "" && plan != nil || want != "" && (plan == nil || plan.Provider != "claude" || plan.Plan != want) {
			t.Fatalf("stored plan: %+v, want %q", plan, want)
		}
	}
	refresh(quota.RefreshSourceCacheBackfill)
	check("")
	refresh(quota.RefreshSourceManual)
	sync()
	check("max-20x")
	handler.output.ObservedAt = now.Add(-time.Minute)
	handler.output.Result = quota.ClaudeResult{Profile: &quota.ClaudeProfileResponse{Account: &quota.ClaudeProfileAccount{HasClaudePro: new(true)}}}
	refresh(quota.RefreshSourceScheduled)
	check("max-20x")
	handler.output.ObservedAt = now.Add(time.Minute)
	refresh(quota.RefreshSourceInspection)
	check("pro")
	handler.output.Result = quota.ClaudeResult{}
	refresh(quota.RefreshSourceScheduled)
	check("pro")
	old, err := repository.GetActiveAuthFileUsageIdentityByAuthIndex(ctx, db, identity.Identity)
	if err != nil {
		t.Fatal(err)
	}
	identity.Name = "replacement"
	sync()
	if err := repository.SaveObservedClaudePlan(ctx, db, old, "max", now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	check("")
}
