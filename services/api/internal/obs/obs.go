package obs

import (
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

type Metrics struct {
	Requests   atomic.Uint64
	Errors     atomic.Uint64
	CacheHits  atomic.Uint64
	ChatCount  atomic.Uint64
	LatencySum atomic.Uint64 // ns
}

func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		cid := r.Header.Get("X-Request-ID")
		next.ServeHTTP(w, r)
		d := time.Since(start)
		m.Requests.Add(1)
		m.LatencySum.Add(uint64(d.Nanoseconds()))
		log.Printf("req method=%s path=%s cid=%s latency_ms=%d", r.Method, r.URL.Path, cid, d.Milliseconds())
	})
}

func (m *Metrics) Snapshot() map[string]any {
	n := m.Requests.Load()
	avg := int64(0)
	if n > 0 {
		avg = int64(m.LatencySum.Load() / n / 1e6)
	}
	return map[string]any{
		"requests": n, "errors": m.Errors.Load(), "cache_hits": m.CacheHits.Load(),
		"chat_completions": m.ChatCount.Load(), "avg_latency_ms": avg,
	}
}
