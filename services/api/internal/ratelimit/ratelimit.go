package ratelimit

import (
	"sync"
	"time"
)

// Token-bucket per identity (API key prefix or IP). Zero RPM = disabled.
// Thread-safe, in-memory; distributed counting queued (Redis cell) —
// local bucket is the correct scope for single-replica demo.

type Bucket struct {
	tokens float64
	last   time.Time
}

type Limiter struct {
	mu      sync.Mutex
	buckets map[string]*Bucket
	RPM     int
	Burst   int
}

func New(rpm, burst int) *Limiter {
	if burst <= 0 {
		burst = 40
	}
	return &Limiter{buckets: map[string]*Bucket{}, RPM: rpm, Burst: burst}
}

func (l *Limiter) Allow(id string) (bool, int) {
	if l.RPM <= 0 {
		return true, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[id]
	now := time.Now()
	if !ok {
		b = &Bucket{tokens: float64(l.Burst), last: now}
		l.buckets[id] = b
	}
	elapsed := now.Sub(b.last).Minutes()
	b.tokens += elapsed * float64(l.RPM)
	if b.tokens > float64(l.Burst) {
		b.tokens = float64(l.Burst)
	}
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	// retry-after seconds until 1 token
	deficit := 1 - b.tokens
	secs := int(deficit / (float64(l.RPM) / 60.0))
	if secs < 1 {
		secs = 1
	}
	return false, secs
}
