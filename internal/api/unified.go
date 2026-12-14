package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"cpa-usage-keeper/internal/auth"
	"cpa-usage-keeper/internal/service"
	"github.com/gin-gonic/gin"
)

// Keep the existing health probe without publishing the legacy admin router.
func NewHealthRouter(base string) *gin.Engine {
	r := gin.New()
	registerHealthRoutes(r.Group(base))
	return r
}

type unifiedAdmin struct {
	handler *authHandler
	api     http.Handler
	key     []byte
}

// NewUnifiedRouter retains the viewer allowlist. The full API receives only
// requests authenticated by the dedicated login endpoint as an administrator.
func NewUnifiedRouter(assets fs.FS, gateway, hash string, usage service.UsageProvider, identities service.UsageIdentityProvider, quotas customerQuota, status StatusProvider, admin *authHandler, api http.Handler) (*gin.Engine, error) {
	if admin == nil || !admin.config.Enabled || admin.sessions == nil || api == nil || admin.config.BasePath != "" || len(gateway) != 64 || len(hash) != 60 || admin.config.SessionTTL <= 0 || (admin.config.LoginPassword == "" && admin.config.LoginPasswordHash == "") {
		return nil, fmt.Errorf("unified login requires two configured roles and a root admin API")
	}
	v := newViewerAuth(hash)
	v.admin = &unifiedAdmin{handler: admin, api: api, key: []byte(gateway)}
	return newCustomerRouter(assets, gateway, v, usage, identities, quotas, status), nil
}

// Bind an admin cookie to this gateway so a legacy admin or embed token
// cannot be supplied directly to the combined listener.
func (a *unifiedAdmin) seal(token string) string {
	mac := hmac.New(sha256.New, a.key)
	mac.Write([]byte("unified-admin\x00" + token))
	return token + "." + hex.EncodeToString(mac.Sum(nil))
}

func (v *viewerAuth) adminToken(c *gin.Context) (string, bool) {
	if v.admin == nil {
		return "", false
	}
	cookie := v.sessionToken(c)
	if len(cookie) != 129 || !hmac.Equal([]byte(cookie), []byte(v.admin.seal(cookie[:64]))) {
		return "", false
	}
	token := cookie[:64]
	s, ok := v.admin.handler.sessions.Get(token)
	return token, ok && s.Role == auth.RoleAdmin && s.Source == auth.SessionSourceStandard
}

func (v *viewerAuth) revoke(c *gin.Context) {
	if token, ok := v.adminToken(c); ok {
		v.admin.handler.sessions.Delete(token)
	} else {
		v.sessions.Delete(v.sessionToken(c))
	}
}

func (v *viewerAuth) routeAdmin(c *gin.Context) {
	path := c.Request.URL.Path
	if !strings.HasPrefix(path, "/api/v1/") {
		return
	}
	switch path {
	case "/api/v1/auth/session", "/api/v1/auth/login", "/api/v1/auth/logout":
		return
	}
	token, ok := v.adminToken(c)
	if !ok {
		return
	}
	// Never forward arbitrary client cookies or embedded login headers.
	req := c.Request.Clone(c.Request.Context())
	req.Header.Del("Cookie")
	req.Header.Del(embedHeaderName)
	req.Header.Del(embedSessionHeaderName)
	req.Header.Del("X-Forwarded-For")
	req.Header.Del("X-Real-IP")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	c.Abort()
	v.admin.api.ServeHTTP(c.Writer, req)
}
