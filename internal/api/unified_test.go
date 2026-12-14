package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"cpa-usage-keeper/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

func TestUnifiedLoginAndDispatch(t *testing.T) {
	f := viewFixture{}
	key := strings.Repeat("c", 64)
	files := fstest.MapFS{"index.html": {Data: []byte("<head></head>")}}
	hash := testViewerHash(t)
	secret, err := bcrypt.GenerateFromPassword([]byte("operator"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	ac := AuthConfig{Enabled: true, LoginPasswordHash: string(secret), SessionTTL: time.Hour}
	manager := auth.NewSessionManager(ac.SessionTTL)
	a := NewAuthHandler(ac, manager)
	full := NewRouter(nil, nil, f, nil, ac, a, "", OptionalProviders{UsageIdentity: f})
	r, err := NewUnifiedRouter(files, key, hash, f, f, f, nil, a, full)
	if err != nil {
		t.Fatal(err)
	}
	const login = "/api/v1/auth/login"
	const session = "/api/v1/auth/session"
	const logout = "/api/v1/auth/logout"
	const sessions = "/api/v1/auth/sessions"
	const page = "/api/v1/usage/identities/page?auth_type=1&active_only=true"
	const vlogin = `{"password":"viewer-test-secret","role":"admin"}`
	const alogin = `{"password":"operator"}`
	old, _, err := manager.Create()
	if err != nil {
		t.Fatal(err)
	}
	req := func(method, path, body string, ck *http.Cookie, want int) (string, *http.Cookie) {
		t.Helper()
		p := httptest.NewRequest(method, "https://app.example.org"+path, strings.NewReader(body))
		p.Header.Set("X-Keeper-View", key)
		p.Header.Set("X-CPA-Usage-Keeper-Request", "fetch")
		p.Header.Set("X-Keeper-Client", "192.0.2.5")
		p.Header.Set("Content-Type", "application/json")
		p.Header.Set("Origin", "https://app.example.org")
		p.Header.Set(embedHeaderName, embedHeaderValueCPAMC)
		p.Header.Set(embedSessionHeaderName, old)
		p.AddCookie(&http.Cookie{Name: sessionCookieName, Value: old})
		if ck != nil {
			p.AddCookie(ck)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, p)
		if w.Code != want {
			t.Fatalf("%s %s: got %d expected %d", method, path, w.Code, want)
		}
		if strings.Contains(w.Body.String(), old) {
			t.Fatal("token exposed")
		}
		if cs := w.Result().Cookies(); len(cs) != 0 {
			return w.Body.String(), cs[0]
		}
		return w.Body.String(), nil
	}
	role := func(ck *http.Cookie, want string) {
		t.Helper()
		s, _ := req("GET", session, "", ck, 200)
		var x sessionResponse
		if json.Unmarshal([]byte(s), &x) != nil || x.Authenticated != (want != "") || string(x.Role) != want {
			t.Fatalf("session mismatch %s", s)
		}
	}
	role(nil, "")
	req("GET", page, "", nil, 401)
	req("GET", sessions, "", nil, 404)
	req("POST", login, `{"password":"bad"}`, nil, 401)
	_, v := req("POST", login, vlogin, nil, 204)
	if v == nil || v.Name != "__Host-keeper-session" || !v.Secure || !v.HttpOnly || v.MaxAge != 604800 {
		t.Fatal("missing viewer cookie")
	}
	role(v, "viewer")
	req("GET", sessions, "", v, 404)
	req("GET", "/settings", "", v, 404)
	req("POST", "/api/v1/quota/refresh", "{}", v, 404)
	req("DELETE", sessions+"/1", "", v, 404)
	masked, _ := req("GET", page, "", v, 200)
	if !strings.Contains(masked, "alp***@example.invalid") || strings.Contains(masked, canary) {
		t.Fatal("viewer not masked")
	}
	_, a1 := req("POST", login, alogin, v, 204)
	if a1 == nil || a1.Name != v.Name || a1.MaxAge != 3600 || a1.Value == v.Value {
		t.Fatal("admin session not replaced")
	}
	role(v, "")
	role(a1, "admin")
	forged := *a1
	forged.Value = old
	role(&forged, "")
	forged.Value = a1.Value[:64] + ".invalid"
	role(&forged, "")
	req("GET", sessions, "", &forged, 404)
	html, _ := req("GET", "/settings", "", a1, 200)
	if !strings.Contains(html, "__KEEPER_UNIFIED__=true") || !strings.Contains(html, "__KEEPER_VIEWER__=false") {
		t.Fatal("admin bootstrap")
	}
	raw, _ := req("GET", page, "", a1, 200)
	if !strings.Contains(raw, address) {
		t.Fatal("admin page did not load actual identity")
	}
	sessionsJSON, _ := req("GET", sessions, "", a1, 200)
	if !strings.Contains(sessionsJSON, `"current":true`) {
		t.Fatal("session management unavailable")
	}
	_, v2 := req("POST", login, vlogin, a1, 204)
	role(a1, "")
	role(v2, "viewer")
	req("GET", sessions, "", v2, 404)
	_, a2 := req("POST", login, alogin, v2, 204)
	req("POST", logout, "", a2, 204)
	role(a2, "")
	req("GET", page, "", a2, 401)
	if _, ok := manager.Get(old); !ok {
		t.Fatal("legacy session modified")
	}
	a.config.LoginPasswordHash = hash
	req("POST", login, vlogin, nil, 401)
	a.config.Enabled = false
	if _, err = NewUnifiedRouter(files, key, hash, f, f, f, nil, a, full); err == nil {
		t.Fatal("disabled admin auth was accepted")
	}
}

func TestRetiredAdminListener(t *testing.T) {
	r := NewHealthRouter("/keeper")
	for p, want := range map[string]int{"/keeper/healthz": 200, "/keeper": 404, "/keeper/": 404, "/keeper/api/v1/auth/session": 404, "/api/v1/status": 404} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != want {
			t.Fatalf("%s %d", p, w.Code)
		}
	}
}
