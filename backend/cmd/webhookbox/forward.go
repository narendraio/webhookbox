package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// hopHeaders are connection-specific and must not be forwarded (RFC 9110 §7.6.1),
// plus headers Go's client computes itself.
var hopHeaders = map[string]bool{
	"Connection": true, "Keep-Alive": true, "Proxy-Connection": true, "Te": true, "Trailer": true,
	"Transfer-Encoding": true, "Upgrade": true, "Host": true, "Content-Length": true, "Accept-Encoding": true,
}

type forwarder struct {
	target       *url.URL
	preservePath bool
	client       *http.Client
}

type forwardResult struct {
	Status   int
	Duration time.Duration
	Err      error
}

// targetURL builds the destination for an event: the forward URL, optionally
// followed by the captured path, plus the captured query string.
func (f *forwarder) targetURL(ev eventDetail) string {
	u := *f.target
	if f.preservePath && ev.Path != "" && ev.Path != "/" {
		u.Path = strings.TrimRight(u.Path, "/") + ev.Path
	}
	q := u.Query()
	for k, vs := range ev.Query {
		for _, v := range vs {
			q.Add(k, v)
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func (f *forwarder) forward(ctx context.Context, ev eventDetail) forwardResult {
	body, err := ev.body()
	if err != nil {
		return forwardResult{Err: err}
	}
	req, err := http.NewRequestWithContext(ctx, ev.Method, f.targetURL(ev), bytes.NewReader(body))
	if err != nil {
		return forwardResult{Err: err}
	}
	for k, vs := range ev.Headers {
		if hopHeaders[http.CanonicalHeaderKey(k)] {
			continue
		}
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("X-WebhookBox-Event-Id", ev.ID)

	start := time.Now()
	res, err := f.client.Do(req)
	if err != nil {
		return forwardResult{Err: err, Duration: time.Since(start)}
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
	res.Body.Close()
	return forwardResult{Status: res.StatusCode, Duration: time.Since(start)}
}
