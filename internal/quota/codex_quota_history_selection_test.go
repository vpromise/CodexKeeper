package quota

import (
	repositorydto "cpa-usage-keeper/internal/repository/dto"
	"testing"
	"time"
)

func TestTrustedQuotaObservationPreservesNewerAndOtherCycleHeaders(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	makeCandidate := func(source RefreshSource, observed, reset time.Time) codexQuotaHistoryCandidate {
		return codexQuotaHistoryCandidate{Source: source, IdentityVerified: true, Observation: repositorydto.CodexMainQuotaObservation{
			Provider: "codex", AuthIndex: "synthetic", WindowRole: "primary", WindowSeconds: 18000, ResetAt: reset, FirstObservedAt: observed, LastObservedAt: observed,
		}}
	}
	active := makeCandidate(RefreshSourceManual, now, now.Add(time.Hour))
	older := makeCandidate(RefreshSourceUsageHeader, now.Add(-time.Minute), active.Observation.ResetAt)
	newer := makeCandidate(RefreshSourceUsageHeader, now.Add(time.Minute), active.Observation.ResetAt)
	previousCycle := makeCandidate(RefreshSourceUsageHeader, now.Add(-time.Minute), now.Add(-time.Minute))
	trusted, headers := splitPreferredCodexQuotaHistoryCandidates([]codexQuotaHistoryCandidate{older, newer, previousCycle, active})
	if len(trusted) != 1 || len(headers) != 2 {
		t.Fatalf("expected authoritative observation plus newer and previous-cycle headers; got trusted=%+v headers=%+v", trusted, headers)
	}
	if !headers[0].Observation.LastObservedAt.Equal(newer.Observation.LastObservedAt) || !headers[1].Observation.ResetAt.Equal(previousCycle.Observation.ResetAt) {
		t.Fatal("retained the wrong headers")
	}
}
