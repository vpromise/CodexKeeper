package test

import (
	"context"
	"cpa-usage-keeper/internal/cpa/dto/apicall"
	"cpa-usage-keeper/internal/entities"
	"cpa-usage-keeper/internal/quota"
	"testing"
	"testing/synctest"
	"time"
)

type delayedQuotaSupplement struct {
	calls           int
	primaryReturned time.Time
	body            string
}

func (c *delayedQuotaSupplement) ResetQuota(context.Context, string) error {
	panic("unexpected quota reset")
}
func (c *delayedQuotaSupplement) CallManagementAPI(context.Context, apicall.Request) (*apicall.Response, error) {
	c.calls++
	if c.calls == 1 {
		c.primaryReturned = time.Now()
		return quotaAPIResponse(200, c.body), nil
	}
	time.Sleep(5 * time.Second)
	return quotaAPIResponse(200, "{}"), nil
}

func TestPrimaryQuotaObservationExcludesSupplementDelay(t *testing.T) {
	for _, providerName := range []string{"codex", "claude"} {
		t.Run(providerName, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := quota.DefaultProviderConfigs()
				caller := &delayedQuotaSupplement{body: `{"rate_limit":{"primary_window":{"used_percent":20,"limit_window_seconds":18000,"reset_after_seconds":600}}}`}
				var provider quota.ProviderHandler = quota.NewCodexProvider(caller, cfg.Codex)
				if providerName == "claude" {
					caller.body = `{"five_hour":{"utilization":20,"resets_at":"2026-12-02T05:00:00Z"}}`
					provider = quota.NewClaudeProvider(caller, cfg.ClaudeUsage, cfg.ClaudeProfile)
				}
				output, err := provider.Check(context.Background(), quota.ProviderInput{Identity: entities.UsageIdentity{Identity: "synthetic", Type: providerName}})
				if err != nil {
					t.Fatal(err)
				}
				if caller.calls != 2 || time.Since(caller.primaryReturned) != 5*time.Second {
					t.Fatalf("supplement was not delayed: calls=%d", caller.calls)
				}
				if !output.ObservedAt.Equal(caller.primaryReturned) {
					t.Fatalf("observed=%v, usage=%v, completion=%v", output.ObservedAt, caller.primaryReturned, time.Now())
				}
			})
		})
	}
}

type fixedPrimaryObservationProvider struct{ output quota.ProviderOutput }

func (p fixedPrimaryObservationProvider) Check(context.Context, quota.ProviderInput) (quota.ProviderOutput, error) {
	return p.output, nil
}
func TestQuotaHistoryUsesPrimaryObservationBeforeSupplementCompletion(t *testing.T) {
	db := openQuotaTestDatabase(t)
	seedUsageIdentity(t, db, codexHistoryUsageIdentity("primary-time-auth"))
	observedAt := time.Now().Add(-10 * time.Minute).Truncate(time.Second)
	usage := quota.CodexUsagePayload{RateLimit: &quota.CodexRateLimitInfo{PrimaryWindow: &quota.CodexUsageWindow{
		UsedPercent: 20, LimitWindowSeconds: 18000, ResetAfterSeconds: 600,
		HasUsedPercent: true, HasLimitWindowSeconds: true, HasResetAfterSeconds: true,
	}}}
	svc := newCodexHistoryService(db, fixedPrimaryObservationProvider{quota.ProviderOutput{Provider: "codex", Result: quota.CodexResult{Usage: &usage}, ObservedAt: observedAt}})
	defer svc.StopRefreshTasks()
	if _, err := svc.Check(context.Background(), quota.CheckRequest{AuthIndex: "primary-time-auth", Source: quota.RefreshSourceManual}); err != nil {
		t.Fatal(err)
	}
	svc.StopRefreshTasks()
	cycles := loadCodexQuotaCycles(t, db, "primary-time-auth")
	if len(cycles) != 1 {
		t.Fatalf("cycles=%+v", cycles)
	}
	if !cycles[0].ResetAt.Equal(observedAt.Add(600 * time.Second)) {
		t.Fatalf("reset=%v, expected primary observation plus countdown", cycles[0].ResetAt)
	}
	segments := loadCodexQuotaSegments(t, db, cycles[0].ID)
	if len(segments) != 1 || !segments[0].FirstObservedAt.Equal(observedAt) {
		t.Fatalf("observations=%+v", segments)
	}
}
