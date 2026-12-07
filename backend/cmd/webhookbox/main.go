// Command webhookbox is the WebhookBox CLI. Its main job is `listen`: stream
// webhooks captured by a WebhookBox server and replay each one against a
// local URL, so you can develop webhook handlers without exposing your machine.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

const usage = `WebhookBox CLI

Usage:
  webhookbox listen --forward <url> [--endpoint <name|id>] [--preserve-path]
  webhookbox endpoints

Global flags (or environment variables):
  --api-url  WEBHOOKBOX_API_URL  API base URL (default http://localhost:8080)
  --api-key  WEBHOOKBOX_API_KEY  project API key (Settings → API keys)

Examples:
  webhookbox listen --forward http://localhost:4000/webhooks
  webhookbox listen --endpoint "Stripe payments" --forward http://localhost:4000 --preserve-path
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	switch os.Args[1] {
	case "listen":
		err = runListen(ctx, os.Args[2:])
	case "endpoints":
		err = runEndpoints(ctx, os.Args[2:])
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func globalFlags(fs *flag.FlagSet) (*string, *string) {
	apiURL := fs.String("api-url", envOr("WEBHOOKBOX_API_URL", "http://localhost:8080"), "API base URL")
	apiKey := fs.String("api-key", os.Getenv("WEBHOOKBOX_API_KEY"), "project API key")
	return apiURL, apiKey
}

func newClient(apiURL, apiKey string) (*apiClient, error) {
	if apiKey == "" {
		return nil, errors.New("an API key is required: pass --api-key or set WEBHOOKBOX_API_KEY")
	}
	u, err := url.Parse(apiURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid --api-url %q", apiURL)
	}
	return &apiClient{base: strings.TrimRight(apiURL, "/"), key: apiKey, http: &http.Client{Timeout: 30 * time.Second}}, nil
}

func runEndpoints(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("endpoints", flag.ExitOnError)
	apiURL, apiKey := globalFlags(fs)
	_ = fs.Parse(args)
	c, err := newClient(*apiURL, *apiKey)
	if err != nil {
		return err
	}
	p, err := c.project(ctx)
	if err != nil {
		return err
	}
	eps, err := c.endpoints(ctx, p.ID)
	if err != nil {
		return err
	}
	fmt.Printf("Project: %s\n\n", p.Name)
	for _, e := range eps {
		state := ""
		if !e.Enabled {
			state = " (disabled)"
		}
		fmt.Printf("  %-28s %s%s\n", e.Name, e.URL, state)
	}
	if len(eps) == 0 {
		fmt.Println("  No endpoints yet. Create one in the dashboard.")
	}
	return nil
}

func runListen(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("listen", flag.ExitOnError)
	apiURL, apiKey := globalFlags(fs)
	forwardTo := fs.String("forward", "", "local URL to forward webhooks to (required)")
	endpointSel := fs.String("endpoint", "", "only forward this endpoint (name or id); default: all endpoints")
	preservePath := fs.Bool("preserve-path", false, "append the captured path to the forward URL")
	timeout := fs.Duration("timeout", 30*time.Second, "timeout for each forwarded request")
	_ = fs.Parse(args)

	if *forwardTo == "" {
		return errors.New("--forward is required, e.g. --forward http://localhost:4000/webhooks")
	}
	target, err := url.Parse(*forwardTo)
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" {
		return fmt.Errorf("invalid --forward URL %q", *forwardTo)
	}
	c, err := newClient(*apiURL, *apiKey)
	if err != nil {
		return err
	}
	p, err := c.project(ctx)
	if err != nil {
		return err
	}
	eps, err := c.endpoints(ctx, p.ID)
	if err != nil {
		return err
	}
	var only *endpoint
	if *endpointSel != "" {
		for i, e := range eps {
			if e.ID == *endpointSel || strings.EqualFold(e.Name, *endpointSel) {
				only = &eps[i]
				break
			}
		}
		if only == nil {
			return fmt.Errorf("no endpoint named %q in project %q (run `webhookbox endpoints`)", *endpointSel, p.Name)
		}
	}

	out := newPrinter()
	out.banner(p, only, eps, target.String())

	l := &listener{
		api:     c,
		project: p,
		only:    only,
		fwd:     &forwarder{target: target, preservePath: *preservePath, client: &http.Client{Timeout: *timeout, CheckRedirect: noRedirect}},
		out:     out,
		seen:    newRecentSet(1000),
		last:    time.Now().UTC(),
	}
	return l.run(ctx)
}

func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// listener keeps a WebSocket open, forwards new events and catches up on
// anything received while it was disconnected.
type listener struct {
	api     *apiClient
	project project
	only    *endpoint
	fwd     *forwarder
	out     *printer
	seen    *recentSet
	last    time.Time // received_at of the newest handled event
}

func (l *listener) run(ctx context.Context) error {
	backoff := time.Second
	first := true
	for {
		started := time.Now()
		err := l.session(ctx, !first)
		if time.Since(started) > 30*time.Second {
			backoff = time.Second // the connection was healthy; start over
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var ae *apiError
		if errors.As(err, &ae) && (ae.Status == http.StatusUnauthorized || ae.Status == http.StatusForbidden) {
			return err
		}
		first = false
		l.out.warn(fmt.Sprintf("disconnected (%v); reconnecting in %s", err, backoff))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

func (l *listener) session(ctx context.Context, catchUp bool) error {
	header := http.Header{"Authorization": {"Bearer " + l.api.key}}
	conn, res, err := websocket.DefaultDialer.DialContext(ctx, l.api.wsURL(), header)
	if err != nil {
		if res != nil && (res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden) {
			return &apiError{Status: res.StatusCode, Message: "API key rejected"}
		}
		return err
	}
	defer conn.Close()
	// Close the socket when ctx ends so ReadJSON returns.
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()

	if err := conn.WriteJSON(map[string]string{"type": "subscribe", "project_id": l.project.ID}); err != nil {
		return err
	}
	l.out.info("connected, waiting for webhooks…")

	if catchUp {
		endpointID := ""
		if l.only != nil {
			endpointID = l.only.ID
		}
		missed, err := l.api.eventsSince(ctx, l.project.ID, endpointID, l.last)
		if err != nil {
			return err
		}
		for _, ev := range missed {
			l.handle(ctx, ev.ID, ev.EndpointID)
		}
	}

	for {
		var msg struct {
			Type string          `json:"type"`
			OK   *bool           `json:"ok"`
			Data json.RawMessage `json:"data"`
		}
		if err := conn.ReadJSON(&msg); err != nil {
			return err
		}
		switch msg.Type {
		case "subscribed":
			if msg.OK != nil && !*msg.OK {
				return &apiError{Status: http.StatusForbidden, Message: "not allowed to subscribe to this project"}
			}
		case "event.created":
			var ev eventSummary
			if json.Unmarshal(msg.Data, &ev) == nil {
				l.handle(ctx, ev.ID, ev.EndpointID)
			}
		}
	}
}

func (l *listener) handle(ctx context.Context, eventID, endpointID string) {
	if l.only != nil && endpointID != l.only.ID {
		return
	}
	if !l.seen.add(eventID) {
		return
	}
	ev, err := l.api.event(ctx, l.project.ID, eventID)
	if err != nil {
		l.out.warn(fmt.Sprintf("could not load event %s: %v", eventID, err))
		return
	}
	if ev.ReceivedAt.After(l.last) {
		l.last = ev.ReceivedAt
	}
	res := l.fwd.forward(ctx, ev)
	l.out.result(ev, l.fwd.targetURL(ev), res)
}

// recentSet remembers the last n ids to avoid forwarding an event twice.
type recentSet struct {
	n     int
	order []string
	set   map[string]bool
}

func newRecentSet(n int) *recentSet { return &recentSet{n: n, set: map[string]bool{}} }

func (r *recentSet) add(id string) bool {
	if r.set[id] {
		return false
	}
	r.set[id] = true
	r.order = append(r.order, id)
	if len(r.order) > r.n {
		delete(r.set, r.order[0])
		r.order = r.order[1:]
	}
	return true
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
