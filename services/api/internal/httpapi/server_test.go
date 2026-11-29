package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"nexusai/api/internal/config"
	"nexusai/api/internal/demo"
	"nexusai/api/internal/store"
)

func newTestServer() *Server {
	return &Server{Cfg: config.Config{AllowAnon: true, DemoLatencyMs: 1}, Store: store.NewMemory(), Demo: demo.Adapter{LatencyMs: 1}}
}

func TestChatEndToEnd(t *testing.T) {
	s := newTestServer()
	body, _ := json.Marshal(map[string]any{"messages": []any{map[string]string{"role": "user", "content": "hello world"}}})
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("chat status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(s.Store.Usage) != 1 {
		t.Fatalf("usage not recorded")
	}
}

func TestChatEmptyMessages422(t *testing.T) {
	s := newTestServer()
	body, _ := json.Marshal(map[string]any{"messages": []any{}})
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != 422 {
		t.Fatalf("expected 422 got %d", rec.Code)
	}
}

func TestChatStreamSSE(t *testing.T) {
	s := newTestServer()
	body, _ := json.Marshal(map[string]any{"messages": []any{map[string]string{"role": "user", "content": "hi"}}, "stream": true})
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("stream status=%d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("bad content type %s", ct)
	}
}

func TestConcurrentBudgetNoOverspend(t *testing.T) {
	s := newTestServer()
	// Tiny budget to force contention. local-demo is free (price 0) so use priced model.
	s.Store.Models["priced-1"] = store.Model{ID: "priced-1", ProviderID: "prov-demo", Name: "priced-1", Capabilities: []string{"chat"}, PriceOut: 1000000, LatencyP50Ms: 5, Quality: 0.5}
	s.Store.Budgets["bud-default"] = store.Budget{ID: "bud-default", Name: "default", LimitMicros: 1000}
	var wg sync.WaitGroup
	ok := 0
	var mu sync.Mutex
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if s.Store.TryReserve("bud-default", 500) {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok > 2 {
		t.Fatalf("overspend: %d reservations on 1000 limit with 500 each", ok)
	}
}

func TestRevokedKeyRejected(t *testing.T) {
	s := newTestServer()
	s.Cfg.AllowAnon = false
	// create key via bootstrap
	req := httptest.NewRequest("POST", "/keys", bytes.NewReader([]byte(`{"name":"t"}`)))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != 201 {
		t.Fatalf("key create %d %s", rec.Code, rec.Body.String())
	}
	var kr struct {
		ID     string `json:"id"`
		APIKey string `json:"api_key"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&kr)
	// revoke
	req2 := httptest.NewRequest("DELETE", "/keys/"+kr.ID, nil)
	req2.Header.Set("X-API-Key", kr.APIKey)
	rec2 := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec2, req2)
	if rec2.Code != 204 {
		t.Fatalf("revoke %d", rec2.Code)
	}
	// reuse revoked
	req3 := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader([]byte(`{"messages":[{"role":"user","content":"hi"}]}`)))
	req3.Header.Set("X-API-Key", kr.APIKey)
	rec3 := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec3, req3)
	if rec3.Code != 401 && rec3.Code != 403 {
		t.Fatalf("expected 401/403 for revoked, got %d", rec3.Code)
	}
}

func TestMCPMalformedRejected(t *testing.T) {
	s := newTestServer()
	// Unknown tool must be rejected (allowlist), not executed.
	req := httptest.NewRequest("POST", "/mcp/tools/local-demo/invoke", bytes.NewReader([]byte(`{"tool":"exec","args":{}}`)))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != 422 {
		t.Fatalf("expected 422 allowlist, got %d", rec.Code)
	}
	// Unknown server → 404.
	req2 := httptest.NewRequest("POST", "/mcp/tools/nope/invoke", bytes.NewReader([]byte(`{"tool":"echo","args":{"text":"hi"}}`)))
	rec2 := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec2, req2)
	if rec2.Code != 404 {
		t.Fatalf("expected 404 server, got %d", rec2.Code)
	}
}

func TestEmbeddingsDeterministic(t *testing.T) {
	s := newTestServer()
	payload := `{"model":"demo-embed-1","input":"hello"}`
	req := httptest.NewRequest("POST", "/v1/embeddings", bytes.NewReader([]byte(payload)))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("embed %d %s", rec.Code, rec.Body.String())
	}
	req2 := httptest.NewRequest("POST", "/v1/embeddings", bytes.NewReader([]byte(payload)))
	rec2 := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec2, req2)
	if rec2.Body.String() != rec.Body.String() {
		t.Fatal("embeddings not deterministic")
	}
}

func TestRolesScopes(t *testing.T) {
	s := newTestServer()
	s.Cfg.AllowAnon = false
	// Bootstrap owner.
	req := httptest.NewRequest("POST", "/keys", bytes.NewReader([]byte(`{"name":"o"}`)))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	var kr struct {
		APIKey string `json:"api_key"`
		Role   string `json:"role"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&kr)
	if kr.Role != "owner" {
		t.Fatalf("bootstrap role=%s", kr.Role)
	}
	// Owner creates member.
	req2 := httptest.NewRequest("POST", "/keys", bytes.NewReader([]byte(`{"name":"m","role":"member"}`)))
	req2.Header.Set("X-API-Key", kr.APIKey)
	rec2 := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec2, req2)
	if rec2.Code != 201 {
		t.Fatalf("member create %d %s", rec2.Code, rec2.Body.String())
	}
	var mr struct {
		APIKey string `json:"api_key"`
	}
	_ = json.NewDecoder(rec2.Body).Decode(&mr)
	// Member cannot create keys (needs manage).
	req3 := httptest.NewRequest("POST", "/keys", bytes.NewReader([]byte(`{"name":"x"}`)))
	req3.Header.Set("X-API-Key", mr.APIKey)
	rec3 := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec3, req3)
	if rec3.Code != 403 {
		t.Fatalf("expected 403 member key-create, got %d", rec3.Code)
	}
}

func TestCacheHit(t *testing.T) {
	s := newTestServer()
	payload := `{"messages":[{"role":"user","content":"cache me"}]}`
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader([]byte(payload)))
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatal(rec.Body.String())
		}
		if i == 1 && !bytes.Contains(rec.Body.Bytes(), []byte(`"cached":true`)) {
			t.Fatalf("second call should be cached: %s", rec.Body.String())
		}
	}
}

func TestProblemEnvelope(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader([]byte(`{bad`)))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("expected 400 got %d", rec.Code)
	}
	var p map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&p)
	for _, k := range []string{"type", "title", "status", "instance"} {
		if _, ok := p[k]; !ok {
			t.Fatalf("missing problem field %s", k)
		}
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Fatal("missing correlation id")
	}
}

func TestHealth(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatal("health failed")
	}
}

func TestVendorTimeoutFallback(t *testing.T) {
	s := newTestServer()
	// Unreachable vendor (port 9 = discard, will refuse/timeout fast on localhost).
	s.Store.Providers["prov-bad"] = store.Provider{ID: "prov-bad", Name: "bad", Type: "openai-compatible", Enabled: true, BaseURL: "http://127.0.0.1:9"}
	s.Store.Models["bad-model"] = store.Model{ID: "bad-model", ProviderID: "prov-bad", Name: "bad-model", Capabilities: []string{"chat"}}
	body, _ := json.Marshal(map[string]any{"model": "bad-model", "messages": []any{map[string]string{"role": "user", "content": "hello"}}})
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("expected fallback 200 got %d %s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("demo-")) {
		t.Fatalf("expected demo fallback model, got %s", rec.Body.String())
	}
}
