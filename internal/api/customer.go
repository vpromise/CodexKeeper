package api

import (
	"bytes"
	"context"
	"crypto/subtle"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cpa-usage-keeper/internal/board"
	"cpa-usage-keeper/internal/entities"
	"cpa-usage-keeper/internal/logging"
	"cpa-usage-keeper/internal/quota"
	"cpa-usage-keeper/internal/service"
	"github.com/gin-gonic/gin"
)

// A viewer can read completed results only. Never hand this router admin sessions,
// a management client, a refresh/reset operation, or the admin handler itself.
type customerQuota interface {
	GetCachedQuota(context.Context, quota.CacheRequest) (quota.CacheResponse, error)
	GetCodexQuotaHistory(context.Context, quota.CodexQuotaHistoryRequest) (quota.CodexQuotaHistoryResponse, error)
}

type customerDashboard struct {
	usage      service.UsageProvider
	identities service.UsageIdentityProvider
	quota      customerQuota
	salt       []byte
}

// NewCustomerRouter serves only the separate loopback listener. The gateway
// authenticates the transport. Reader sessions are checked independently.
func NewCustomerRouter(assets fs.FS, token, passwordHash string, usage service.UsageProvider, identities service.UsageIdentityProvider, quotas customerQuota, status StatusProvider) *gin.Engine {
	return newCustomerRouter(assets, token, newViewerAuth(passwordHash), usage, identities, quotas, status)
}

func newCustomerRouter(assets fs.FS, token string, viewer *viewerAuth, usage service.UsageProvider, identities service.UsageIdentityProvider, quotas customerQuota, status StatusProvider) *gin.Engine {
	v := customerDashboard{usage, identities, quotas, []byte(token)}
	origin := http.NewCrossOriginProtection()
	r := gin.New()
	r.RedirectTrailingSlash = false
	_ = r.SetTrustedProxies(nil)
	r.Use(logging.NewGinRecovery(), func(c *gin.Context) {
		setNoStoreHeaders(c)
		if len(token) != 64 || subtle.ConstantTimeCompare([]byte(c.GetHeader("X-Keeper-View")), []byte(token)) != 1 {
			c.AbortWithStatus(404)
			return
		}
		c.Request.Header.Del("X-Keeper-View")
		if err := origin.Check(c.Request); err != nil {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Request.Header.Del("Authorization")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	})
	if viewer.admin != nil {
		r.Use(viewer.routeAdmin)
	}
	if assets != nil {
		index := func(c *gin.Context) {
			html, err := renderIndexHTML(assets, "")
			if err != nil {
				c.Status(404)
				return
			}
			pre := []byte("<script>window.__KEEPER_VIEWER__=true;</script></head>")
			if viewer.admin != nil {
				_, admin := viewer.adminToken(c)
				pre = []byte(fmt.Sprintf("<script>window.__KEEPER_UNIFIED__=true;window.__KEEPER_VIEWER__=%t;</script></head>", !admin))
			}
			c.Data(200, "text/html; charset=utf-8", bytes.Replace(html, []byte("</head>"), pre, 1))
		}
		for _, path := range []string{"/", "/overview", "/realtime", "/analysis", "/request-events", "/auth-files", "/ai-provider"} {
			r.GET(path, index)
			r.HEAD(path, index)
		}
		if viewer.admin != nil {
			settings := func(c *gin.Context) {
				if viewer.valid(c) {
					c.Status(http.StatusNotFound)
					return
				}
				index(c)
			}
			r.GET("/settings", settings)
			r.HEAD("/settings", settings)
		}
		bundle, err := fs.Sub(assets, "assets")
		if err == nil {
			r.StaticFS("/assets", http.FS(bundle))
		}
	}
	api := r.Group("/api/v1", func(c *gin.Context) {
		q := c.Request.URL.Query()
		if q.Has("api_key_id") || q.Has("auth_index") {
			c.AbortWithStatus(400)
			return
		}
	})
	api.GET("/auth/session", viewer.session)
	api.POST("/auth/login", viewer.login)
	api.POST("/auth/logout", viewer.logout)
	api.Use(viewer.require)
	api.GET("/version", func(c *gin.Context) { x := buildVersionResponse(); x.UpdateCheckEnabled = false; c.JSON(200, x) })
	api.GET("/status", func(c *gin.Context) {
		x := statusResponse{Timezone: time.Local.String()}
		if status != nil {
			state := status.Status()
			x.Running = state.Running
			x.SyncRunning = state.SyncRunning
		}
		c.JSON(200, x)
	})
	api.GET("/usage/overview", v.overview)
	registerUsageActivityRoute(api, usage)
	api.GET("/usage/overview/comparisons", v.comparisons)
	api.GET("/usage/overview/realtime", v.realtime)
	api.GET("/usage/analysis", v.analysis)
	api.GET("/usage/analysis/latency", v.latency)
	api.GET("/usage/events", v.events)
	api.GET("/usage/events/filters/models", v.models)
	api.GET("/usage/events/filters/sources", v.sources)
	api.GET("/usage/identities/page", v.accounts)
	api.GET("/usage/identities/:id", v.account)
	api.POST("/quota/cache", v.cached)
	api.GET("/quota/history/:auth_index", v.history)
	return r
}

func isVisible(x entities.UsageIdentity) bool {
	return x.ID > 0 && !x.IsDeleted && (x.Disabled == nil || !*x.Disabled) && (x.Type == "claude" || x.Type == "codex") && (x.AuthType == entities.UsageIdentityAuthTypeAuthFile || x.AuthType == entities.UsageIdentityAuthTypeAIProvider)
}

func publicRef(id int64) string { return "account-" + strconv.FormatInt(id, 10) }

func accountLabel(x entities.UsageIdentity) string {
	if x.AuthType == entities.UsageIdentityAuthTypeAuthFile && (x.FileName == nil || *x.FileName != x.Name) {
		if name := board.MaskedEmail(x.Name); name != "" {
			return name
		}
	}
	provider := "Codex"
	if x.Type == "claude" {
		provider = "Claude"
	}
	return fmt.Sprintf("%s #%03d", provider, x.ID)
}

type customerAccounts struct {
	byID    map[string]entities.UsageIdentity
	byIndex map[string]entities.UsageIdentity
}

func (v customerDashboard) directory(c *gin.Context) (customerAccounts, bool) {
	out := customerAccounts{make(map[string]entities.UsageIdentity), make(map[string]entities.UsageIdentity)}
	rows, err := v.identities.ListActiveUsageIdentities(c.Request.Context())
	if err != nil {
		c.Status(500)
		return out, false
	}
	for _, x := range rows {
		if !isVisible(x) {
			continue
		}
		out.byID[publicRef(x.ID)] = x
		if x.Identity != "" {
			out.byIndex[x.Identity] = x
		}
	}
	return out, true
}

func publicAccount(x entities.UsageIdentity, health *service.UsageCredentialHealthSnapshot) usageIdentityResponse {
	// Build a fresh entity to prevent leaking aliases, lookup keys or file names.
	kind := "oauth"
	if x.AuthType == entities.UsageIdentityAuthTypeAIProvider {
		kind = "apikey"
	}
	safe := entities.UsageIdentity{ID: x.ID, Name: accountLabel(x), AuthType: x.AuthType, AuthTypeName: kind,
		Identity: publicRef(x.ID), Type: x.Type, Provider: x.Type, ActiveStart: x.ActiveStart, ActiveUntil: x.ActiveUntil,
		TotalRequests: x.TotalRequests, SuccessCount: x.SuccessCount, FailureCount: x.FailureCount, InputTokens: x.InputTokens, OutputTokens: x.OutputTokens, ReasoningTokens: x.ReasoningTokens, CacheReadTokens: x.CacheReadTokens, TotalTokens: x.TotalTokens,
		FirstUsedAt: x.FirstUsedAt, LastUsedAt: x.LastUsedAt, StatsUpdatedAt: x.StatsUpdatedAt, StatsResetAt: x.StatsResetAt,
		ResetTotalRequests: x.ResetTotalRequests, ResetSuccessCount: x.ResetSuccessCount, ResetFailureCount: x.ResetFailureCount, ResetInputTokens: x.ResetInputTokens, ResetCacheReadTokens: x.ResetCacheReadTokens, ResetTotalTokens: x.ResetTotalTokens,
		CreatedAt: x.CreatedAt, UpdatedAt: x.UpdatedAt}
	item := mapUsageIdentityResponseWithHealth(safe, health)
	item.Subscription = publicPlan(quota.ResolveIdentitySubscription(x))
	return item
}

func (v customerDashboard) accounts(c *gin.Context) {
	req, ok := parseUsageIdentitiesPageRequest(c)
	if !ok {
		return
	}
	if req.PageSize > 200 || req.Page > 100000 || len(req.Types) > 20 {
		c.Status(400)
		return
	}
	req.ActiveOnly = new(true)
	if req.Sort == "priority" {
		req.Sort = "total_requests"
	}
	rows, err := v.identities.ListActiveUsageIdentitiesPage(c.Request.Context(), req)
	if err != nil {
		c.Status(500)
		return
	}
	res := usageIdentitiesPageResponse{Identities: []usageIdentityResponse{},
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalCount: rows.Total,
		TotalPages: totalPages(rows.Total, req.PageSize),
		TypeCounts: []usageIdentityTypeCount{}}
	for i, x := range rows.Items {
		if !isVisible(x) {
			continue
		}
		var h *service.UsageCredentialHealthSnapshot
		if i < len(rows.CredentialHealth) {
			h = &rows.CredentialHealth[i]
		}
		res.Identities = append(res.Identities, publicAccount(x, h))
	}
	for _, t := range rows.TypeCounts {
		if t.Type == "claude" || t.Type == "codex" {
			res.TypeCounts = append(res.TypeCounts, usageIdentityTypeCount{Type: t.Type, Count: t.Count})
		}
	}
	c.JSON(200, res)
}

func (v customerDashboard) account(c *gin.Context) {
	id, e := strconv.ParseInt(c.Param("id"), 10, 64)
	reader, ok := v.identities.(service.UsageIdentityReader)
	if !ok || e != nil || id < 1 {
		c.Status(404)
		return
	}
	x, err := reader.GetUsageIdentity(c.Request.Context(), id)
	if err != nil || !isVisible(x.Identity) {
		c.Status(404)
		return
	}
	c.JSON(200, publicAccount(x.Identity, &x.CredentialHealth))
}

func publicPlan(x *quota.SubscriptionInfo) *quota.SubscriptionInfo {
	if x == nil || (x.Provider != "codex" && x.Provider != "claude") {
		return nil
	}
	switch strings.ToLower(x.Plan) {
	case "free", "plus", "team", "pro", "pro-5x", "pro-20x", "enterprise", "max", "max-5x", "max-20x", "business", "edu", "go", "unknown":
		return &quota.SubscriptionInfo{Provider: x.Provider, Plan: x.Plan}
	}
	return nil
}
