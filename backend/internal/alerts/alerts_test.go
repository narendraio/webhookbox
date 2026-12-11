package alerts

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/narendraio/webhookbox/backend/internal/store"
	"github.com/narendraio/webhookbox/backend/internal/testutil"
)

type fakeNotifier struct {
	mu   sync.Mutex
	sent []Notification
}

func (f *fakeNotifier) Send(_ context.Context, n Notification) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, n)
	return nil
}

func (f *fakeNotifier) take() []Notification {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.sent
	f.sent = nil
	return out
}

type env struct {
	t       *testing.T
	st      *store.Store
	project uuid.UUID
	ep      store.Endpoint
	fake    *fakeNotifier
	now     time.Time
	runner  *Runner
}

func newEnv(t *testing.T) *env {
	pool := testutil.DB(t)
	st := store.New(pool)
	ctx := context.Background()
	_, p, err := st.CreateUserWithProject(ctx, "alerts@example.com", "", "x", "Acme", 7)
	if err != nil {
		t.Fatal(err)
	}
	ep, err := st.CreateEndpoint(ctx, p.ID, "Stripe", "tok_alerts_000000000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, st: st, project: p.ID, ep: ep, fake: &fakeNotifier{}, now: time.Now().UTC()}
	e.runner = &Runner{Store: st, Notifier: e.fake, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		DashboardOrigin: "http://dash.test", Interval: time.Second, Now: func() time.Time { return e.now }}
	return e
}

func (e *env) alert(in store.AlertInput) store.AlertRule {
	in.Name, in.Enabled, in.Channel, in.Target = "test", true, "webhook", "https://example.com/hook"
	a, err := e.st.CreateAlert(context.Background(), e.project, in)
	if err != nil {
		e.t.Fatal(err)
	}
	return a
}

func (e *env) event(status int, at time.Time) {
	ev := &store.Event{EndpointID: e.ep.ID, ProjectID: e.project, Method: "POST", Path: "/x",
		Query: map[string][]string{}, Headers: map[string][]string{}, ResponseStatus: status, ReceivedAt: at}
	if err := e.st.InsertEvent(context.Background(), ev); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) tick(advance time.Duration) []Notification {
	e.now = e.now.Add(advance)
	if err := e.runner.Tick(context.Background()); err != nil {
		e.t.Fatal(err)
	}
	return e.fake.take()
}

func TestEventAndStatusClassAlerts(t *testing.T) {
	e := newEnv(t)
	five := 5
	e.alert(store.AlertInput{Trigger: "event", CooldownMinutes: 0})
	e.alert(store.AlertInput{Trigger: "status_class", StatusClass: &five, EndpointID: &e.ep.ID, CooldownMinutes: 0})

	e.event(200, e.now.Add(time.Second))
	e.event(503, e.now.Add(2*time.Second))
	got := e.tick(5 * time.Second)
	if len(got) != 2 {
		t.Fatalf("got %d notifications, want 2: %+v", len(got), got)
	}
	for _, n := range got {
		switch n.Kind {
		case "event":
			if n.Count != 2 || n.Scope != "project Acme" {
				t.Errorf("event alert: count=%d scope=%q", n.Count, n.Scope)
			}
		case "status_class":
			if n.Count != 1 || n.Latest.Status != 503 || n.Scope != "Stripe" {
				t.Errorf("5xx alert: %+v", n)
			}
		}
	}
	if again := e.tick(5 * time.Second); len(again) != 0 {
		t.Errorf("re-notified without new events: %+v", again)
	}
}

func TestCooldownAccumulates(t *testing.T) {
	e := newEnv(t)
	e.alert(store.AlertInput{Trigger: "event", CooldownMinutes: 10})

	e.event(200, e.now.Add(time.Second))
	if got := e.tick(2 * time.Second); len(got) != 1 {
		t.Fatalf("first: %d", len(got))
	}
	e.event(200, e.now.Add(time.Second))
	e.event(200, e.now.Add(2*time.Second))
	if got := e.tick(3 * time.Second); len(got) != 0 {
		t.Fatalf("notified during cooldown: %+v", got)
	}
	got := e.tick(11 * time.Minute)
	if len(got) != 1 || got[0].Count != 2 {
		t.Fatalf("after cooldown: %+v", got)
	}
}

func TestSilenceAndRecovery(t *testing.T) {
	e := newEnv(t)
	five := 5
	e.alert(store.AlertInput{Trigger: "silence", SilenceMinutes: &five, EndpointID: &e.ep.ID})

	if got := e.tick(4 * time.Minute); len(got) != 0 {
		t.Fatalf("fired before the silence window: %+v", got)
	}
	got := e.tick(2 * time.Minute)
	if len(got) != 1 || got[0].Kind != "silence" {
		t.Fatalf("silence: %+v", got)
	}
	if got := e.tick(10 * time.Minute); len(got) != 0 {
		t.Fatalf("silence re-notified: %+v", got)
	}
	e.event(200, e.now.Add(time.Second))
	got = e.tick(time.Minute)
	if len(got) != 1 || got[0].Kind != "recovered" {
		t.Fatalf("recovery: %+v", got)
	}
	deliveries, _ := e.st.ListDeliveries(context.Background(), got[0].Alert.ID)
	if len(deliveries) != 2 || !deliveries[0].Success {
		t.Errorf("deliveries: %+v", deliveries)
	}
}
