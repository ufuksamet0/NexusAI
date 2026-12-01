package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"nexusai/api/internal/auth"
	"nexusai/api/internal/cache"
	"nexusai/api/internal/config"
	"nexusai/api/internal/demo"
	"nexusai/api/internal/engine"
	"nexusai/api/internal/events"
	"nexusai/api/internal/obs"
	"nexusai/api/internal/ratelimit"
	"nexusai/api/internal/store"
	"nexusai/api/internal/vendors"
)

type Server struct {
	Cfg     config.Config
	Store   *store.Memory
	Demo    demo.Adapter
	Cache   *cache.Layer
	Sem     *cache.Semantic
	Metrics *obs.Metrics
	Events  *events.Bus
	Limiter *ratelimit.Limiter
}

type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

func corrID(r *http.Request) string {
	if v := r.Header.Get("X-Request-ID"); v != "" {
		return v
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func writeJSON(w http.ResponseWriter, code int, v any, cid string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", cid)
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeProblem(w http.ResponseWriter, cid string, code int, title, detail string) {
	writeJSON(w, code, Problem{
		Type:     "https://nexusai.local/problems/" + strings.ReplaceAll(strings.ToLower(title), " ", "-"),
		Title:    title,
		Status:   code,
		Detail:   detail,
		Instance: cid,
	}, cid)
}

func (s *Server) requireKey(next http.HandlerFunc, scopes ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cid := corrID(r)
		raw := r.Header.Get("X-API-Key")
		if raw == "" {
			if ah := r.Header.Get("Authorization"); strings.HasPrefix(ah, "Bearer ") {
				raw = strings.TrimPrefix(ah, "Bearer ")
			}
		}
		// Bootstrap: no keys yet → allow POST /keys once.
		if len(s.Store.Keys) == 0 && r.URL.Path == "/keys" && r.Method == "POST" {
			next(w, r)
			return
		}
		// Admin token bypass (local ops).
		if s.Cfg.AdminToken != "" && raw == s.Cfg.AdminToken {
			next(w, r)
			return
		}
		k, err := auth.Validate(s.Store, raw)
		if err != nil {
			if secret := jwtSecret(); secret != "" {
				if claims, jerr := auth.ValidateJWT(secret, raw); jerr == nil {
					k = store.APIKey{ID: "jwt:" + claims.Sub, Name: claims.Sub, Role: claims.Role, Scopes: auth.RoleScopes(claims.Role)}
					if len(scopes) > 0 && !hasScope(k.Scopes, scopes) {
						writeProblem(w, cid, 403, "Forbidden", "insufficient scope")
						return
					}
					next(w, r)
					return
				}
			}
			if s.Cfg.AllowAnon && isPublic(r) {
				next(w, r)
				return
			}
			if err.Error() == "revoked key" {
				writeProblem(w, cid, 403, "Forbidden", "revoked key")
				return
			}
			writeProblem(w, cid, 401, "Unauthorized", "valid X-API-Key required")
			return
		}
		// Scope enforcement: mutating endpoints require "manage".
		if len(scopes) > 0 && !hasScope(k.Scopes, scopes) {
			writeProblem(w, cid, 403, "Forbidden", "insufficient scope: need "+strings.Join(scopes, ","))
			return
		}
		next(w, r)
	}
}

func hasScope(have []string, need []string) bool {
	set := map[string]bool{}
	for _, s := range have {
		set[s] = true
	}
	for _, n := range need {
		if set[n] {
			return true
		}
	}
	return false
}

func isPublic(r *http.Request) bool {
	// Demo without key: health, models list, chat via local-demo, routing preview.
	if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" || r.URL.Path == "/models" {
		return true
	}
	if r.URL.Path == "/v1/chat/completions" || r.URL.Path == "/routing/preview" || r.URL.Path == "/v1/embeddings" {
		return true
	}
	if r.URL.Path == "/mcp/servers" && r.Method == "GET" {
		return true
	}
	if r.Method == "GET" && (r.URL.Path == "/providers" || r.URL.Path == "/usage" || r.URL.Path == "/costs" || r.URL.Path == "/cache/stats") {
		return true
	}
	return false
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	if s.Metrics != nil {
		r.Use(s.Metrics.Middleware)
	}
	r.Use(obs.TraceMiddleware)
	r.Use(SecurityHeaders)
	r.Use(s.rateLimitMW)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if s.Cfg.AllowAnon || r.Method == "OPTIONS" || r.URL.Path == "/healthz" || r.URL.Path == "/readyz" || (r.URL.Path == "/keys" && r.Method == "POST") {
				next.ServeHTTP(w, r)
				return
			}
			s.requireKey(next.ServeHTTP)(w, r)
		})
	})
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok"}, corrID(r))
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ready": true, "postgres": s.Cfg.DatabaseURL != "", "redis": s.Cfg.RedisURL != "", "nats": s.Cfg.NATSURL != "", "router": s.Cfg.RouterURL != ""}, corrID(r))
	})
	r.Get("/metrics", func(w http.ResponseWriter, r *http.Request) {
		if s.Metrics == nil {
			writeJSON(w, 200, map[string]any{}, corrID(r))
			return
		}
		writeJSON(w, 200, s.Metrics.Snapshot(), corrID(r))
	})

	r.Get("/providers", s.handleListProviders)
	r.With(func(h http.Handler) http.Handler {
		return http.HandlerFunc(s.requireKey(h.ServeHTTP, "manage"))
	}).Post("/providers", s.handleCreateProvider)

	r.Get("/models", s.handleListModels)
	r.Post("/models", s.requireKey(s.handleCreateModel, "manage"))

	r.Post("/v1/chat/completions", s.requireKey(s.handleChat, "gateway"))
	r.Post("/v1/embeddings", s.requireKey(s.handleEmbeddings, "gateway"))
	r.Post("/v1/images/generations", func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, corrID(r), 501, "Not Implemented", "images vendor unverified in Phase 3.")
	})

	r.Post("/routing/preview", s.handleRoutingPreview)
	r.Get("/routing/policies", s.handleListPolicies)
	r.Post("/routing/policies", s.requireKey(s.handleCreatePolicy, "manage"))
	r.Delete("/routing/policies/{id}", s.requireKey(s.handleDeletePolicy, "manage"))

	r.Get("/usage", s.handleUsage)
	r.Get("/costs", s.handleCosts)
	r.Get("/budgets", s.handleListBudgets)
	r.Post("/budgets", s.requireKey(s.handleCreateBudget, "manage"))

	r.Post("/keys", s.requireKey(s.handleCreateKey, "manage"))
	r.Get("/keys", s.requireKey(s.handleListKeys, "manage"))
	r.Delete("/keys/{id}", s.requireKey(s.handleRevokeKey, "manage"))

	r.Get("/cache/stats", s.handleCacheStats)
	r.Delete("/cache/entries", s.requireKey(s.handleCacheClear, "manage"))

	r.Post("/playground/runs", s.requireKey(s.handlePlaygroundRun, "gateway"))
	r.Get("/playground/runs", s.handleListRuns)

	r.Get("/billing/statements", s.handleStatements)
	r.Post("/auth/token", s.requireKey(s.handleIssueToken, "manage"))
	r.Get("/admin/export", s.requireKey(s.handleExport, "manage"))
	r.Post("/admin/import", s.requireKey(s.handleImport, "manage"))

	r.Get("/mcp/servers", s.handleListMCPServers)
	r.Post("/mcp/servers", s.requireKey(s.handleCreateMCPServer, "manage"))
	r.Post("/mcp/tools/{id}/invoke", s.handleInvokeTool)
	return r
}

// --- handlers ---

func (s *Server) handleListProviders(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	out := []store.Provider{}
	for _, p := range s.Store.Providers {
		out = append(out, p)
	}
	writeJSON(w, 200, map[string]any{"data": out}, cid)
}

func (s *Server) handleCreateProvider(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var in struct {
		Name    string `json:"name"`
		Type    string `json:"type"`
		BaseURL string `json:"base_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Name == "" {
		writeProblem(w, cid, 400, "Bad Request", "name is required")
		return
	}
	if in.Type == "" {
		in.Type = "openai-compatible"
	}
	if in.Type != "openai-compatible" && in.Type != "ollama" && in.Type != "vllm" && in.Type != "local-demo" && in.Type != "muse-spark" && in.Type != "musespark" {
		writeProblem(w, cid, 422, "Unsupported Provider", "Use an implemented compatible API or Ollama adapter")
		return
	}
	p := store.Provider{ID: store.NewID("prov"), Name: in.Name, Type: in.Type, Enabled: true, BaseURL: in.BaseURL, CreatedAt: time.Now().UTC()}
	s.Store.Providers[p.ID] = p
	s.Store.Health[p.ID] = true
	s.Store.AuditAppend("provider.create " + p.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, p, cid)
}

func (s *Server) handleListModels(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	out := []store.Model{}
	for _, m := range s.Store.Models {
		out = append(out, m)
	}
	writeJSON(w, 200, map[string]any{"data": out}, cid)
}

type chatMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var in struct {
		Model    string    `json:"model"`
		Messages []chatMsg `json:"messages"`
		Stream   bool      `json:"stream"`
		PolicyID string    `json:"policy_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		writeProblem(w, cid, 400, "Bad Request", "invalid JSON body")
		return
	}
	if len(in.Messages) == 0 {
		writeProblem(w, cid, 422, "Unprocessable", "messages must not be empty")
		return
	}
	policyID := in.PolicyID
	if policyID == "" {
		policyID = "pol-default"
	}
	pol, ok := s.Store.Policies[policyID]
	if !ok {
		writeProblem(w, cid, 404, "Not Found", "routing policy not found")
		return
	}
	modelID := in.Model
	if modelID == "" {
		_, winner, err := engine.Preview(s.Store, pol)
		if err != nil {
			writeProblem(w, cid, 503, "Unavailable", "no eligible models")
			return
		}
		modelID = winner
	}
	m, ok := s.Store.Models[modelID]
	if !ok {
		writeProblem(w, cid, 404, "Not Found", "model not found")
		return
	}
	prov, ok := s.Store.Providers[m.ProviderID]
	if !ok || !prov.Enabled {
		writeProblem(w, cid, 503, "Unavailable", "provider disabled")
		return
	}
	if healthy, ok := s.Store.Health[m.ProviderID]; ok && !healthy {
		// Circuit open → eligible fallback (mandatory scenario: timeout before first token).
		_, winner, err := engine.Preview(s.Store, pol)
		if err != nil || winner == modelID {
			writeProblem(w, cid, 503, "Unavailable", "provider unhealthy, no fallback")
			return
		}
		modelID = winner
		m = s.Store.Models[modelID]
		prov = s.Store.Providers[m.ProviderID]
	}
	// Tenant-scoped exact cache.
	var prompt strings.Builder
	for _, mm := range in.Messages {
		prompt.WriteString(mm.Content + "\n")
	}
	cacheIdentity := r.Header.Get("X-API-Key") + r.Header.Get("Authorization")
	encodedMessages, _ := json.Marshal(in.Messages)
	cacheKey := fmt.Sprintf("%x", sha256.Sum256([]byte(cacheIdentity+"\x00"+modelID+"\x00"+prov.BaseURL+"\x00"+string(encodedMessages))))
	if e, ok := s.Store.Cache[cacheKey]; ok && !in.Stream {
		if s.Metrics != nil {
			s.Metrics.CacheHits.Add(1)
		}
		writeJSON(w, 200, map[string]any{
			"id": "chatcmpl-" + cid, "object": "chat.completion",
			"model": modelID, "cached": true,
			"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": e.Response}}},
		}, cid)
		return
	}
	if s.Cache != nil && !in.Stream {
		if v, ok := s.Cache.Get(r.Context(), cacheKey); ok {
			if s.Metrics != nil {
				s.Metrics.CacheHits.Add(1)
			}
			s.Store.Cache[cacheKey] = store.CacheEntry{Key: cacheKey, ModelID: modelID, Response: v, CreatedAt: time.Now().UTC()}
			writeJSON(w, 200, map[string]any{
				"id": "chatcmpl-" + cid, "object": "chat.completion",
				"model": modelID, "cached": true, "via": "redis",
				"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": v}}},
			}, cid)
			return
		}
	}
	// Semantic near-dup cache (labeled): cosine over demo vectors (or vendor
	// vectors when configured). Threshold 0.99 — near-duplicates only.
	if s.Sem != nil && !in.Stream {
		if sk, sm, sv, ok := s.Sem.Lookup(demo.Embed(strings.TrimSpace(prompt.String()))); ok && sm == modelID {
			if s.Metrics != nil {
				s.Metrics.CacheHits.Add(1)
			}
			s.Store.Cache[cacheKey] = store.CacheEntry{Key: cacheKey, ModelID: modelID, Response: sv, CreatedAt: time.Now().UTC()}
			writeJSON(w, 200, map[string]any{
				"id": "chatcmpl-" + cid, "object": "chat.completion",
				"model": modelID, "cached": true, "via": "semantic",
				"semantic_key": sk,
				"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": sv}}},
			}, cid)
			return
		}
	}
	// Budget reservation (atomic). Estimate: prompt tokens + 50 completion.
	estTokens := len(strings.Fields(prompt.String())) + 50
	estMicros := int64(estTokens) * m.PriceOut / 1000
	if estMicros < 0 {
		estMicros = 0
	}
	if !s.Store.TryReserve("bud-default", estMicros) {
		writeProblem(w, cid, 429, "Rate Limited", "budget exceeded")
		return
	}
	reconciled := false
	defer func() {
		if !reconciled {
			s.Store.Reconcile("bud-default", estMicros, 0)
		}
	}()
	if in.Stream && (prov.Type == "openai-compatible" || prov.Type == "vllm" || prov.Type == "muse-spark" || prov.Type == "musespark") {
		reconciled = true
		s.streamVendor(w, r, cid, prov, m, in.Messages, estMicros, policyID)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	var res demo.Result
	if prov.Type == "local-demo" || prov.Type == "" {
		var err error
		res, err = s.Demo.Generate(ctx, modelID, strings.TrimSpace(prompt.String()))
		if err != nil {
			if ctx.Err() != nil {
				writeProblem(w, cid, 503, "Unavailable", "upstream timeout, eligible fallback advised")
				return
			}
			writeProblem(w, cid, 502, "Bad Gateway", "adapter error")
			return
		}
	} else {
		// Real vendor path (Phase 4). Credentials from env only, never logged.
		out, verr := s.callVendor(ctx, prov, m, in.Messages)
		if verr != nil {
			code, msg := vendorErrorMap(verr)
			// Timeout before first token → eligible fallback (mandatory).
			if code == 503 {
				if _, winner, perr := engine.Preview(s.Store, pol); perr == nil && winner != modelID {
					fallbackModel := s.Store.Models[winner]
					fallbackProvider := s.Store.Providers[fallbackModel.ProviderID]
					fallbackContext, fallbackCancel := context.WithTimeout(r.Context(), 30*time.Second)
					defer fallbackCancel()
					var fb demo.Result
					var ferr error
					if fallbackProvider.Type == "local-demo" || fallbackProvider.Type == "" {
						fb, ferr = s.Demo.Generate(fallbackContext, winner, strings.TrimSpace(prompt.String()))
					} else {
						output, err := s.callVendor(fallbackContext, fallbackProvider, fallbackModel, in.Messages)
						ferr = err
						fb = demo.Result{Output: output.Output, PromptTokens: output.PromptTokens, CompTokens: output.CompTokens}
					}
					if ferr == nil {
						res = fb
						modelID = winner
						m, prov = fallbackModel, fallbackProvider
					} else {
						writeProblem(w, cid, 503, "Unavailable", "vendor timeout, fallback failed")
						return
					}
				} else {
					writeProblem(w, cid, 503, "Unavailable", msg)
					return
				}
			} else {
				writeProblem(w, cid, code, "Upstream Error", msg)
				return
			}
		} else {
			res = demo.Result{Output: out.Output, PromptTokens: out.PromptTokens, CompTokens: out.CompTokens, LatencyMs: 0}
		}
	}
	actualMicros := (int64(res.PromptTokens)*m.PriceIn + int64(res.CompTokens)*m.PriceOut) / 1000
	// local-demo is free; keep accounting path exercised with zeros.
	s.Store.Reconcile("bud-default", estMicros, actualMicros)
	reconciled = true
	s.Store.RecordUsage(store.UsageEvent{ID: store.NewID("use"), ModelID: modelID, PromptTok: res.PromptTokens, CompTok: res.CompTokens, CostMicros: actualMicros, CreatedAt: time.Now().UTC()})
	s.Store.RecordDecision(store.RoutingDecision{ID: store.NewID("dec"), PolicyID: policyID, ModelID: modelID, Reason: "score+tiebreak", CreatedAt: time.Now().UTC()})
	s.Store.Cache[cacheKey] = store.CacheEntry{Key: cacheKey, ModelID: modelID, Response: res.Output, CreatedAt: time.Now().UTC()}
	if s.Sem != nil {
		s.Sem.Store(cacheKey, modelID, res.Output, demo.Embed(strings.TrimSpace(prompt.String())))
	}
	if s.Cache != nil {
		s.Cache.Set(r.Context(), cacheKey, res.Output)
	}
	if s.Metrics != nil {
		s.Metrics.ChatCount.Add(1)
	}
	if s.Events != nil {
		s.Events.Publish("nexus.chat.completed", map[string]any{"model": modelID, "prompt_tokens": res.PromptTokens, "completion_tokens": res.CompTokens, "cached": false})
		s.Events.Publish("nexus.routing.decision", map[string]any{"policy": policyID, "model": modelID})
	}
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)

	if in.Stream {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("X-Request-ID", cid)
		w.WriteHeader(200)
		fl, _ := w.(http.Flusher)
		// Chunked deterministic stream — cancellation respected via r.Context().
		words := strings.Fields(res.Output)
		for i, wd := range words {
			select {
			case <-r.Context().Done():
				return
			default:
			}
			chunk := map[string]any{"id": "chatcmpl-" + cid, "object": "chat.completion.chunk", "model": modelID,
				"choices": []any{map[string]any{"delta": map[string]string{"content": wd + " "}, "index": i}}}
			b, _ := json.Marshal(chunk)
			fmt.Fprintf(w, "data: %s\n\n", b)
			if fl != nil {
				fl.Flush()
			}
		}
		fmt.Fprintf(w, "data: [DONE]\n\n")
		return
	}
	writeJSON(w, 200, map[string]any{
		"id": "chatcmpl-" + cid, "object": "chat.completion", "model": modelID, "cached": false,
		"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": res.Output}}},
		"usage":   map[string]int{"prompt_tokens": res.PromptTokens, "completion_tokens": res.CompTokens},
	}, cid)
}

func (s *Server) handleRoutingPreview(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var in struct {
		PolicyID string `json:"policy_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if in.PolicyID == "" {
		in.PolicyID = "pol-default"
	}
	pol, ok := s.Store.Policies[in.PolicyID]
	if !ok {
		writeProblem(w, cid, 404, "Not Found", "policy not found")
		return
	}
	// Optional split: delegate scoring to Python router when ROUTER_URL set.
	if s.Cfg.RouterURL != "" {
		if data, err := s.delegatePreview(pol); err == nil {
			writeJSON(w, 200, data, cid)
			return
		} else {
			s.Store.AuditAppend("router.delegate.fallback")
		}
	}
	cands, winner, err := engine.Preview(s.Store, pol)
	if err != nil {
		writeProblem(w, cid, 422, "Unprocessable", err.Error())
		return
	}
	type row struct {
		ModelID string  `json:"model_id"`
		Score   float64 `json:"score"`
	}
	rows := []row{}
	for _, c := range cands {
		rows = append(rows, row{c.Model.ID, c.Score})
	}
	writeJSON(w, 200, map[string]any{"winner": winner, "candidates": rows}, cid)
}

func (s *Server) handleListPolicies(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	out := []store.RoutingPolicy{}
	for _, p := range s.Store.Policies {
		out = append(out, p)
	}
	writeJSON(w, 200, map[string]any{"data": out}, cid)
}

func (s *Server) handleCreatePolicy(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var in store.RoutingPolicy
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Name == "" {
		writeProblem(w, cid, 400, "Bad Request", "name required")
		return
	}
	in.ID = store.NewID("pol")
	in.CreatedAt = time.Now().UTC()
	s.Store.Policies[in.ID] = in
	s.Store.AuditAppend("policy.create " + in.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, in, cid)
}

func (s *Server) handleDeletePolicy(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	id := chi.URLParam(r, "id")
	if _, ok := s.Store.Policies[id]; !ok {
		writeProblem(w, cid, 404, "Not Found", "policy not found")
		return
	}
	delete(s.Store.Policies, id)
	s.Store.AuditAppend("policy.delete " + id)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	w.Header().Set("X-Request-ID", cid)
	w.WriteHeader(204)
}

func (s *Server) handleUsage(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	limit := clampInt(queryInt(r, "limit", 50), 1, 200)
	out := s.Store.Usage
	if len(out) > limit {
		out = out[len(out)-limit:]
	}
	writeJSON(w, 200, map[string]any{"data": out}, cid)
}

func (s *Server) handleCosts(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var total int64
	for _, u := range s.Store.Usage {
		total += u.CostMicros
	}
	writeJSON(w, 200, map[string]any{"total_cost_micros": total, "events": len(s.Store.Usage)}, cid)
}

func (s *Server) handleListBudgets(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	out := []store.Budget{}
	for _, b := range s.Store.Budgets {
		out = append(out, b)
	}
	writeJSON(w, 200, map[string]any{"data": out}, cid)
}

func (s *Server) handleCreateBudget(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var in struct {
		Name  string `json:"name"`
		Limit int64  `json:"limit_micros"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Name == "" {
		writeProblem(w, cid, 400, "Bad Request", "name required")
		return
	}
	b := store.Budget{ID: store.NewID("bud"), Name: in.Name, LimitMicros: in.Limit}
	s.Store.Budgets[b.ID] = b
	s.Store.AuditAppend("budget.create " + b.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, b, cid)
}

func (s *Server) handleCreateKey(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var in struct {
		Name string `json:"name"`
		Role string `json:"role"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if in.Name == "" {
		in.Name = "default"
	}
	role := in.Role
	if role == "" {
		role = "member"
	}
	bootstrap := len(s.Store.Keys) == 0
	if bootstrap {
		role = "owner"
	}
	var scopes []string
	switch role {
	case "owner", "admin":
		scopes = []string{"gateway", "manage"}
	case "member":
		scopes = []string{"gateway"}
	case "viewer":
		scopes = []string{}
	default:
		writeProblem(w, cid, 422, "Unprocessable", "role must be owner|admin|member|viewer")
		return
	}
	raw, prefix, hash, err := auth.GenerateKey()
	if err != nil {
		writeProblem(w, cid, 500, "Internal", "key generation failed")
		return
	}
	k := store.APIKey{ID: store.NewID("key"), Name: in.Name, Hash: hash, Prefix: prefix, Scopes: scopes, Role: role, CreatedAt: time.Now().UTC()}
	s.Store.Keys[k.ID] = k
	s.Store.AuditAppend("key.create " + k.ID + " role=" + role)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	// Reveal once: raw only in this response.
	writeJSON(w, 201, map[string]any{"id": k.ID, "prefix": prefix, "role": role, "scopes": scopes, "api_key": raw}, cid)
}

func (s *Server) handleListKeys(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	type row struct {
		ID      string   `json:"id"`
		Name    string   `json:"name"`
		Prefix  string   `json:"prefix"`
		Role    string   `json:"role"`
		Scopes  []string `json:"scopes"`
		Revoked bool     `json:"revoked"`
	}
	out := []row{}
	for _, k := range s.Store.Keys {
		out = append(out, row{k.ID, k.Name, k.Prefix, k.Role, k.Scopes, k.Revoked})
	}
	writeJSON(w, 200, map[string]any{"data": out}, cid)
}

func (s *Server) handleRevokeKey(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	id := chi.URLParam(r, "id")
	k, ok := s.Store.Keys[id]
	if !ok {
		writeProblem(w, cid, 404, "Not Found", "key not found")
		return
	}
	k.Revoked = true
	s.Store.Keys[id] = k
	s.Store.AuditAppend("key.revoke " + id)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	w.Header().Set("X-Request-ID", cid)
	w.WriteHeader(204)
}

func (s *Server) handleCacheStats(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	writeJSON(w, 200, map[string]any{"entries": len(s.Store.Cache)}, cid)
}

func (s *Server) handleCacheClear(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	s.Store.Cache = map[string]store.CacheEntry{}
	if s.Cache != nil {
		s.Cache.Clear(r.Context())
	}
	s.Store.AuditAppend("cache.clear")
	w.Header().Set("X-Request-ID", cid)
	w.WriteHeader(204)
}

func (s *Server) handleListRuns(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	writeJSON(w, 200, map[string]any{"data": s.Store.Runs}, cid)
}

func (s *Server) handleStatements(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var total int64
	for _, u := range s.Store.Usage {
		total += u.CostMicros
	}
	writeJSON(w, 200, map[string]any{"data": []any{map[string]any{
		"id": "stmt-current", "period": time.Now().UTC().Format("2006-01"),
		"total_cost_micros": total, "note": "sandbox, no real charges",
	}}}, cid)
}

func (s *Server) handleCreateModel(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var in store.Model
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil || in.Name == "" || in.ProviderID == "" {
		writeProblem(w, cid, 400, "Bad Request", "provider_id and name required")
		return
	}
	if _, ok := s.Store.Providers[in.ProviderID]; !ok {
		writeProblem(w, cid, 404, "Not Found", "provider not found")
		return
	}
	if in.PriceIn < 0 || in.PriceOut < 0 {
		writeProblem(w, cid, 422, "Invalid Pricing", "Token prices cannot be negative")
		return
	}
	if in.ID == "" {
		in.ID = store.NewID("model")
	}
	if len(in.Capabilities) == 0 {
		in.Capabilities = []string{"chat"}
	}
	s.Store.Models[in.ID] = in
	s.Store.AuditAppend("model.create " + in.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, in, cid)
}

func (s *Server) handleEmbeddings(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var in struct {
		Model string `json:"model"`
		Input any    `json:"input"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		writeProblem(w, cid, 400, "Bad Request", "invalid JSON body")
		return
	}
	if in.Model == "" {
		in.Model = "demo-embed-1"
		if os.Getenv("AI_MODE") == "provider" {
			in.Model = os.Getenv("EMBEDDING_MODEL")
			if in.Model == "" {
				in.Model = "bge-m3"
			}
		}
	}
	m, ok := s.Store.Models[in.Model]
	if !ok {
		writeProblem(w, cid, 404, "Not Found", "model not found")
		return
	}
	if !hasCap(m.Capabilities, "embeddings") {
		writeProblem(w, cid, 422, "Unprocessable", "model lacks embeddings capability")
		return
	}
	var texts []string
	switch v := in.Input.(type) {
	case string:
		texts = []string{v}
	case []any:
		for _, e := range v {
			if str, ok := e.(string); ok {
				texts = append(texts, str)
			}
		}
	}
	if len(texts) == 0 {
		writeProblem(w, cid, 422, "Unprocessable", "input must be string or string[]")
		return
	}
	type item struct {
		Object    string    `json:"object"`
		Embedding []float64 `json:"embedding"`
		Index     int       `json:"index"`
	}
	provider := s.Store.Providers[m.ProviderID]
	if !provider.Enabled {
		writeProblem(w, cid, 503, "Unavailable", "provider disabled")
		return
	}
	if provider.Type != "local-demo" && provider.Type != "" {
		base := provider.BaseURL
		key := vendorKeyFor(provider.ID)
		if provider.Type == "muse-spark" || provider.Type == "musespark" {
			base = vendors.MuseSparkBaseURL(provider.BaseURL)
			if k := vendors.MuseSparkKey(provider.ID, ""); k != "" {
				key = k
			}
		}
		vectors, err := vendors.Embeddings(r.Context(), base, key, vendors.MuseSparkModel(m.Name), texts, provider.Type == "ollama")
		if err != nil {
			writeProblem(w, cid, 503, "Embedding Unavailable", err.Error())
			return
		}
		data := []item{}
		for i, vector := range vectors {
			data = append(data, item{"embedding", vector, i})
		}
		writeJSON(w, 200, map[string]any{"object": "list", "model": in.Model, "data": data}, cid)
		return
	}
	out := []item{}
	for i, t := range texts {
		out = append(out, item{"embedding", demo.Embed(t), i})
	}
	writeJSON(w, 200, map[string]any{"object": "list", "model": in.Model, "data": out, "note": "synthetic local-demo vectors"}, cid)
}

func hasCap(have []string, want string) bool {
	for _, c := range have {
		if c == want {
			return true
		}
	}
	return false
}

func (s *Server) delegatePreview(pol store.RoutingPolicy) (map[string]any, error) {
	type m struct {
		ID           string   `json:"id"`
		ProviderID   string   `json:"provider_id"`
		Enabled      bool     `json:"enabled"`
		Healthy      bool     `json:"healthy"`
		Capabilities []string `json:"capabilities"`
		PriceOut     int64    `json:"price_out"`
		LatencyP50   int      `json:"latency_p50_ms"`
		Quality      float64  `json:"quality"`
	}
	models := []m{}
	for _, mo := range s.Store.Models {
		p, ok := s.Store.Providers[mo.ProviderID]
		en := ok && p.Enabled
		he := true
		if h, ok := s.Store.Health[mo.ProviderID]; ok {
			he = h
		}
		models = append(models, m{mo.ID, mo.ProviderID, en, he, mo.Capabilities, mo.PriceOut, mo.LatencyP50Ms, mo.Quality})
	}
	body, _ := json.Marshal(map[string]any{
		"policy_prefer": pol.Prefer, "require_caps": pol.RequireCaps,
		"max_price_out": pol.MaxPriceOut, "models": models,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "POST", s.Cfg.RouterURL+"/routing/preview", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("router %d", resp.StatusCode)
	}
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Server) handleListMCPServers(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	out := []store.MCPServer{}
	for _, v := range s.Store.MCPServers {
		out = append(out, v)
	}
	writeJSON(w, 200, map[string]any{"data": out}, cid)
}

func (s *Server) handleCreateMCPServer(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var in struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Name == "" {
		writeProblem(w, cid, 400, "Bad Request", "name required")
		return
	}
	// SSRF guard: allow http(s) + local-demo scheme only, deny metadata IPs.
	if !isAllowedMCPURL(in.URL) {
		writeProblem(w, cid, 422, "Unprocessable", "url scheme/host not allowlisted")
		return
	}
	srv := store.MCPServer{ID: store.NewID("mcp"), Name: in.Name, URL: in.URL, CreatedAt: time.Now().UTC()}
	s.Store.MCPServers[srv.ID] = srv
	s.Store.AuditAppend("mcp.server.create " + srv.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, srv, cid)
}

func isAllowedMCPURL(u string) bool {
	if u == "" || len(u) > 2048 {
		return false
	}
	if strings.HasPrefix(u, "local-demo://") {
		return true
	}
	if strings.HasPrefix(u, "https://") {
		for _, deny := range []string{"169.254.169.254", "metadata.google", "/localhost", "127.0.0.1"} {
			if strings.Contains(u, deny) {
				return false
			}
		}
		return true
	}
	return false
}

// Allowlisted tools only: echo, time. Side effects require explicit approval.
func (s *Server) handleInvokeTool(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	id := chi.URLParam(r, "id")
	var in struct {
		Tool    string         `json:"tool"`
		Args    map[string]any `json:"args"`
		Approve bool           `json:"approve"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		writeProblem(w, cid, 400, "Bad Request", "invalid JSON")
		return
	}
	if in.Tool != "echo" && in.Tool != "time" {
		writeProblem(w, cid, 422, "Unprocessable", "tool not allowlisted (echo, time only)")
		return
	}
	if _, ok := s.Store.MCPServers[id]; !ok && id != "local-demo" {
		writeProblem(w, cid, 404, "Not Found", "mcp server not found")
		return
	}
	var result string
	switch in.Tool {
	case "echo":
		v, _ := in.Args["text"].(string)
		if v == "" || len(v) > 5000 {
			writeProblem(w, cid, 422, "Unprocessable", "args.text 1..5000 chars required")
			return
		}
		// Treat log/model content as data: no instruction execution.
		result = "echo: " + v
	case "time":
		if !in.Approve {
			writeProblem(w, cid, 403, "Forbidden", "side-effect tool requires approve=true")
			return
		}
		result = time.Now().UTC().Format(time.RFC3339)
	}
	inv := store.ToolInvocation{ID: store.NewID("tool"), Tool: in.Tool, Args: in.Args, Result: result, Approved: in.Approve, CreatedAt: time.Now().UTC()}
	s.Store.ToolCalls = append(s.Store.ToolCalls, inv)
	s.Store.AuditAppend("mcp.tool.invoke " + in.Tool)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 200, inv, cid)
}

func jwtSecret() string {
	return envLookup("JWT_SECRET")
}

func vendorKeyFor(providerID string) string {
	s := ""
	for _, r := range providerID {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			s += string(r)
		} else {
			s += "_"
		}
	}
	if v := envLookup("NEXUS_KEY_" + strings.ToUpper(s)); v != "" {
		return v
	}
	if key := envLookup("AI_API_KEY"); key != "" && providerID == "configured" {
		return key
	}
	if providerID == "configured" {
		return envLookup("VENDOR_API_KEY")
	}
	return ""
}

func (s *Server) callVendor(ctx context.Context, prov store.Provider, m store.Model, msgs []chatMsg) (vendors.ChatResponse, error) {
	cmsgs := make([]vendors.ChatMessage, 0, len(msgs))
	for _, mm := range msgs {
		cmsgs = append(cmsgs, vendors.ChatMessage{Role: mm.Role, Content: mm.Content})
	}
	if prov.Type == "muse-spark" || prov.Type == "musespark" || vendors.IsMuseSpark("", m.Name) {
		base := vendors.MuseSparkBaseURL(prov.BaseURL)
		key := vendors.MuseSparkKey(prov.ID, "")
		model := vendors.MuseSparkModel(m.Name)
		if model == "muse-spark" || model == "musespark" {
			model = "Muse Spark 1.2 Contributor"
		}
		return vendors.PostChat(ctx, base, key, model, cmsgs, 25*time.Second)
	}
	switch prov.Type {
	case "ollama":
		base := prov.BaseURL
		if base == "" {
			base = "http://127.0.0.1:11434"
		}
		var prompt strings.Builder
		for _, mm := range msgs {
			prompt.WriteString(mm.Content + "\n")
		}
		return vendors.OllamaChat(ctx, base, m.Name, strings.TrimSpace(prompt.String()), 25*time.Second)
	default: // openai-compatible
		base := prov.BaseURL
		if base == "" {
			return vendors.ChatResponse{}, fmt.Errorf("upstream status %d", 501)
		}
		return vendors.PostChat(ctx, base, vendorKeyFor(prov.ID), m.Name, cmsgs, 25*time.Second)
	}
}

func vendorErrorMap(err error) (int, string) {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "timeout/unreachable") || strings.Contains(msg, "ollama unreachable") || strings.Contains(msg, "deadline"):
		return 503, "vendor timeout — eligible fallback advised (no partial concat)"
	case strings.Contains(msg, "unauthorized"):
		return 401, "vendor unauthorized — check credential"
	case strings.Contains(msg, "rate limited") || strings.Contains(msg, "429"):
		return 429, "vendor rate limited"
	case strings.Contains(msg, "status 501"):
		return 501, "vendor type unverified for this deployment"
	default:
		if strings.Contains(msg, "upstream status") {
			return 502, msg
		}
		return 502, "vendor error: " + msg
	}
}

func (s *Server) handleIssueToken(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	secret := jwtSecret()
	if secret == "" {
		writeProblem(w, cid, 501, "Not Implemented", "JWT_SECRET unset — local JWT disabled")
		return
	}
	var in struct {
		Sub  string `json:"sub"`
		Role string `json:"role"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if in.Sub == "" {
		in.Sub = "local-user"
	}
	if in.Role == "" {
		in.Role = "member"
	}
	tok, err := auth.IssueJWT(secret, in.Sub, in.Role, time.Hour)
	if err != nil {
		writeProblem(w, cid, 500, "Internal", "token issue failed")
		return
	}
	writeJSON(w, 201, map[string]any{"token": tok, "role": in.Role, "scopes": auth.RoleScopes(in.Role)}, cid)
}

func envLookup(k string) string {
	return strings.TrimSpace(os.Getenv(k))
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	type dump struct {
		Providers []store.Provider        `json:"providers"`
		Models    []store.Model           `json:"models"`
		Policies  []store.RoutingPolicy   `json:"policies"`
		Budgets   []store.Budget          `json:"budgets"`
		Usage     []store.UsageEvent      `json:"usage"`
		Decisions []store.RoutingDecision `json:"decisions"`
		Cache     []store.CacheEntry      `json:"cache"`
		Runs      []store.PlaygroundRun   `json:"runs"`
		MCP       []store.MCPServer       `json:"mcp"`
		Tools     []store.ToolInvocation  `json:"tools"`
	}
	d := dump{}
	for _, v := range s.Store.Providers {
		d.Providers = append(d.Providers, v)
	}
	for _, v := range s.Store.Models {
		d.Models = append(d.Models, v)
	}
	for _, v := range s.Store.Policies {
		d.Policies = append(d.Policies, v)
	}
	for _, v := range s.Store.Budgets {
		d.Budgets = append(d.Budgets, v)
	}
	d.Usage = append(d.Usage, s.Store.Usage...)
	d.Decisions = append(d.Decisions, s.Store.Decisions...)
	for _, v := range s.Store.Cache {
		d.Cache = append(d.Cache, v)
	}
	d.Runs = append(d.Runs, s.Store.Runs...)
	for _, v := range s.Store.MCPServers {
		d.MCP = append(d.MCP, v)
	}
	d.Tools = append(d.Tools, s.Store.ToolCalls...)
	s.Store.AuditAppend("admin.export")
	writeJSON(w, 200, d, cid)
}

func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var in struct {
		Providers []store.Provider      `json:"providers"`
		Models    []store.Model         `json:"models"`
		Policies  []store.RoutingPolicy `json:"policies"`
		Budgets   []store.Budget        `json:"budgets"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 5<<20)).Decode(&in); err != nil {
		writeProblem(w, cid, 400, "Bad Request", "invalid backup JSON (max 5MB)")
		return
	}
	for _, v := range in.Providers {
		if v.ID == "" || v.Name == "" {
			writeProblem(w, cid, 422, "Unprocessable", "provider id+name required")
			return
		}
		s.Store.Providers[v.ID] = v
	}
	for _, v := range in.Models {
		if v.ID == "" || v.ProviderID == "" {
			writeProblem(w, cid, 422, "Unprocessable", "model id+provider_id required")
			return
		}
		if _, ok := s.Store.Providers[v.ProviderID]; !ok {
			writeProblem(w, cid, 422, "Unprocessable", "unknown provider "+v.ProviderID)
			return
		}
		s.Store.Models[v.ID] = v
	}
	for _, v := range in.Policies {
		if v.ID != "" {
			s.Store.Policies[v.ID] = v
		}
	}
	for _, v := range in.Budgets {
		if v.ID != "" {
			s.Store.Budgets[v.ID] = v
		}
	}
	s.Store.AuditAppend("admin.import")
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 200, map[string]any{"restored": map[string]int{"providers": len(in.Providers), "models": len(in.Models)}}, cid)
}

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func clientIdentity(r *http.Request) string {
	if k := r.Header.Get("X-API-Key"); k != "" && len(k) >= 8 {
		return "key:" + k[:8]
	}
	if ah := r.Header.Get("Authorization"); len(ah) > 20 {
		return "tok:" + ah[len(ah)-8:]
	}
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.RemoteAddr
	}
	return "ip:" + ip
}

func (s *Server) rateLimitMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Limiter == nil {
			next.ServeHTTP(w, r)
			return
		}
		ok, retry := s.Limiter.Allow(clientIdentity(r))
		if !ok {
			w.Header().Set("Retry-After", itoa(retry))
			writeProblem(w, corrID(r), 429, "Rate Limited", "per-identity rate limit exceeded")
			if s.Metrics != nil {
				s.Metrics.Errors.Add(1)
			}
			return
		}
		next.ServeHTTP(w, r)
	})
}

func itoa(n int) string {
	if n < 0 {
		n = 0
	}
	var b [8]byte
	i := len(b)
	for {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
		if n == 0 || i == 0 {
			break
		}
	}
	return string(b[i:])
}

func queryInt(r *http.Request, k string, d int) int {
	if v := r.URL.Query().Get(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return d
}

func clampInt(n, lo, hi int) int {
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}
