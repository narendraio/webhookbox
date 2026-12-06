package netguard

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"testing"
	"time"
)

func TestIsBlocked(t *testing.T) {
	blocked := []string{"127.0.0.1", "10.1.2.3", "172.20.0.1", "192.168.1.1", "169.254.169.254", "100.64.0.1",
		"0.0.0.0", "::1", "fe80::1", "fd00::1", "::ffff:127.0.0.1", "224.0.0.1"}
	for _, s := range blocked {
		if !IsBlocked(netip.MustParseAddr(s)) {
			t.Errorf("%s should be blocked", s)
		}
	}
	for _, s := range []string{"1.1.1.1", "93.184.216.34", "2606:4700:4700::1111"} {
		if IsBlocked(netip.MustParseAddr(s)) {
			t.Errorf("%s should be allowed", s)
		}
	}
}

func TestClientRefusesLoopback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer srv.Close()

	req, _ := http.NewRequestWithContext(context.Background(), "GET", srv.URL, nil)
	if _, err := NewClient(2*time.Second, false).Do(req); err == nil || !Check(err) {
		t.Fatalf("expected blocked error, got %v", err)
	}
	// localhost by name resolves to loopback and must be refused too.
	req, _ = http.NewRequest("GET", "http://localhost:"+strconv.Itoa(srv.Listener.Addr().(*net.TCPAddr).Port), nil)
	if _, err := NewClient(2*time.Second, false).Do(req); err == nil {
		t.Fatal("localhost was not blocked")
	}
	res, err := NewClient(2*time.Second, true).Get(srv.URL)
	if err != nil {
		t.Fatalf("allowPrivate client: %v", err)
	}
	res.Body.Close()
}

func TestNoRedirects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data", http.StatusFound)
	}))
	defer srv.Close()
	res, err := NewClient(2*time.Second, true).Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusFound {
		t.Fatalf("redirect was followed: %d", res.StatusCode)
	}
}

func TestValidateURL(t *testing.T) {
	for _, ok := range []string{"https://hooks.slack.com/services/x", "http://example.com:8080/a?b=c"} {
		if err := ValidateURL(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"ftp://x", "/relative", "https://user:pass@example.com", "javascript:alert(1)", ""} {
		if ValidateURL(bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
