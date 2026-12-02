// Package auth implements password hashing, session tokens and API keys.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost = 12
	// APIKeyPrefix marks WebhookBox API keys so they are easy to recognise in leaks.
	APIKeyPrefix = "wbk_"
	issuer       = "webhookbox"
)

// ErrInvalidToken is returned for any session token that fails validation.
var ErrInvalidToken = errors.New("invalid token")

// HashPassword returns a bcrypt hash of password.
func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(h), nil
}

// CheckPassword reports whether password matches hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// dummyHash lets login spend the same time for unknown emails as for wrong passwords.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("webhookbox-timing-equaliser"), bcryptCost)

// BurnPasswordCheck performs a bcrypt comparison whose result is discarded.
func BurnPasswordCheck(password string) {
	_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
}

// TokenKind distinguishes session tokens from short-lived WebSocket tickets.
type TokenKind string

const (
	KindSession TokenKind = "session"
	KindTicket  TokenKind = "ws_ticket"
)

type claims struct {
	Kind TokenKind `json:"knd"`
	jwt.RegisteredClaims
}

// Signer issues and verifies HS256 JWTs.
type Signer struct {
	secret []byte
}

// NewSigner returns a Signer for secret.
func NewSigner(secret string) *Signer { return &Signer{secret: []byte(secret)} }

// Issue returns a signed token for userID valid for ttl.
func (s *Signer) Issue(userID uuid.UUID, kind TokenKind, ttl time.Duration) (string, error) {
	now := time.Now()
	c := claims{
		Kind: kind,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			ID:        uuid.NewString(),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.secret)
}

// Verify validates token and returns the user id it was issued for.
func (s *Signer) Verify(token string, kind TokenKind) (uuid.UUID, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil || c.Kind != kind {
		return uuid.Nil, ErrInvalidToken
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}
	return id, nil
}

const base62 = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// RandomString returns n characters drawn uniformly from the base62 alphabet
// using crypto/rand.
func RandomString(n int) (string, error) {
	var sb strings.Builder
	sb.Grow(n)
	max := big.NewInt(int64(len(base62)))
	for range n {
		i, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		sb.WriteByte(base62[i.Int64()])
	}
	return sb.String(), nil
}

// NewAPIKey generates a new API key. It returns the full key (shown to the
// user once), a display prefix and the SHA-256 hash to store.
func NewAPIKey() (key, prefix string, hash []byte, err error) {
	r, err := RandomString(40)
	if err != nil {
		return "", "", nil, fmt.Errorf("generate api key: %w", err)
	}
	key = APIKeyPrefix + r
	return key, key[:len(APIKeyPrefix)+6], HashAPIKey(key), nil
}

// HashAPIKey returns the stored hash for key. API keys carry ~238 bits of
// entropy, so a fast hash is sufficient (no need for bcrypt).
func HashAPIKey(key string) []byte {
	sum := sha256.Sum256([]byte(key))
	return sum[:]
}

// LooksLikeAPIKey reports whether s has the API key format.
func LooksLikeAPIKey(s string) bool {
	return strings.HasPrefix(s, APIKeyPrefix) && len(s) == len(APIKeyPrefix)+40
}
