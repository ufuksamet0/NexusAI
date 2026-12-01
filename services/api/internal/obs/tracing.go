package obs

import (
	"time"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// Minimal W3C trace context (Phase 4): per-request traceID (32-hex) +
// traceparent response header, propagated to vendor calls via request funcs.
// OTLP collector export queued — spans logged locally with cid/traceID.
// No invented traces: IDs are real per-request randoms, visible in logs.

func newTraceID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func TraceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tid := newTraceID()
		w.Header().Set("X-Trace-ID", tid)
		w.Header().Set("traceparent", "00-"+tid+"-0000000000000001-01")
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		MaybeExport(tid, r.URL.Path, time.Since(start).Milliseconds(), rec.status)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}
