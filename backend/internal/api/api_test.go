package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/narendraio/webhookbox/backend/internal/config"
	"github.com/narendraio/webhookbox/backend/internal/redisx"
	"github.com/narendraio/webhookbox/backend/internal/store"
	"github.com/narendraio/webhookbox/backend/internal/testutil"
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

func TestEndpointsAndEvents(t *testing.T) {
	e := newTestEnv(t)
	c := e.client()
	_, projectID := e.register(c, "frank@example.com")
	base := "/api/v1/projects/" + projectID

	status, ep := e.do(c, "POST", base+"/endpoints", map[string]string{"name": "Stripe"}, nil)
	if status != http.StatusCreated {
		t.Fatalf("create endpoint: %d %v", status, ep)
	}
	epID := ep["id"].(string)
	token := ep["token"].(string)
	if len(token) != 32 || ep["url"] != "http://ingest.test/h/"+token {
		t.Errorf("token/url: %v %v", token, ep["url"])
	}

	status, upd := e.do(c, "PATCH", base+"/endpoints/"+epID,
		map[string]any{"enabled": false, "response_status": 500, "response_headers": map[string]string{"X-A": "1"}}, nil)
	if status != http.StatusOK || upd["enabled"] != false || upd["response_status"].(float64) != 500 || upd["name"] != "Stripe" {
		t.Fatalf("update: %d %v", status, upd)
	}
	if status, _ := e.do(c, "PATCH", base+"/endpoints/"+epID,
		map[string]any{"response_headers": map[string]string{"Bad Header": "x"}}, nil); status != http.StatusBadRequest {
		t.Errorf("bad header accepted: %d", status)
	}
	if status, _ := e.do(c, "PATCH", base+"/endpoints/"+epID, map[string]any{"response_status": 99}, nil); status != http.StatusBadRequest {
		t.Errorf("bad status accepted: %d", status)
	}

	// Insert events directly (ingest has its own tests).
	ctx := context.Background()
	pid, _ := uuid.Parse(projectID)
	eid, _ := uuid.Parse(epID)
	for i, m := range []string{"POST", "POST", "GET"} {
		ev := &store.Event{EndpointID: eid, ProjectID: pid, Method: m, Path: "/p", Query: map[string][]string{},
			Headers: map[string][]string{"X-N": {strconv.Itoa(i)}}, Body: []byte(`{"n":` + strconv.Itoa(i) + `}`),
			ResponseStatus: []int{200, 500, 404}[i], ReceivedAt: time.Now()}
		if err := e.st.InsertEvent(ctx, ev); err != nil {
			t.Fatal(err)
		}
	}

	checkTotal := func(query string, want float64) {
		t.Helper()
		status, body := e.do(c, "GET", base+"/events"+query, nil, nil)
		if status != http.StatusOK || body["total"].(float64) != want {
			t.Errorf("events%s: %d total=%v want %v", query, status, body["total"], want)
		}
	}
	checkTotal("", 3)
	checkTotal("?method=post", 2)
	checkTotal("?status=5xx", 1)
	checkTotal("?status=404", 1)
	checkTotal(`?q="n":2`, 1)
	checkTotal("?endpoint_id="+epID+"&per_page=1", 3)
	if status, _ := e.do(c, "GET", base+"/events?status=abc", nil, nil); status != http.StatusBadRequest {
		t.Errorf("bad status filter: %d", status)
	}

	_, list := e.do(c, "GET", base+"/events?per_page=1", nil, nil)
	first := list["data"].([]any)[0].(map[string]any)
	status, detail := e.do(c, "GET", base+"/events/"+first["id"].(string), nil, nil)
	if status != http.StatusOK || detail["body_text"] == nil || detail["body_base64"] == "" || detail["endpoint_name"] != "Stripe" {
		t.Fatalf("event detail: %d %v", status, detail)
	}

	// Another user cannot see the event.
	other := e.client()
	_, otherProject := e.register(other, "grace@example.com")
	if status, _ := e.do(other, "GET", "/api/v1/projects/"+otherProject+"/events/"+first["id"].(string), nil, nil); status != http.StatusNotFound {
		t.Errorf("cross-project event read: %d", status)
	}

	if status, _ := e.do(c, "DELETE", base+"/events/"+first["id"].(string), nil, nil); status != http.StatusNoContent {
		t.Errorf("delete event: %d", status)
	}
	status, cleared := e.do(c, "DELETE", base+"/events?endpoint_id="+epID, nil, nil)
	if status != http.StatusOK || cleared["deleted"].(float64) != 2 {
		t.Errorf("clear: %d %v", status, cleared)
	}

	status, stats := e.do(c, "GET", base+"/stats", nil, nil)
	if status != http.StatusOK || stats["endpoints"].(float64) != 1 || len(stats["hourly"].([]any)) != 24 {
		t.Errorf("stats: %d %v", status, stats)
	}

	if status, _ := e.do(c, "DELETE", base+"/endpoints/"+epID, nil, nil); status != http.StatusNoContent {
		t.Errorf("delete endpoint: %d", status)
	}
}

func TestRulesAPI(t *testing.T) {
	e := newTestEnv(t)
	c := e.client()
	_, projectID := e.register(c, "rules@example.com")
	base := "/api/v1/projects/" + projectID
	_, ep := e.do(c, "POST", base+"/endpoints", map[string]string{"name": "R"}, nil)
	path := base + "/endpoints/" + ep["id"].(string) + "/rules"

	valid := map[string]any{"rules": []map[string]any{{
		"name": "Fail POSTs", "enabled": true, "conditions": []map[string]string{{"field": "method", "op": "equals", "value": "post"}},
		"response_status": 500,
	}}}
	status, body := e.do(c, "PUT", path, valid, nil)
	if status != http.StatusOK {
		t.Fatalf("put rules: %d %v", status, body)
	}
	saved := body["data"].([]any)[0].(map[string]any)
	if saved["match_mode"] != "all" || saved["conditions"].([]any)[0].(map[string]any)["value"] != "POST" {
		t.Errorf("normalisation: %v", saved)
	}
	if status, body := e.do(c, "GET", path, nil, nil); status != http.StatusOK || len(body["data"].([]any)) != 1 {
		t.Errorf("get rules: %d %v", status, body)
	}
	invalid := map[string]any{"rules": []map[string]any{{"name": "x", "response_status": 500}}}
	if status, _ := e.do(c, "PUT", path, invalid, nil); status != http.StatusBadRequest {
		t.Errorf("rule without trigger accepted: %d", status)
	}
	other := e.client()
	_, otherProject := e.register(other, "rules2@example.com")
	if status, _ := e.do(other, "PUT", "/api/v1/projects/"+otherProject+"/endpoints/"+ep["id"].(string)+"/rules", valid, nil); status != http.StatusNotFound {
		t.Errorf("cross-project rules write: %d", status)
	}
	if status, body := e.do(c, "PUT", path, map[string]any{"rules": []any{}}, nil); status != http.StatusOK || len(body["data"].([]any)) != 0 {
		t.Errorf("clear rules: %d %v", status, body)
	}
}

func TestAlertsAPI(t *testing.T) {
	e := newTestEnv(t)
	c := e.client()
	_, projectID := e.register(c, "alertsapi@example.com")
	base := "/api/v1/projects/" + projectID + "/alerts"

	cases := []struct {
		body map[string]any
		want int
	}{
		{map[string]any{"name": "a", "trigger": "event", "channel": "slack", "target": "https://hooks.slack.com/x"}, http.StatusCreated},
		{map[string]any{"name": "b", "trigger": "status_class", "status_class": 5, "channel": "webhook", "target": "https://example.com"}, http.StatusCreated},
		{map[string]any{"name": "c", "trigger": "silence", "silence_minutes": 30, "channel": "email", "target": "ops@example.com"}, http.StatusCreated},
		{map[string]any{"name": "d", "trigger": "status_class", "channel": "slack", "target": "https://x.io"}, http.StatusBadRequest},
		{map[string]any{"name": "e", "trigger": "event", "channel": "slack", "target": "ftp://x"}, http.StatusBadRequest},
		{map[string]any{"name": "f", "trigger": "event", "channel": "email", "target": "not-an-email"}, http.StatusBadRequest},
		{map[string]any{"name": "g", "trigger": "event", "channel": "sms", "target": "1"}, http.StatusBadRequest},
		{map[string]any{"name": "h", "trigger": "event", "channel": "slack", "target": "https://x.io", "endpoint_id": uuid.NewString()}, http.StatusBadRequest},
	}
	var firstID string
	for i, tc := range cases {
		status, body := e.do(c, "POST", base, tc.body, nil)
		if status != tc.want {
			t.Errorf("case %d: %d %v", i, status, body)
		}
		if i == 0 {
			firstID = body["id"].(string)
		}
	}
	_, list := e.do(c, "GET", base, nil, nil)
	if len(list["data"].([]any)) != 3 || list["email_available"] != false {
		t.Errorf("list: %v", list)
	}

	// Loopback targets are blocked by the SSRF guard, and the attempt is recorded.
	status, _ := e.do(c, "PUT", base+"/"+firstID,
		map[string]any{"name": "a", "trigger": "event", "channel": "webhook", "target": "http://127.0.0.1:9/hook"}, nil)
	if status != http.StatusOK {
		t.Fatalf("update: %d", status)
	}
	status, res := e.do(c, "POST", base+"/"+firstID+"/test", nil, nil)
	if status != http.StatusOK || res["success"] != false || !strings.Contains(res["error"].(string), "private") {
		t.Errorf("test to loopback: %d %v", status, res)
	}
	_, deliveries := e.do(c, "GET", base+"/"+firstID+"/deliveries", nil, nil)
	if len(deliveries["data"].([]any)) != 1 {
		t.Errorf("deliveries: %v", deliveries)
	}

	other := e.client()
	_, otherProject := e.register(other, "alertsapi2@example.com")
	if status, _ := e.do(other, "DELETE", "/api/v1/projects/"+otherProject+"/alerts/"+firstID, nil, nil); status != http.StatusNotFound {
		t.Errorf("cross-project delete: %d", status)
	}
	if status, _ := e.do(c, "DELETE", base+"/"+firstID, nil, nil); status != http.StatusNoContent {
		t.Errorf("delete: %d", status)
	}
}

func TestTeamsAndSharing(t *testing.T) {
	e := newTestEnv(t)
	owner, viewer := e.client(), e.client()
	_, projectID := e.register(owner, "owner@example.com")
	e.register(viewer, "viewer@example.com")
	base := "/api/v1/projects/" + projectID

	// Existing users are added directly.
	status, res := e.do(owner, "POST", base+"/members", map[string]string{"email": "viewer@example.com", "role": "viewer"}, nil)
	if status != http.StatusCreated || res["added"] != true {
		t.Fatalf("add viewer: %d %v", status, res)
	}
	if status, _ := e.do(viewer, "GET", base+"/endpoints", nil, nil); status != http.StatusOK {
		t.Errorf("viewer read: %d", status)
	}
	if status, _ := e.do(viewer, "POST", base+"/endpoints", map[string]string{"name": "x"}, nil); status != http.StatusForbidden {
		t.Errorf("viewer write: %d", status)
	}
	if status, _ := e.do(viewer, "GET", base+"/api-keys", nil, nil); status != http.StatusForbidden {
		t.Errorf("viewer api keys: %d", status)
	}

	// Unknown emails get an invitation link that only that email can accept.
	status, res = e.do(owner, "POST", base+"/members", map[string]string{"email": "new@example.com", "role": "editor"}, nil)
	if status != http.StatusCreated || res["added"] != false {
		t.Fatalf("invite: %d %v", status, res)
	}
	token := strings.TrimPrefix(res["invite_url"].(string), testOrigin+"/invite/")
	if status, _ := e.do(viewer, "POST", "/api/v1/invitations/"+token+"/accept", nil, nil); status != http.StatusNotFound {
		t.Errorf("wrong user accepted invitation: %d", status)
	}
	invitee := e.client()
	e.register(invitee, "new@example.com")
	if status, res := e.do(invitee, "POST", "/api/v1/invitations/"+token+"/accept", nil, nil); status != http.StatusOK {
		t.Fatalf("accept: %d %v", status, res)
	}
	if status, _ := e.do(invitee, "POST", base+"/endpoints", map[string]string{"name": "by editor"}, nil); status != http.StatusCreated {
		t.Errorf("editor write: %d", status)
	}

	// The last owner cannot leave or be demoted.
	_, me := e.do(owner, "GET", "/api/v1/auth/me", nil, nil)
	ownerID := me["user"].(map[string]any)["id"].(string)
	if status, _ := e.do(owner, "PATCH", base+"/members/"+ownerID, map[string]string{"role": "viewer"}, nil); status != http.StatusConflict {
		t.Errorf("demote last owner: %d", status)
	}

	// Share links: public, redacted, revocable.
	pid, _ := uuid.Parse(projectID)
	_, ep := e.do(owner, "POST", base+"/endpoints", map[string]string{"name": "S"}, nil)
	eid, _ := uuid.Parse(ep["id"].(string))
	ev := &store.Event{EndpointID: eid, ProjectID: pid, Method: "POST", Path: "/", Query: map[string][]string{},
		Headers: map[string][]string{"Authorization": {"Bearer secret"}, "Stripe-Signature": {"v1=x"}, "X-Ok": {"1"}},
		Body: []byte("{}"), SourceIP: "203.0.113.9", ResponseStatus: 200, ReceivedAt: time.Now()}
	if err := e.st.InsertEvent(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	if status, _ := e.do(viewer, "POST", base+"/events/"+ev.ID.String()+"/shares", map[string]int{"expires_in_hours": 24}, nil); status != http.StatusForbidden {
		t.Errorf("viewer share: %d", status)
	}
	status, res = e.do(owner, "POST", base+"/events/"+ev.ID.String()+"/shares", map[string]int{"expires_in_hours": 24}, nil)
	if status != http.StatusCreated {
		t.Fatalf("share: %d %v", status, res)
	}
	shareToken := strings.TrimPrefix(res["url"].(string), testOrigin+"/share/")
	shareID := res["share"].(map[string]any)["id"].(string)

	status, pub := e.do(&http.Client{}, "GET", "/api/v1/shared/"+shareToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("public share: %d %v", status, pub)
	}
	pe := pub["event"].(map[string]any)
	hdr := pe["headers"].(map[string]any)
	if pe["source_ip"] != "" || hdr["Authorization"].([]any)[0] != "[redacted]" || hdr["Stripe-Signature"].([]any)[0] != "[redacted]" || hdr["X-Ok"].([]any)[0] != "1" {
		t.Errorf("redaction: %v", pe)
	}
	if status, _ := e.do(owner, "DELETE", base+"/shares/"+shareID, nil, nil); status != http.StatusNoContent {
		t.Errorf("revoke share: %d", status)
	}
	if status, _ := e.do(&http.Client{}, "GET", "/api/v1/shared/"+shareToken, nil, nil); status != http.StatusNotFound {
		t.Errorf("revoked share still public: %d", status)
	}
}
