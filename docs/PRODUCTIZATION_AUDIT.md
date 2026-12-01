# 01-NexusAI — eksik ve doğrulama envanteri

Bu kayıt uygulama sırasında güncellenir. Aşağıdaki metin eşleşmeleri tek başına hata kanıtı değildir; test veya demo profilinde bilinçli kullanılan örnekler de bulunabilir.

## İncelenen ürün eksikleri

- [ ] Sağlayıcı teknik model kimliği ve gerçek bağlantısı
- [ ] Kullanıcı/model/mesaj rollerine göre cache ayrımı
- [ ] Gerçek yerel embedding
- [ ] Yeniden başlatmada anahtar ve kullanım kalıcılığı
- [ ] Canlı upstream streaming ve gerçek fallback doğrulaması

## Kaynakta incelenecek işaretler

- `services/api/main.go:11` — `"nexusai/api/internal/demo"`
- `services/api/main.go:22` — `// Demo embedding model (deterministic, zero price).`
- `services/api/main.go:23` — `mem.Models["demo-embed-1"] = store.Model{ID: "demo-embed-1", ProviderID: "prov-demo", Name: "demo-embed-1", Capabilities: []string{"embeddings"}, ContextLimit: `
- `services/api/main.go:29` — `if _, ok := mem.Models["demo-embed-1"]; !ok {`
- `services/api/main.go:30` — `mem.Models["demo-embed-1"] = store.Model{ID: "demo-embed-1", ProviderID: "prov-demo", Name: "demo-embed-1", Capabilities: []string{"embeddings"}, ContextLimit: `
- `services/api/main.go:35` — `Cfg: cfg, Store: mem, Demo: demo.Adapter{LatencyMs: cfg.DemoLatencyMs},`
- `services/api/internal/demo/adapter.go:1` — `package demo`
- `services/api/internal/demo/adapter.go:10` — `// Adapter is the deterministic local demo adapter.`
- `services/api/internal/demo/adapter.go:11` — `// Clearly distinguished from real integrations: Type == "local-demo",`
- `services/api/internal/demo/adapter.go:31` — `// Embed is deterministic local-demo embedding: SHA256 → 8-dim float in [-1,1].`
- `services/api/internal/demo/adapter.go:32` — `// Clearly synthetic; for similarity smoke tests only, not a real model.`
- `services/api/internal/demo/adapter.go:34` — `h := sha256.Sum256([]byte("nexus-demo-embed:" + text))`
- `services/api/internal/demo/adapter.go:43` — `// Generate is deterministic: echo for demo-echo-1, reverse-words for demo-reverse-1.`
- `services/api/internal/demo/adapter.go:53` — `case "demo-reverse-1":`
- `services/api/internal/demo/adapter.go:58` — `out = "demo-reverse-1: " + strings.Join(w, " ")`
- `services/api/internal/demo/adapter.go:60` — `out = "demo-echo-1: " + prompt`
- `services/api/internal/vendors/openai_test.go:14` — `_, _ = w.Write([]byte('{"choices":[{"message":{"content":"hi stub"}}],"usage":{"prompt_tokens":2,"completion_tokens":3}}'))`
- `services/api/internal/vendors/openai_test.go:21` — `if res.Output != "hi stub" || res.PromptTokens != 2 || res.CompTokens != 3 {`
- `services/api/internal/auth/jwt.go:14` — `// Claims: {sub, role, exp}. Full OIDC discovery (JWKS) queued —`
- `services/api/internal/httpapi/server.go:20` — `"nexusai/api/internal/demo"`
- `services/api/internal/httpapi/server.go:32` — `Demo    demo.Adapter`
- `services/api/internal/httpapi/server.go:139` — `// Demo without key: health, models list, chat via local-demo, routing preview.`
- `services/api/internal/httpapi/server.go:377` — `var res demo.Result`
- `services/api/internal/httpapi/server.go:378` — `if prov.Type == "local-demo" || prov.Type == "" {`
- `services/api/internal/httpapi/server.go:380` — `res, err = s.Demo.Generate(ctx, modelID, strings.TrimSpace(prompt.String()))`
- `services/api/internal/httpapi/server.go:399` — `fb, ferr := s.Demo.Generate(ctx, winner, strings.TrimSpace(prompt.String()))`
- `services/api/internal/httpapi/server.go:416` — `res = demo.Result{Output: out.Output, PromptTokens: out.PromptTokens, CompTokens: out.CompTokens, LatencyMs: 0}`
- `services/api/internal/httpapi/server.go:420` — `// local-demo is free; keep accounting path exercised with zeros.`
- `services/api/internal/httpapi/server.go:693` — `in.Model = "demo-echo-1"`
- `services/api/internal/httpapi/server.go:697` — `res, err := s.Demo.Generate(ctx, in.Model, in.Prompt)`
- `services/api/internal/httpapi/server.go:759` — `in.Model = "demo-embed-1"`
- `services/api/internal/httpapi/server.go:795` — `if provider.Type != "local-demo" && provider.Type != "" {`
- `services/api/internal/httpapi/server.go:810` — `out = append(out, item{"embedding", demo.Embed(t), i})`
- `services/api/internal/httpapi/server.go:812` — `writeJSON(w, 200, map[string]any{"object": "list", "model": in.Model, "data": out, "note": "synthetic local-demo vectors"}, cid)`
- `services/api/internal/httpapi/server.go:887` — `// SSRF guard: allow http(s) + local-demo scheme only, deny metadata IPs.`
- `services/api/internal/httpapi/server.go:903` — `if strings.HasPrefix(u, "local-demo://") {`
- `services/api/internal/httpapi/server.go:934` — `if _, ok := s.Store.MCPServers[id]; !ok && id != "local-demo" {`
- `services/api/internal/httpapi/server_test.go:12` — `"nexusai/api/internal/demo"`
- `services/api/internal/httpapi/server_test.go:17` — `return &Server{Cfg: config.Config{AllowAnon: true, DemoLatencyMs: 1}, Store: store.NewMemory(), Demo: demo.Adapter{LatencyMs: 1}}`
- `services/api/internal/httpapi/server_test.go:61` — `// Tiny budget to force contention. local-demo is free (price 0) so use priced model.`
- `services/api/internal/httpapi/server_test.go:62` — `s.Store.Models["priced-1"] = store.Model{ID: "priced-1", ProviderID: "prov-demo", Name: "priced-1", Capabilities: []string{"chat"}, PriceOut: 1000000, LatencyP5`
- `services/api/internal/httpapi/server_test.go:120` — `req := httptest.NewRequest("POST", "/mcp/tools/local-demo/invoke", bytes.NewReader([]byte('{"tool":"exec","args":{}}')))`
- `services/api/internal/httpapi/server_test.go:137` — `payload := '{"model":"demo-embed-1","input":"hello"}'`
- `services/api/internal/httpapi/server_test.go:247` — `if !bytes.Contains(rec.Body.Bytes(), []byte("demo-")) {`
- `services/api/internal/httpapi/server_test.go:248` — `t.Fatalf("expected demo fallback model, got %s", rec.Body.String())`
- `services/api/internal/obs/tracing.go:11` — `// OTLP collector export queued — spans logged locally with cid/traceID.`
- `services/api/internal/ratelimit/ratelimit.go:9` — `// Thread-safe, in-memory; distributed counting queued (Redis cell) —`
- `services/api/internal/ratelimit/ratelimit.go:10` — `// local bucket is the correct scope for single-replica demo.`
- `services/api/internal/engine/policy_test.go:35` — `s.Health["prov-demo"] = false`
- `services/api/internal/engine/policy_test.go:40` — `s.Health["prov-demo"] = true`
- `services/api/internal/engine/policy_test.go:48` — `s.Models["expensive-1"] = store.Model{ID: "expensive-1", ProviderID: "prov-demo", Name: "expensive-1", Capabilities: []string{"chat"}, PriceOut: 50000, LatencyP`
- `services/api/internal/store/memory.go:16` — `Type      string    'json:"type"' // local-demo | openai-compatible | anthropic | ollama | vllm`
- `services/api/internal/store/memory.go:31` — `Quality      float64 'json:"quality"' // 0..1 synthetic benchmark label`
- `services/api/internal/store/memory.go:141` — `// Deterministic seed fixtures — clearly labeled synthetic.`
- `services/api/internal/store/memory.go:143` — `m.Providers["prov-demo"] = Provider{ID: "prov-demo", Name: "local-demo", Type: "local-demo", Enabled: true, CreatedAt: now}`
- `services/api/internal/store/memory.go:144` — `m.Health["prov-demo"] = true`
- `services/api/internal/store/memory.go:145` — `m.Models["demo-echo-1"] = Model{ID: "demo-echo-1", ProviderID: "prov-demo", Name: "demo-echo-1", Capabilities: []string{"chat"}, ContextLimit: 4096, PriceIn: 0,`
- `services/api/internal/store/memory.go:146` — `m.Models["demo-reverse-1"] = Model{ID: "demo-reverse-1", ProviderID: "prov-demo", Name: "demo-reverse-1", Capabilities: []string{"chat"}, ContextLimit: 4096, Pr`
- `services/api/internal/store/memory.go:147` — `m.Models["demo-embed-1"] = Model{ID: "demo-embed-1", ProviderID: "prov-demo", Name: "demo-embed-1", Capabilities: []string{"embeddings"}, ContextLimit: 4096, La`
- `services/api/internal/store/persist.go:25` — `_, _ = pool.Exec(ctx, 'CREATE TABLE IF NOT EXISTS tool_invocations (id TEXT PRIMARY KEY, server_id TEXT NOT NULL DEFAULT 'local-demo', tool TEXT NOT NULL, args `
- `services/api/internal/store/persist.go:288` — `if _, err := pool.Exec(ctx, 'INSERT INTO tool_invocations(id,server_id,tool,args,result,approved,created_at) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO NO`
- `services/api/internal/store/configured.go:25` — `if provider.Type == "local-demo" {`
