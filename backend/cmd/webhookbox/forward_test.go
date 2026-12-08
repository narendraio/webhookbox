package main

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestForwardReplaysRequest(t *testing.T) {
	var got *http.Request
	var gotBody string
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got, gotBody = r, string(b)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer local.Close()

	target, _ := url.Parse(local.URL + "/hooks")
	f := &forwarder{target: target, preservePath: true, client: local.Client()}
	ev := eventDetail{
		eventSummary: eventSummary{ID: "ev_1", Method: "PATCH", Path: "/stripe/events", ReceivedAt: time.Now()},
		Query:        map[string][]string{"attempt": {"2"}},
		Headers: map[string][]string{
			"Content-Type": {"application/json"}, "Stripe-Signature": {"t=1,v1=x"},
			"Host": {"ingest.example"}, "Connection": {"keep-alive"}, "Content-Length": {"99"},
		},
		BodyBase64: base64.StdEncoding.EncodeToString([]byte(`{"a":1}`)),
	}

	res := f.forward(context.Background(), ev)
	if res.Err != nil || res.Status != http.StatusAccepted {
		t.Fatalf("forward = %+v", res)
	}
	if got.Method != "PATCH" || got.URL.Path != "/hooks/stripe/events" || got.URL.Query().Get("attempt") != "2" {
		t.Errorf("request line: %s %s", got.Method, got.URL)
	}
	if gotBody != `{"a":1}` {
		t.Errorf("body = %q", gotBody)
	}
	if got.Header.Get("Stripe-Signature") != "t=1,v1=x" || got.Header.Get("X-WebhookBox-Event-Id") != "ev_1" {
		t.Errorf("headers = %v", got.Header)
	}
	if got.Host == "ingest.example" || got.Header.Get("Connection") == "keep-alive" {
		t.Errorf("hop-by-hop headers were forwarded: host=%q %v", got.Host, got.Header)
	}
}

func TestTargetURLWithoutPreservePath(t *testing.T) {
	target, _ := url.Parse("http://localhost:4000/webhooks?source=wb")
	f := &forwarder{target: target}
	got := f.targetURL(eventDetail{eventSummary: eventSummary{Path: "/ignored"}, Query: map[string][]string{"x": {"1"}}})
	if got != "http://localhost:4000/webhooks?source=wb&x=1" {
		t.Errorf("targetURL = %s", got)
	}
}

func TestRecentSet(t *testing.T) {
	r := newRecentSet(2)
	if !r.add("a") || r.add("a") {
		t.Fatal("duplicate accepted")
	}
	r.add("b")
	r.add("c") // evicts a
	if !r.add("a") {
		t.Error("evicted id should be accepted again")
	}
}
