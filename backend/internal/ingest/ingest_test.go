package ingest

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/narendraio/webhookbox/backend/internal/config"
	"github.com/narendraio/webhookbox/backend/internal/redisx"
	"github.com/narendraio/webhookbox/backend/internal/rules"
	"github.com/narendraio/webhookbox/backend/internal/store"
	"github.com/narendraio/webhookbox/backend/internal/testutil"
)

type fixture struct {
	srv *httptest.Server
	st  *store.Store
	ep  store.Endpoint
}

func setup(t *testing.T) *fixture {
	t.Helper()
	pool := testutil.DB(t)
	st := store.New(pool)
	ctx := context.Background()
	_, project, err := st.CreateUserWithProject(ctx, "ingest@example.com", "", "x", "P", 7)
	if err != nil {
		t.Fatal(err)
	}
	ep, err := st.CreateEndpoint(ctx, project.ID, "Test", "tok_"+strings.Repeat("a", 28))
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{IngestMaxBodyBytes: 64, IngestRateLimitRPS: 1000, IngestRateLimitBurst: 1000, IngestIPRateLimitRPS: 1000}
	rdb, _ := redisx.New("redis://127.0.0.1:6399/0") // unreachable: publishing must not matter
	t.Cleanup(func() { _ = rdb.Close() })

	gin.SetMode(gin.TestMode)
	r := gin.New()
	New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), st, rdb).Register(r)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return &fixture{srv: srv, st: st, ep: ep}
}

func TestCapturePersistsBeforeResponding(t *testing.T) {
	f := setup(t)
	req, _ := http.NewRequest("POST", f.srv.URL+"/h/"+f.ep.Token+"/orders/42?a=1&a=2&b=x", strings.NewReader(`{"ok":true}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Signature", "abc")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if res.Header.Get("X-WebhookBox-Event-Id") == "" {
		t.Error("missing event id header")
	}

	list, total, err := f.st.ListEvents(context.Background(), f.ep.ProjectID, store.EventFilter{Page: 1, PerPage: 10})
	if err != nil || total != 1 {
		t.Fatalf("events: total=%d err=%v", total, err)
	}
	ev, err := f.st.GetEvent(context.Background(), f.ep.ProjectID, list[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Method != "POST" || ev.Path != "/orders/42" || string(ev.Body) != `{"ok":true}` || ev.BodySize != 11 {
		t.Errorf("unexpected event: %+v", ev)
	}
	if got := ev.Query["a"]; len(got) != 2 || got[1] != "2" {
		t.Errorf("query = %v", ev.Query)
	}
	if ev.Headers["X-Signature"][0] != "abc" || ev.ContentType != "application/json" {
		t.Errorf("headers = %v content-type = %q", ev.Headers, ev.ContentType)
	}
}

func TestCaptureConfiguredResponse(t *testing.T) {
	f := setup(t)
	status, body := 418, "teapot"
	if _, err := f.st.UpdateEndpoint(context.Background(), f.ep.ProjectID, f.ep.ID, store.EndpointUpdate{
		ResponseStatus: &status, ResponseBody: &body, ResponseHeaders: map[string]string{"X-Custom": "yes"},
	}); err != nil {
		t.Fatal(err)
	}
	// The endpoint has not been requested yet, so the ingest cache loads the new config.
	res, err := http.Get(f.srv.URL + "/h/" + f.ep.Token)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 418 || string(b) != "teapot" || res.Header.Get("X-Custom") != "yes" {
		t.Fatalf("got %d %q %v", res.StatusCode, b, res.Header)
	}
}

func TestCaptureRejections(t *testing.T) {
	f := setup(t)

	res, _ := http.Post(f.srv.URL+"/h/"+f.ep.Token, "text/plain", strings.NewReader(strings.Repeat("x", 65)))
	res.Body.Close()
	if res.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized body: %d", res.StatusCode)
	}

	res, _ = http.Get(f.srv.URL + "/h/unknown-token")
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("unknown token: %d", res.StatusCode)
	}

	_, total, _ := f.st.ListEvents(context.Background(), f.ep.ProjectID, store.EventFilter{Page: 1, PerPage: 10})
	if total != 0 {
		t.Errorf("rejected requests were stored: %d", total)
	}
}

func TestCaptureDisabledEndpoint(t *testing.T) {
	f := setup(t)
	off := false
	if _, err := f.st.UpdateEndpoint(context.Background(), f.ep.ProjectID, f.ep.ID, store.EndpointUpdate{Enabled: &off}); err != nil {
		t.Fatal(err)
	}
	res, _ := http.Post(f.srv.URL+"/h/"+f.ep.Token, "text/plain", strings.NewReader("hi"))
	res.Body.Close()
	if res.StatusCode != http.StatusGone {
		t.Fatalf("disabled endpoint: %d", res.StatusCode)
	}
}

func TestCaptureRules(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	third := 3
	_, err := f.st.ReplaceRules(ctx, f.ep.ProjectID, f.ep.ID, []rules.Rule{
		{Name: "Failed payments", Enabled: true, MatchMode: "all",
			Conditions:     []rules.Condition{{Field: rules.FieldJSON, Key: "type", Op: rules.OpEquals, Value: "charge.failed"}},
			ResponseStatus: 500, ResponseBody: "boom", ResponseHeaders: map[string]string{"Retry-After": "5"}},
		{Name: "Every third", Enabled: true, MatchMode: "all", EveryNth: &third, ResponseStatus: 503},
	})
	if err != nil {
		t.Fatal(err)
	}
	send := func(body string) (int, string, http.Header) {
		res, err := http.Post(f.srv.URL+"/h/"+f.ep.Token, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return res.StatusCode, string(b), res.Header
	}

	status, body, h := send(`{"type":"charge.failed"}`) // request 1
	if status != 500 || body != "boom" || h.Get("Retry-After") != "5" {
		t.Fatalf("rule response: %d %q %v", status, body, h)
	}
	if status, _, _ := send(`{"type":"ok"}`); status != 200 { // request 2
		t.Errorf("default response: %d", status)
	}
	if status, _, _ := send(`{"type":"ok"}`); status != 503 { // request 3
		t.Errorf("every-third response: %d", status)
	}

	list, _, _ := f.st.ListEvents(ctx, f.ep.ProjectID, store.EventFilter{Page: 1, PerPage: 10})
	if len(list) != 3 || list[2].MatchedRuleName == nil || *list[2].MatchedRuleName != "Failed payments" || list[1].MatchedRuleName != nil {
		t.Errorf("matched rule names not recorded: %+v", list)
	}
}
