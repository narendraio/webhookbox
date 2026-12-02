// Package ratelimit provides an in-memory keyed token-bucket limiter.
//
// Limits are per process. With N replicas the effective limit is N times the
// configured one, which is acceptable for abuse protection on a dev tool.
package ratelimit

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type entry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// Keyed holds one token bucket per key and forgets idle keys.
type Keyed struct {
	mu      sync.Mutex
	rps     rate.Limit
	burst   int
	entries map[string]*entry
	idleTTL time.Duration
	lastGC  time.Time
}

// New returns a limiter allowing rps events per second with the given burst per key.
func New(rps float64, burst int) *Keyed {
	if burst < 1 {
		burst = 1
	}
	return &Keyed{
		rps:     rate.Limit(rps),
		burst:   burst,
		entries: make(map[string]*entry),
		idleTTL: 10 * time.Minute,
		lastGC:  time.Now(),
	}
}

// Allow reports whether an event for key may happen now.
func (k *Keyed) Allow(key string) bool {
	now := time.Now()
	k.mu.Lock()
	defer k.mu.Unlock()

	if now.Sub(k.lastGC) > time.Minute {
		for key, e := range k.entries {
			if now.Sub(e.lastSeen) > k.idleTTL {
				delete(k.entries, key)
			}
		}
		k.lastGC = now
	}

	e, ok := k.entries[key]
	if !ok {
		e = &entry{limiter: rate.NewLimiter(k.rps, k.burst)}
		k.entries[key] = e
	}
	e.lastSeen = now
	return e.limiter.AllowN(now, 1)
}
