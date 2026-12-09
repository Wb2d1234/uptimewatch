package httptransport_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/Wb2d1234/uptimewatch/backend/internal/config"
	"github.com/Wb2d1234/uptimewatch/backend/internal/service"
	httptransport "github.com/Wb2d1234/uptimewatch/backend/internal/transport/http"
	"github.com/Wb2d1234/uptimewatch/backend/internal/transport/http/dto"
)

const testSecret = "test-secret-test-secret-123456"

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	auth := service.NewAuthService(newFakeUsers(), testSecret, time.Hour)
	mons := newFakeMonitors()
	cfg := &config.Config{CORSOrigin: "http://localhost:4200"}
	return httptransport.NewRouter(cfg, nil, auth, service.NewMonitorService(mons), service.NewStatsService(mons, nil))
}

func call(t *testing.T, r http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func expectStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("status = %d, want %d; body: %s", w.Code, want, w.Body.String())
	}
}

func decode(t *testing.T, w *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
		t.Fatalf("decode: %v; body: %s", err, w.Body.String())
	}
}

func register(t *testing.T, r http.Handler, email string) string {
	t.Helper()
	w := call(t, r, "POST", "/api/auth/register", "", map[string]any{"email": email, "password": "password123"})
	expectStatus(t, w, http.StatusCreated)
	var resp dto.AuthResponse
	decode(t, w, &resp)
	if resp.Token == "" {
		t.Fatal("empty token")
	}
	return resp.Token
}

func TestAuthFlow(t *testing.T) {
	r := newTestRouter()
	register(t, r, "test@example.com")

	t.Run("duplicate email, any case -> 409", func(t *testing.T) {
		w := call(t, r, "POST", "/api/auth/register", "", map[string]any{"email": "TEST@example.com", "password": "password123"})
		expectStatus(t, w, http.StatusConflict)
	})
	t.Run("short password -> 400", func(t *testing.T) {
		w := call(t, r, "POST", "/api/auth/register", "", map[string]any{"email": "a@example.com", "password": "short"})
		expectStatus(t, w, http.StatusBadRequest)
	})
	t.Run("bad email -> 400", func(t *testing.T) {
		w := call(t, r, "POST", "/api/auth/register", "", map[string]any{"email": "not-an-email", "password": "password123"})
		expectStatus(t, w, http.StatusBadRequest)
	})
	t.Run("login ok -> 200 and token", func(t *testing.T) {
		w := call(t, r, "POST", "/api/auth/login", "", map[string]any{"email": "test@example.com", "password": "password123"})
		expectStatus(t, w, http.StatusOK)
		var resp dto.AuthResponse
		decode(t, w, &resp)
		if resp.Token == "" || resp.User.Email != "test@example.com" {
			t.Fatalf("unexpected response: %+v", resp)
		}
	})
	t.Run("wrong password and unknown email look the same -> 401", func(t *testing.T) {
		w1 := call(t, r, "POST", "/api/auth/login", "", map[string]any{"email": "test@example.com", "password": "wrong-password"})
		w2 := call(t, r, "POST", "/api/auth/login", "", map[string]any{"email": "nobody@example.com", "password": "password123"})
		expectStatus(t, w1, http.StatusUnauthorized)
		expectStatus(t, w2, http.StatusUnauthorized)
		if w1.Body.String() != w2.Body.String() {
			t.Fatalf("responses differ: %q vs %q", w1.Body.String(), w2.Body.String())
		}
	})
}

func TestProtectedRoutesRequireToken(t *testing.T) {
	r := newTestRouter()
	paths := []struct{ method, path string }{
		{"GET", "/api/auth/me"},
		{"GET", "/api/monitors"},
		{"POST", "/api/monitors"},
		{"GET", "/api/monitors/1"},
		{"GET", "/api/monitors/1/series"},
		{"GET", "/api/monitors/1/checks"},
		{"GET", "/api/monitors/1/incidents"},
		{"GET", "/api/reports/uptime"},
	}
	for _, p := range paths {
		w := call(t, r, p.method, p.path, "", nil)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s = %d, want 401", p.method, p.path, w.Code)
		}
	}
}

func TestJWTRejectsBadTokens(t *testing.T) {
	r := newTestRouter()
	alice := register(t, r, "alice@example.com")

	claims := jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}
	expired := jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour))}
	unknownUser := jwt.RegisteredClaims{Subject: "999", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}

	sign := func(c jwt.RegisteredClaims, key string) string {
		s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(key))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	noneAlg, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name  string
		token string
	}{
		{"signed with another key", sign(claims, "another-secret-another-secret")},
		{"expired", sign(expired, testSecret)},
		{"alg=none", noneAlg},
		{"garbage", "abc.def.ghi"},
		{"valid signature, user does not exist", sign(unknownUser, testSecret)},
		{"tampered payload", alice[:len(alice)-3] + "xyz"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := call(t, r, "GET", "/api/auth/me", tc.token, nil)
			expectStatus(t, w, http.StatusUnauthorized)
		})
	}
	expectStatus(t, call(t, r, "GET", "/api/auth/me", alice, nil), http.StatusOK)
}

func TestMonitorsCRUDAndIsolation(t *testing.T) {
	r := newTestRouter()
	alice := register(t, r, "alice@example.com")
	bob := register(t, r, "bob@example.com")

	w := call(t, r, "POST", "/api/monitors", alice, map[string]any{"name": "Site", "url": "http://8.8.8.8/health"})
	expectStatus(t, w, http.StatusCreated)
	var created dto.MonitorResponse
	decode(t, w, &created)
	if created.LastIsUp != nil || created.IntervalSec != 60 || created.ExpectedStatus != 200 || !created.IsActive {
		t.Fatalf("defaults not applied: %+v", created)
	}
	path := fmt.Sprintf("/api/monitors/%d", created.ID)

	expectStatus(t, call(t, r, "GET", path, bob, nil), http.StatusNotFound)
	expectStatus(t, call(t, r, "PUT", path, bob, map[string]any{"name": "Hacked", "url": "http://8.8.8.8"}), http.StatusNotFound)
	expectStatus(t, call(t, r, "DELETE", path, bob, nil), http.StatusNotFound)
	expectStatus(t, call(t, r, "GET", path+"/series", bob, nil), http.StatusNotFound)
	expectStatus(t, call(t, r, "GET", path+"/checks", bob, nil), http.StatusNotFound)
	expectStatus(t, call(t, r, "GET", path+"/incidents", bob, nil), http.StatusNotFound)

	w = call(t, r, "GET", "/api/monitors", bob, nil)
	expectStatus(t, w, http.StatusOK)
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("bob's list = %s, want []", w.Body.String())
	}

	w = call(t, r, "GET", "/api/monitors", alice, nil)
	var list []dto.MonitorResponse
	decode(t, w, &list)
	if len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("alice's list = %+v", list)
	}

	expectStatus(t, call(t, r, "GET", path+"/series?range=1y", alice, nil), http.StatusBadRequest)

	w = call(t, r, "PUT", path, alice, map[string]any{"name": "Renamed", "url": "http://8.8.8.8/health", "is_active": false})
	expectStatus(t, w, http.StatusOK)
	var updated dto.MonitorResponse
	decode(t, w, &updated)
	if updated.Name != "Renamed" || updated.IsActive {
		t.Fatalf("update not applied: %+v", updated)
	}

	expectStatus(t, call(t, r, "DELETE", path, alice, nil), http.StatusNoContent)
	expectStatus(t, call(t, r, "GET", path, alice, nil), http.StatusNotFound)
	expectStatus(t, call(t, r, "DELETE", path, alice, nil), http.StatusNotFound)
}

func TestMonitorValidation(t *testing.T) {
	r := newTestRouter()
	token := register(t, r, "alice@example.com")

	bad := []struct {
		name string
		body map[string]any
	}{
		{"no name", map[string]any{"url": "http://8.8.8.8"}},
		{"blank name", map[string]any{"name": "   ", "url": "http://8.8.8.8"}},
		{"no url", map[string]any{"name": "x"}},
		{"interval too small", map[string]any{"name": "x", "url": "http://8.8.8.8", "interval_sec": 5}},
		{"timeout too big", map[string]any{"name": "x", "url": "http://8.8.8.8", "timeout_sec": 99}},
		{"status out of range", map[string]any{"name": "x", "url": "http://8.8.8.8", "expected_status": 700}},
		{"ftp scheme", map[string]any{"name": "x", "url": "ftp://8.8.8.8"}},
		{"not a url", map[string]any{"name": "x", "url": "not a url"}},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			expectStatus(t, call(t, r, "POST", "/api/monitors", token, tc.body), http.StatusBadRequest)
		})
	}
}

func TestMonitorRejectsInternalTargets(t *testing.T) {
	r := newTestRouter()
	token := register(t, r, "alice@example.com")

	urls := []string{
		"http://localhost:3000", "http://127.0.0.1", "http://[::1]/",
		"http://10.0.0.5", "http://192.168.1.1", "http://172.16.0.1",
		"http://169.254.169.254/latest/meta-data", "http://0.0.0.0",
	}
	for _, u := range urls {
		t.Run(u, func(t *testing.T) {
			w := call(t, r, "POST", "/api/monitors", token, map[string]any{"name": "ssrf", "url": u})
			expectStatus(t, w, http.StatusBadRequest)
			if !strings.Contains(w.Body.String(), "not allowed") {
				t.Fatalf("body = %s, want 'not allowed'", w.Body.String())
			}
		})
	}
}
