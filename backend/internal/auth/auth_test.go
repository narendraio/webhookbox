package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPasswordHashing(t *testing.T) {
	h, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "correct horse battery staple") {
		t.Error("expected password to match")
	}
	if CheckPassword(h, "wrong") {
		t.Error("expected wrong password to fail")
	}
}

func TestSignerRoundTrip(t *testing.T) {
	s := NewSigner(strings.Repeat("s", 32))
	id := uuid.New()
	tok, err := s.Issue(id, KindSession, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Verify(tok, KindSession)
	if err != nil || got != id {
		t.Fatalf("Verify = %v, %v; want %v", got, err, id)
	}
}

func TestSignerRejects(t *testing.T) {
	s := NewSigner(strings.Repeat("s", 32))
	other := NewSigner(strings.Repeat("o", 32))
	id := uuid.New()

	expired, _ := s.Issue(id, KindSession, -time.Minute)
	ticket, _ := s.Issue(id, KindTicket, time.Minute)
	foreign, _ := other.Issue(id, KindSession, time.Hour)

	cases := map[string]string{
		"expired":    expired,
		"wrong kind": ticket,
		"wrong key":  foreign,
		"garbage":    "not.a.jwt",
		"alg none":   "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJzdWIiOiIxIn0.",
	}
	for name, tok := range cases {
		if _, err := s.Verify(tok, KindSession); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestRandomString(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		s, err := RandomString(32)
		if err != nil {
			t.Fatal(err)
		}
		if len(s) != 32 {
			t.Fatalf("len = %d", len(s))
		}
		for _, r := range s {
			if !strings.ContainsRune(base62, r) {
				t.Fatalf("unexpected rune %q", r)
			}
		}
		if seen[s] {
			t.Fatal("duplicate random string")
		}
		seen[s] = true
	}
}

func TestAPIKey(t *testing.T) {
	key, prefix, hash, err := NewAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	if !LooksLikeAPIKey(key) {
		t.Errorf("key %q does not look like an api key", key)
	}
	if !strings.HasPrefix(key, prefix) || len(prefix) != len(APIKeyPrefix)+6 {
		t.Errorf("bad prefix %q", prefix)
	}
	if string(HashAPIKey(key)) != string(hash) {
		t.Error("hash mismatch")
	}
	if LooksLikeAPIKey("wbk_short") || LooksLikeAPIKey(strings.Repeat("x", 44)) {
		t.Error("LooksLikeAPIKey accepted invalid input")
	}
}
