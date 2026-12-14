package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"cpa-usage-keeper/internal/entities"
	"cpa-usage-keeper/internal/service"
	"cpa-usage-keeper/internal/timeutil"
	"github.com/gin-gonic/gin"
)

// Keep chart series distinct without publishing the underlying key or its alias.
func (v customerDashboard) alias(kind, key string) string {
	m := hmac.New(sha256.New, v.salt)
	m.Write([]byte(kind + "\x00" + key))
	return fmt.Sprintf("%s #%x", kind, m.Sum(nil)[:4])
}

var nativeModel = regexp.MustCompile(`(?i)^(gpt-|o[1-9]|codex|claude-)[a-z0-9_.()-]{0,76}$`)

func publicModel(s string) string {
	if nativeModel.MatchString(s) && !strings.Contains(strings.ToLower(s), "sk-") {
		return s
	}
	return "Other"
}

func (v customerDashboard) series(accounts customerAccounts, kind, key string) (string, string) {
	if kind == "model" {
		label := publicModel(key)
		return label, label
	}
	if kind == "account" {
		if x, ok := accounts.byIndex[key]; ok {
			return publicRef(x.ID), accountLabel(x)
		}
	}
	label := v.alias(kind, key)
	return label, label
}

func (v customerDashboard) overview(c *gin.Context) {
	f, e := parseUsageOverviewTimeFilterQuery(c.Request, time.Now())
	if e != nil {
		writeUsageFilterParseError(c, e)
		return
	}
	writeUsageOverviewResponse(c, v.usage, f)
}

func (v customerDashboard) comparisons(c *gin.Context) {
	f, e := parseUsageOverviewTimeFilterQuery(c.Request, time.Now())
	if e != nil {
		writeUsageFilterParseError(c, e)
		return
	}
	provider, ok := v.usage.(service.UsageComparisonProvider)
	if !ok {
		c.JSON(200, buildUsageOverviewComparisons(nil, nil))
		return
	}
	a, ok := v.directory(c)
	if !ok {
		return
	}
	data, err := provider.GetUsageOverviewComparisons(c.Request.Context(), f)
	if err != nil {
		c.Status(500)
		return
	}
	x := buildUsageOverviewComparisons(data, nil)
	sanitize := func(kind string, items []usageOverviewComparisonItem) {
		for i, it := range items {
			items[i].Key, items[i].Label = v.series(a, kind, it.Key)
		}
	}
	sanitize("model", x.Models)
	sanitize("source", x.APIKeys)
	sanitize("account", x.AuthFiles)
	sanitize("account", x.AIProviders)
	c.JSON(200, x)
}

func (v customerDashboard) realtime(c *gin.Context) {
	f, e := parseUsageRealtimeFilterQuery(c.Request, time.Now())
	if e != nil {
		writeUsageFilterParseError(c, e)
		return
	}
	a, ok := v.directory(c)
	if !ok {
		return
	}
	data, err := v.usage.GetUsageOverviewRealtime(c.Request.Context(), f)
	if err != nil {
		c.Status(500)
		return
	}
	x := buildUsageOverviewRealtime(data, f.RealtimeWindow, nil)
	sanitize := func(kind string, items []usageOverviewRealtimeUsageTopItem) {
		for i, it := range items {
			items[i].Key, items[i].Label = v.series(a, kind, it.Key)
		}
	}
	sanitize("model", x.CurrentUsage.Models)
	sanitize("source", x.CurrentUsage.APIKeys)
	sanitize("account", x.CurrentUsage.AuthFiles)
	sanitize("account", x.CurrentUsage.AIProviders)
	c.JSON(200, x)
}

func (v customerDashboard) analysis(c *gin.Context) {
	f, e := parseUsageAnalysisTimeFilterQuery(c.Request, time.Now())
	if e != nil {
		writeUsageFilterParseError(c, e)
		return
	}
	a, ok := v.directory(c)
	if !ok {
		return
	}
	data, err := v.usage.GetAnalysis(c.Request.Context(), f)
	if err != nil {
		c.Status(500)
		return
	}
	// Match the legacy key shape used by comparison and realtime builders.
	// Do not collapse different keys sharing a partially redacted label.
	infos := make(map[string]analysisAPIKeyInfo)
	addSource := func(key string) {
		infos[key] = analysisAPIKeyInfo{ID: fmt.Sprintf("legacy:%x", sha256.Sum256([]byte(key)))}
	}
	if data != nil {
		for _, it := range data.APIKeyComposition {
			addSource(it.Key)
		}
		for _, it := range data.Heatmap {
			addSource(it.APIKey)
		}
	}
	x := buildAnalysisPayload(data, infos)
	// Use unmodified internal keys only to resolve a safe presentation label.
	if data != nil {
		for i, it := range data.AuthFilesComposition {
			x.AuthFilesComposition[i].Key = it.Key
		}
		for i, it := range data.AIProviderComposition {
			x.AIProviderComposition[i].Key = it.Key
		}
		for i, it := range data.ModelComposition {
			x.ModelComposition[i].Key = it.Key
		}
	}
	sanitize := func(kind string, items []analysisCompositionItem) {
		for i, it := range items {
			items[i].Key, items[i].Label = v.series(a, kind, it.Key)
		}
	}
	sanitize("model", x.ModelComposition)
	sanitize("source", x.APIKeyComposition)
	sanitize("account", x.AuthFilesComposition)
	sanitize("account", x.AIProviderComposition)
	for i, it := range x.ModelUsage.Series {
		x.ModelUsage.Series[i].Model = publicModel(it.Model)
	}
	for i, it := range x.ModelEfficiency {
		x.ModelEfficiency[i].Model = publicModel(it.Model)
	}
	h := &x.Heatmap
	h.APIKeyLabels = map[string]string{}
	for i, k := range h.APIKeys {
		key := v.alias("source", k)
		h.APIKeys[i] = key
		h.APIKeyLabels[key] = key
	}
	for i, m := range h.Models {
		h.Models[i] = publicModel(m)
	}
	for i, it := range h.Cells {
		h.Cells[i].Model = publicModel(it.Model)
		h.Cells[i].APIKey = v.alias("source", it.APIKey)
	}
	c.JSON(200, x)
}

func (v customerDashboard) latency(c *gin.Context) {
	f, e := parseUsageAnalysisTimeFilterQuery(c.Request, time.Now())
	if e != nil {
		writeUsageFilterParseError(c, e)
		return
	}
	data, err := v.usage.GetAnalysisLatency(c.Request.Context(), f)
	if err != nil {
		c.Status(500)
		return
	}
	if data == nil {
		c.JSON(200, emptyAnalysisLatencyDiagnosticsResponse())
		return
	}
	c.JSON(200, buildAnalysisLatencyDiagnosticsPayload(*data))
}

func (v customerDashboard) sources(c *gin.Context) {
	a, ok := v.directory(c)
	if !ok {
		return
	}
	rows := make([]usageSourceFilterOption, 0, len(a.byID))
	for ref, x := range a.byID {
		label := accountLabel(x)
		rows = append(rows, usageSourceFilterOption{Value: ref, Label: label, DisplayName: label})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Value < rows[j].Value })
	c.JSON(200, gin.H{"sources": rows})
}

func (v customerDashboard) models(c *gin.Context) {
	rows, err := loadUsageEventModelFilterOptions(c, v.usage)
	if err != nil {
		c.Status(500)
		return
	}
	out := make([]string, 0, len(rows))
	for _, m := range rows {
		if publicModel(m) == m {
			out = append(out, m)
		}
	}
	c.JSON(200, gin.H{"models": out})
}

func (v customerDashboard) events(c *gin.Context) {
	f, e := parseUsageFilterQuery(c.Request, timeutil.NormalizeStorageTime(time.Now()))
	if e != nil {
		writeUsageFilterParseError(c, e)
		return
	}
	a, ok := v.directory(c)
	if !ok {
		return
	}
	if f.Source != "" {
		x, found := a.byID[f.Source]
		if !found || x.Identity == "" {
			c.Status(404)
			return
		}
		f.AuthType = "oauth"
		if x.AuthType == entities.UsageIdentityAuthTypeAIProvider {
			f.AuthType = "apikey"
		}
		f.AuthIndex = x.Identity
		f.Source = ""
	}
	data, err := v.usage.ListUsageEvents(c.Request.Context(), f)
	if err != nil {
		c.Status(500)
		return
	}
	out := usageEventsResponse{TotalCount: data.TotalCount,
		TotalPages: data.TotalPages,
		Page:       data.Page,
		PageSize:   data.PageSize,
		HasMore:    data.HasMore,
		Events:     []usageEventPayload{}}
	if f.CursorMode && data.HasMore && len(data.Events) > 0 {
		last := data.Events[len(data.Events)-1]
		out.NextCursor = encodeUsageEventsCursor(last.Timestamp, last.ID)
	}
	for _, event := range data.Events {
		item := usageEventPayload{ID: strconv.FormatInt(event.ID, 10),
			Timestamp: timeutil.FormatStorageTime(event.Timestamp),
			Model:     publicModel(event.Model),
			Failed:    event.Failed, StatusCode: event.StatusCode, Stream: event.Stream, LatencyMS: event.LatencyMS, TTFTMS: event.TTFTMS, SpeedTPS: usageEventSpeedTPS(event),
			Tokens: usageEventTokenPayload{InputTokens: event.InputTokens,
				OutputTokens:        event.OutputTokens,
				ReasoningTokens:     event.ReasoningTokens,
				CacheReadTokens:     event.CacheReadTokens,
				CacheCreationTokens: event.CacheCreationTokens,
				TotalTokens:         event.TotalTokens},
			CostUSD: event.CostUSD, CostAvailable: event.CostAvailable, Source: "—"}
		if x, ok := a.byIndex[event.AuthIndex]; ok {
			item.Source = accountLabel(x)
			item.SourceType = x.Type
			item.AuthIndex = publicRef(x.ID)
		}
		if publicModel(event.ResponseModel) == event.ResponseModel {
			item.ResponseModel = event.ResponseModel
		}
		switch event.ReasoningEffort {
		case "none", "minimal", "low", "medium", "high", "xhigh", "max":
			item.ReasoningEffort = event.ReasoningEffort
		}
		switch event.ServiceTier {
		case "default", "standard", "priority", "flex", "auto":
			item.ServiceTier = event.ServiceTier
		}
		out.Events = append(out.Events, item)
	}
	c.JSON(200, out)
}
