package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"nexusai/api/internal/ratelimit"
)

func TestSecurityHeaders(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	for _, h := range []string{"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Content-Security-Policy", "X-Trace-Id", "traceparent"} {
		if rec.Header().Get(h) == "" {
			t.Fatalf("missing header %s", h)
		}
	}
}

func TestRateLimit429(t *testing.T) {
	s := newTestServer()
	s.Limiter = ratelimit.New(2, 2) // 2/min, burst 2
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/healthz", nil)
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("warmup %d", rec.Code)
		}
	}
	req := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != 429 {
		t.Fatalf("expected 429 got %d", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("missing Retry-After")
	}
}

func TestExportImportRoundtrip(t *testing.T) {
	s := newTestServer()
	s.Cfg.AllowAnon = false
	// bootstrap owner
	req := httptest.NewRequest("POST", "/keys", bytes.NewReader([]byte(`{"name":"o"}`)))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	var kr struct {
		APIKey string `json:"api_key"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&kr)
	// export
	req2 := httptest.NewRequest("GET", "/admin/export", nil)
	req2.Header.Set("X-API-Key", kr.APIKey)
	rec2 := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec2, req2)
	if rec2.Code != 200 {
		t.Fatalf("export %d", rec2.Code)
	}
	// member cannot export
	req3 := httptest.NewRequest("POST", "/keys", bytes.NewReader([]byte(`{"name":"m","role":"member"}`)))
	req3.Header.Set("X-API-Key", kr.APIKey)
	rec3 := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec3, req3)
	var mr struct {
		APIKey string `json:"api_key"`
	}
	_ = json.NewDecoder(rec3.Body).Decode(&mr)
	req4 := httptest.NewRequest("GET", "/admin/export", nil)
	req4.Header.Set("X-API-Key", mr.APIKey)
	rec4 := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec4, req4)
	if rec4.Code != 403 {
		t.Fatalf("member export should be 403, got %d", rec4.Code)
	}
	// import validation: unknown provider
	req5 := httptest.NewRequest("POST", "/admin/import", bytes.NewReader([]byte(`{"models":[{"id":"x","provider_id":"nope","name":"x"}]}`)))
	req5.Header.Set("X-API-Key", kr.APIKey)
	rec5 := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec5, req5)
	if rec5.Code != 422 {
		t.Fatalf("expected 422 got %d", rec5.Code)
	}
}
