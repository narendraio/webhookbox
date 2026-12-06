package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// apiClient talks to the WebhookBox REST API with a project API key.
type apiClient struct {
	base string // e.g. http://localhost:8080
	key  string
	http *http.Client
}

type apiError struct {
	Status  int
	Message string
}

func (e *apiError) Error() string { return fmt.Sprintf("api: %d %s", e.Status, e.Message) }

func (c *apiClient) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/api/v1"+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if res.StatusCode >= 300 {
		var e struct {
			Error struct{ Message string } `json:"error"`
		}
		_ = json.Unmarshal(body, &e)
		msg := e.Error.Message
		if msg == "" {
			msg = http.StatusText(res.StatusCode)
		}
		return &apiError{Status: res.StatusCode, Message: msg}
	}
	return json.Unmarshal(body, out)
}

type project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type endpoint struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	URL     string `json:"url"`
	Enabled bool   `json:"enabled"`
}

type eventSummary struct {
	ID         string    `json:"id"`
	EndpointID string    `json:"endpoint_id"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	ReceivedAt time.Time `json:"received_at"`
}

type eventDetail struct {
	eventSummary
	Query      map[string][]string `json:"query"`
	Headers    map[string][]string `json:"headers"`
	BodyBase64 string              `json:"body_base64"`
}

func (e eventDetail) body() ([]byte, error) { return base64.StdEncoding.DecodeString(e.BodyBase64) }

// project returns the project the API key belongs to.
func (c *apiClient) project(ctx context.Context) (project, error) {
	var r struct{ Data []project }
	if err := c.get(ctx, "/projects", &r); err != nil {
		return project{}, err
	}
	if len(r.Data) == 0 {
		return project{}, fmt.Errorf("the API key has no project")
	}
	return r.Data[0], nil
}

func (c *apiClient) endpoints(ctx context.Context, projectID string) ([]endpoint, error) {
	var r struct{ Data []endpoint }
	err := c.get(ctx, "/projects/"+projectID+"/endpoints", &r)
	return r.Data, err
}

func (c *apiClient) event(ctx context.Context, projectID, id string) (eventDetail, error) {
	var e eventDetail
	err := c.get(ctx, "/projects/"+projectID+"/events/"+url.PathEscape(id), &e)
	return e, err
}

// eventsSince lists events received after t (oldest first), for catching up after a reconnect.
func (c *apiClient) eventsSince(ctx context.Context, projectID, endpointID string, t time.Time) ([]eventSummary, error) {
	q := url.Values{"from": {t.UTC().Format(time.RFC3339Nano)}, "per_page": {"100"}}
	if endpointID != "" {
		q.Set("endpoint_id", endpointID)
	}
	var r struct{ Data []eventSummary }
	if err := c.get(ctx, "/projects/"+projectID+"/events?"+q.Encode(), &r); err != nil {
		return nil, err
	}
	out := make([]eventSummary, 0, len(r.Data))
	for i := len(r.Data) - 1; i >= 0; i-- {
		if r.Data[i].ReceivedAt.After(t) {
			out = append(out, r.Data[i])
		}
	}
	return out, nil
}

// wsURL converts the API base URL into the WebSocket URL.
func (c *apiClient) wsURL() string {
	u := c.base
	switch {
	case strings.HasPrefix(u, "https://"):
		u = "wss://" + strings.TrimPrefix(u, "https://")
	case strings.HasPrefix(u, "http://"):
		u = "ws://" + strings.TrimPrefix(u, "http://")
	}
	return u + "/api/v1/ws"
}
