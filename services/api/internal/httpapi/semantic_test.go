package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"nexusai/api/internal/cache"
	"nexusai/api/internal/config"
	"nexusai/api/internal/demo"
	"nexusai/api/internal/store"
)

func TestSemanticCacheHit(t *testing.T) {
	s := &Server{Cfg: config.Config{AllowAnon: true, DemoLatencyMs: 1}, Store: store.NewMemory(), Demo: demo.Adapter{LatencyMs: 1}, Sem: cache.NewSemantic()}
	post := func(prompt string) (int, map[string]any) {
		body, _ := json.Marshal(map[string]any{"messages": []any{map[string]string{"role": "user", "content": prompt}}})
		req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	if code, _ := post("semantic ping"); code != 200 {
		t.Fatalf("first chat %d", code)
	}
	code, out := post("semantic ping")
	if code != 200 {
		t.Fatalf("second chat %d", code)
	}
	if out["cached"] != true {
		t.Fatalf("expected cached=true, got %v", out)
	}
	if via, _ := out["via"].(string); via == "redis" {
		t.Fatalf("test env has no redis; via must be unset(exact) or semantic, got %q", via)
	}
}
