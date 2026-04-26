// Package ratelimit provides a per-IP token-bucket limiter.
//
// In-memory; for v1 single-instance deploys. Move to Redis if scaled out.
package ratelimit

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type Spec struct {
	// PerMinute = sustained rate; Burst = bucket size.
	PerMinute int
	Burst     int
}

func (s Spec) limit() rate.Limit {
	return rate.Limit(float64(s.PerMinute) / 60.0)
}

type Limiter struct {
	spec    Spec
	mu      sync.Mutex
	buckets map[string]*entry
}

type entry struct {
	lim  *rate.Limiter
	seen time.Time
}

func New(spec Spec) *Limiter {
	l := &Limiter{spec: spec, buckets: make(map[string]*entry)}
	go l.gc()
	return l
}

// Allow consumes one token for the given key (typically an IP).
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	e, ok := l.buckets[key]
	if !ok {
		e = &entry{lim: rate.NewLimiter(l.spec.limit(), l.spec.Burst)}
		l.buckets[key] = e
	}
	e.seen = time.Now()
	l.mu.Unlock()
	return e.lim.Allow()
}

func (l *Limiter) gc() {
	t := time.NewTicker(5 * time.Minute)
	defer t.Stop()
	for range t.C {
		cutoff := time.Now().Add(-15 * time.Minute)
		l.mu.Lock()
		for k, e := range l.buckets {
			if e.seen.Before(cutoff) {
				delete(l.buckets, k)
			}
		}
		l.mu.Unlock()
	}
}
