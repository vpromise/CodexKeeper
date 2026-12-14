package api

import (
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"cpa-usage-keeper/internal/auth"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const (
	viewerCookie = "__Host-keeper-view"
	viewerTTL    = 7 * 24 * time.Hour
)

// Viewer sessions have a separate, process-local store. A restart, password
// change or rollback invalidates them without affecting admin sessions.
type viewerAuth struct {
	admin    *unifiedAdmin
	hash     []byte
	sessions *auth.SessionManager
	limiter  *auth.LoginAttemptLimiter
}

func newViewerAuth(hash string) *viewerAuth {
	return &viewerAuth{
		hash:     []byte(hash),
		sessions: auth.NewSessionManager(viewerTTL),
		limiter:  auth.NewLoginAttemptLimiter(auth.LoginAttemptLimiterOptions{}),
	}
}

func (v *viewerAuth) cookieName() string {
	if v.admin != nil {
		return "__Host-keeper-session"
	}
	return viewerCookie
}

func (v *viewerAuth) sessionToken(c *gin.Context) string {
	cookie, err := c.Request.Cookie(v.cookieName())
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (v *viewerAuth) valid(c *gin.Context) bool {
	s, ok := v.sessions.Get(v.sessionToken(c))
	return ok && s.Role == auth.RoleCustomerViewer
}

func (v *viewerAuth) require(c *gin.Context) {
	if !v.valid(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	c.Next()
}

func (v *viewerAuth) session(c *gin.Context) {
	if _, ok := v.adminToken(c); ok {
		c.JSON(http.StatusOK, gin.H{"authenticated": true, "role": auth.RoleAdmin})
		return
	}
	if !v.valid(c) {
		c.JSON(http.StatusOK, gin.H{"authenticated": false})
		return
	}
	c.JSON(http.StatusOK, gin.H{"authenticated": true, "role": auth.RoleCustomerViewer})
}

func (v *viewerAuth) setCookie(c *gin.Context, token string, expiry time.Time, age int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: v.cookieName(), Value: token, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: expiry, MaxAge: age})
}

func (v *viewerAuth) login(c *gin.Context) {
	// The local gateway replaces this header with the peer address. Do not
	// trust client-supplied X-Forwarded-For chains on the loopback listener.
	ip, err := netip.ParseAddr(c.GetHeader("X-Keeper-Client"))
	source := c.RemoteIP()
	if err == nil {
		source = ip.Unmap().String()
	}
	if ok, wait := v.limiter.Allow(source); !ok {
		c.Header("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
		c.Status(http.StatusTooManyRequests)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
	var input struct {
		Password string `json:"password"`
	}
	if c.ContentType() != "application/json" || c.ShouldBindJSON(&input) != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	viewer := len(input.Password) > 0 && len(input.Password) <= 72 && bcrypt.CompareHashAndPassword(v.hash, []byte(input.Password)) == nil
	admin := v.admin != nil && v.admin.handler.matchesPassword(input.Password)
	// Refuse ambiguous credentials even when independent salted hashes differ.
	if viewer == admin {
		c.Status(http.StatusUnauthorized)
		return
	}
	var token string
	var expires time.Time
	age := viewerTTL
	if admin {
		h := v.admin.handler
		token, expires, err = h.sessions.CreateWithSourceAndMetadata(auth.SessionSourceStandard, auth.SessionClientMetadata{IP: source, UserAgent: c.Request.UserAgent()})
		age = h.config.SessionTTL
		token = v.admin.seal(token)
	} else {
		token, expires, err = v.sessions.CreateCustomerViewer()
	}
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	v.revoke(c)
	v.limiter.Reset(source)
	v.setCookie(c, token, expires, int(age/time.Second))
	c.Status(http.StatusNoContent)
}

func (v *viewerAuth) logout(c *gin.Context) {
	v.revoke(c)
	v.setCookie(c, "", time.Unix(1, 0), -1)
	c.Status(http.StatusNoContent)
}
