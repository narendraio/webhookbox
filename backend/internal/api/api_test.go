package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/webhookbox/webhookbox/backend/internal/config"
	"github.com/webhookbox/webhookbox/backend/internal/redisx"
	"github.com/webhookbox/webhookbox/backend/internal/store"
	"github.com/webhookbox/webhookbox/backend/internal/testutil"
)

const testOrigin = "http://dashboard.test"

type testEnv struct {
	t   *testing.T
	srv *httptest.Server
	st  *store.Store
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	pool := testutil.DB(t)
	cfg := &config.Config{
		Env:                  "test",
		JWTSecret:            strings.Repeat("x", 32),
		SessionTTL:           time.Hour,
		AllowRegistration:    true,
		DashboardOrigin:      testOrigin,
		IngestPublicURL:      "http://ingest.test",
		DefaultRetentionDays: 7,
		IngestMaxBodyBytes:   1 << 20,
	}
	rdb, _ := redisx.New("redis://127.0.0.1:6399/0") // unused/unreachable on purpose
	t.Cleanup(func() { _ = rdb.Close() })
	st := store.New(pool)
	h, err := New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), st, rdb).Handler()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &testEnv{t: t, srv: srv, st: st}
}

// client returns an HTTP client with its own cookie jar (one browser session).
func (e *testEnv) client() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

func (e *testEnv) do(c *http.Client, method, path string, body any, headers map[string]string) (int, map[string]any) {
	e.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, r)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", testOrigin)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (e *testEnv) register(c *http.Client, email string) (userID, projectID string) {
	e.t.Helper()
	status, body := e.do(c, "POST", "/api/v1/auth/register",
		map[string]string{"email": email, "password": "password123", "name": "Test"}, nil)
	if status != http.StatusCreated {
		e.t.Fatalf("register: %d %v", status, body)
	}
	user := body["user"].(map[string]any)
	project := body["projects"].([]any)[0].(map[string]any)
	return user["id"].(string), project["id"].(string)
}

func TestAuthFlow(t *testing.T) {
	e := newTestEnv(t)
	c := e.client()

	if status, _ := e.do(c, "GET", "/api/v1/auth/me", nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("me before login: %d", status)
	}

	e.register(c, "Alice@Example.com")

	status, body := e.do(c, "GET", "/api/v1/auth/me", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me: %d %v", status, body)
	}
	if got := body["user"].(map[string]any)["email"]; got != "alice@example.com" {
		t.Errorf("email = %v, want normalised", got)
	}
	if _, leaked := body["user"].(map[string]any)["password_hash"]; leaked {
		t.Error("password hash leaked")
	}

	if status, _ := e.do(e.client(), "POST", "/api/v1/auth/register",
		map[string]string{"email": "alice@example.com", "password": "password123"}, nil); status != http.StatusConflict {
		t.Errorf("duplicate register: %d", status)
	}

	if status, _ := e.do(c, "POST", "/api/v1/auth/logout", nil, nil); status != http.StatusNoContent {
		t.Errorf("logout: %d", status)
	}
	if status, _ := e.do(c, "GET", "/api/v1/auth/me", nil, nil); status != http.StatusUnauthorized {
		t.Errorf("me after logout: %d", status)
	}

	if status, _ := e.do(c, "POST", "/api/v1/auth/login",
		map[string]string{"email": "alice@example.com", "password": "wrong-password"}, nil); status != http.StatusUnauthorized {
		t.Errorf("login wrong password: %d", status)
	}
	if status, _ := e.do(c, "POST", "/api/v1/auth/login",
		map[string]string{"email": "ALICE@example.com", "password": "password123"}, nil); status != http.StatusOK {
		t.Errorf("login: %d", status)
	}
	if status, _ := e.do(c, "GET", "/api/v1/auth/me", nil, nil); status != http.StatusOK {
		t.Errorf("me after login: %d", status)
	}
}

func TestRegisterValidation(t *testing.T) {
	e := newTestEnv(t)
	cases := []map[string]string{
		{"email": "not-an-email", "password": "password123"},
		{"email": "a@b.co", "password": "short"},
		{"email": "a@b.co"},
	}
	for _, body := range cases {
		if status, out := e.do(e.client(), "POST", "/api/v1/auth/register", body, nil); status != http.StatusBadRequest {
			t.Errorf("%v: status %d %v", body, status, out)
		}
	}
}

func TestCrossOriginRejected(t *testing.T) {
	e := newTestEnv(t)
	status, _ := e.do(e.client(), "POST", "/api/v1/auth/register",
		map[string]string{"email": "evil@example.com", "password": "password123"},
		map[string]string{"Origin": "https://evil.example"})
	if status != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", status)
	}
}

func TestProjectIsolation(t *testing.T) {
	e := newTestEnv(t)
	alice, bob := e.client(), e.client()
	_, aliceProject := e.register(alice, "alice@example.com")
	e.register(bob, "bob@example.com")

	if status, _ := e.do(alice, "GET", "/api/v1/projects/"+aliceProject, nil, nil); status != http.StatusOK {
		t.Errorf("owner get: %d", status)
	}
	for _, req := range []struct{ method, path string }{
		{"GET", "/api/v1/projects/" + aliceProject},
		{"GET", "/api/v1/projects/" + aliceProject + "/settings"},
		{"PATCH", "/api/v1/projects/" + aliceProject},
		{"GET", "/api/v1/projects/" + aliceProject + "/api-keys"},
	} {
		if status, _ := e.do(bob, req.method, req.path, map[string]string{"name": "x"}, nil); status != http.StatusNotFound {
			t.Errorf("bob %s %s: %d, want 404", req.method, req.path, status)
		}
	}
}

func TestSettingsAndProjects(t *testing.T) {
	e := newTestEnv(t)
	c := e.client()
	_, projectID := e.register(c, "carol@example.com")

	status, body := e.do(c, "PUT", "/api/v1/projects/"+projectID+"/settings", map[string]int{"retention_days": 30}, nil)
	if status != http.StatusOK || body["retention_days"].(float64) != 30 {
		t.Fatalf("update settings: %d %v", status, body)
	}
	if status, _ := e.do(c, "PUT", "/api/v1/projects/"+projectID+"/settings", map[string]int{"retention_days": 999}, nil); status != http.StatusBadRequest {
		t.Errorf("invalid retention: %d", status)
	}
	if status, _ := e.do(c, "DELETE", "/api/v1/projects/"+projectID, nil, nil); status != http.StatusConflict {
		t.Errorf("delete only project: %d", status)
	}
	status, created := e.do(c, "POST", "/api/v1/projects", map[string]string{"name": "Second"}, nil)
	if status != http.StatusCreated {
		t.Fatalf("create project: %d", status)
	}
	if status, _ := e.do(c, "DELETE", "/api/v1/projects/"+created["id"].(string), nil, nil); status != http.StatusNoContent {
		t.Errorf("delete second project: %d", status)
	}
}

func TestAPIKeys(t *testing.T) {
	e := newTestEnv(t)
	c := e.client()
	_, projectID := e.register(c, "dave@example.com")
	_, otherProject := e.register(e.client(), "erin@example.com")

	status, body := e.do(c, "POST", "/api/v1/projects/"+projectID+"/api-keys", map[string]any{"name": "CI"}, nil)
	if status != http.StatusCreated {
		t.Fatalf("create key: %d %v", status, body)
	}
	key := body["key"].(string)
	keyID := body["id"].(string)

	anon := &http.Client{}
	bearer := map[string]string{"Authorization": "Bearer " + key, "Origin": ""}

	if status, _ := e.do(anon, "GET", "/api/v1/projects/"+projectID, nil, bearer); status != http.StatusOK {
		t.Errorf("key on own project: %d", status)
	}
	if status, _ := e.do(anon, "GET", "/api/v1/projects/"+otherProject, nil, bearer); status != http.StatusNotFound {
		t.Errorf("key on other project: %d", status)
	}
	if status, _ := e.do(anon, "GET", "/api/v1/projects/"+projectID+"/api-keys", nil, bearer); status != http.StatusForbidden {
		t.Errorf("key managing keys: %d", status)
	}
	if status, _ := e.do(anon, "GET", "/api/v1/auth/me", nil, bearer); status != http.StatusForbidden {
		t.Errorf("key on /me: %d", status)
	}

	if status, _ := e.do(c, "DELETE", "/api/v1/projects/"+projectID+"/api-keys/"+keyID, nil, nil); status != http.StatusNoContent {
		t.Fatalf("revoke: %d", status)
	}
	if status, _ := e.do(anon, "GET", "/api/v1/projects/"+projectID, nil, bearer); status != http.StatusUnauthorized {
		t.Errorf("revoked key: %d", status)
	}
}

func TestLoginRateLimit(t *testing.T) {
	e := newTestEnv(t)
	c := e.client()
	var last int
	for range 12 {
		last, _ = e.do(c, "POST", "/api/v1/auth/login",
			map[string]string{"email": "nobody@example.com", "password": "password123"}, nil)
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("last status = %d, want 429", last)
	}
}
