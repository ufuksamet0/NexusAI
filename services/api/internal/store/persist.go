package store

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Postgres persistence Phase 3b: full write-through + load-on-start.
// Memory remains live store; PG is durable copy when DATABASE_URL set.
// Event tables use ON CONFLICT DO NOTHING (idempotent resync).
// Dimension tables use upsert (last-write-wins, documented).

func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return pgxpool.New(ctx, databaseURL)
}

func ensureMCP(pool *pgxpool.Pool, ctx context.Context) {
	_, _ = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS mcp_servers (id TEXT PRIMARY KEY, name TEXT NOT NULL, url TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now())`)
	_, _ = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS tool_invocations (id TEXT PRIMARY KEY, server_id TEXT NOT NULL DEFAULT 'local-demo', tool TEXT NOT NULL, args JSONB NOT NULL DEFAULT '{}', result TEXT NOT NULL DEFAULT '', approved BOOLEAN NOT NULL DEFAULT FALSE, created_at TIMESTAMPTZ NOT NULL DEFAULT now())`)
}

func LoadFromPostgres(m *Memory, databaseURL string) error {
	if databaseURL == "" {
		return nil
	}
	ctx := context.Background()
	pool, err := Connect(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	ensureMCP(pool, ctx)

	var provCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM providers`).Scan(&provCount); err != nil {
		return err
	}
	if provCount == 0 {
		return SyncToPostgres(m, databaseURL)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if rows, err := pool.Query(ctx, `SELECT id,name,type,enabled,coalesce(base_url,''),created_at FROM providers`); err == nil {
		defer rows.Close()
		np := map[string]Provider{}
		for rows.Next() {
			var p Provider
			if err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Enabled, &p.BaseURL, &p.CreatedAt); err == nil {
				np[p.ID] = p
				m.Health[p.ID] = p.Enabled
			}
		}
		rows.Close()
		if len(np) > 0 {
			m.Providers = np
		}
	}
	if rows, err := pool.Query(ctx, `SELECT id,provider_id,name,capabilities,context_limit,price_in_micros_per_1k,price_out_micros_per_1k,latency_p50_ms,quality FROM models`); err == nil {
		nm := map[string]Model{}
		for rows.Next() {
			var mo Model
			var caps []string
			if err := rows.Scan(&mo.ID, &mo.ProviderID, &mo.Name, &caps, &mo.ContextLimit, &mo.PriceIn, &mo.PriceOut, &mo.LatencyP50Ms, &mo.Quality); err == nil {
				mo.Capabilities = caps
				nm[mo.ID] = mo
			}
		}
		rows.Close()
		if len(nm) > 0 {
			m.Models = nm
		}
	}
	if rows, err := pool.Query(ctx, `SELECT id,name,max_price_out_micros_per_1k,require_caps,prefer,created_at FROM routing_policies`); err == nil {
		np := map[string]RoutingPolicy{}
		for rows.Next() {
			var p RoutingPolicy
			var caps []string
			if err := rows.Scan(&p.ID, &p.Name, &p.MaxPriceOut, &caps, &p.Prefer, &p.CreatedAt); err == nil {
				p.RequireCaps = caps
				np[p.ID] = p
			}
		}
		rows.Close()
		for k, v := range np {
			m.Policies[k] = v
		}
	}
	if rows, err := pool.Query(ctx, `SELECT id,name,limit_micros,spent_micros,reserved_micros FROM budgets`); err == nil {
		for rows.Next() {
			var b Budget
			if err := rows.Scan(&b.ID, &b.Name, &b.LimitMicros, &b.SpentMicros, &b.ReservedMicros); err == nil {
				if _, ok := m.Budgets[b.ID]; !ok {
					m.Budgets[b.ID] = b
				} else {
					cur := m.Budgets[b.ID]
					cur.SpentMicros = b.SpentMicros
					m.Budgets[b.ID] = cur
				}
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,name,hash,prefix,scopes,coalesce(role,''),revoked,created_at FROM api_keys`); err == nil {
		for rows.Next() {
			var k APIKey
			var scopes []string
			var role string
			if err := rows.Scan(&k.ID, &k.Name, &k.Hash, &k.Prefix, &scopes, &role, &k.Revoked, &k.CreatedAt); err == nil {
				k.Scopes = scopes
				k.Role = role
				m.Keys[k.ID] = k
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT key,model_id,response,created_at FROM cache_entries ORDER BY created_at DESC LIMIT 1000`); err == nil {
		for rows.Next() {
			var e CacheEntry
			if err := rows.Scan(&e.Key, &e.ModelID, &e.Response, &e.CreatedAt); err == nil {
				m.Cache[e.Key] = e
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,model_id,prompt_tokens,completion_tokens,cost_micros,created_at FROM usage_events ORDER BY created_at DESC LIMIT 500`); err == nil {
		var loaded []UsageEvent
		for rows.Next() {
			var u UsageEvent
			if err := rows.Scan(&u.ID, &u.ModelID, &u.PromptTok, &u.CompTok, &u.CostMicros, &u.CreatedAt); err == nil {
				loaded = append(loaded, u)
			}
		}
		rows.Close()
		for i := len(loaded) - 1; i >= 0; i-- {
			m.Usage = append(m.Usage, loaded[i])
		}
	}
	if rows, err := pool.Query(ctx, `SELECT id,policy_id,model_id,reason,created_at FROM routing_decisions ORDER BY created_at DESC LIMIT 500`); err == nil {
		var loaded []RoutingDecision
		for rows.Next() {
			var d RoutingDecision
			if err := rows.Scan(&d.ID, &d.PolicyID, &d.ModelID, &d.Reason, &d.CreatedAt); err == nil {
				loaded = append(loaded, d)
			}
		}
		rows.Close()
		for i := len(loaded) - 1; i >= 0; i-- {
			m.Decisions = append(m.Decisions, loaded[i])
		}
	}
	if rows, err := pool.Query(ctx, `SELECT id,session_id,model_id,prompt,output,latency_ms,created_at FROM playground_runs ORDER BY created_at DESC LIMIT 200`); err == nil {
		var loaded []PlaygroundRun
		for rows.Next() {
			var r PlaygroundRun
			if err := rows.Scan(&r.ID, &r.SessionID, &r.ModelID, &r.Prompt, &r.Output, &r.LatencyMs, &r.CreatedAt); err == nil {
				loaded = append(loaded, r)
			}
		}
		rows.Close()
		for i := len(loaded) - 1; i >= 0; i-- {
			m.Runs = append(m.Runs, loaded[i])
		}
	}
	if rows, err := pool.Query(ctx, `SELECT id,name,url,created_at FROM mcp_servers`); err == nil {
		for rows.Next() {
			var s MCPServer
			if err := rows.Scan(&s.ID, &s.Name, &s.URL, &s.CreatedAt); err == nil {
				if m.MCPServers == nil {
					m.MCPServers = map[string]MCPServer{}
				}
				m.MCPServers[s.ID] = s
			}
		}
		rows.Close()
	}
	return nil
}

func SyncToPostgres(m *Memory, databaseURL string) error {
	if databaseURL == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	ensureMCP(pool, ctx)

	m.mu.Lock()
	provs := make([]Provider, 0, len(m.Providers))
	for _, p := range m.Providers {
		provs = append(provs, p)
	}
	models := make([]Model, 0, len(m.Models))
	for _, v := range m.Models {
		models = append(models, v)
	}
	pols := make([]RoutingPolicy, 0, len(m.Policies))
	for _, v := range m.Policies {
		pols = append(pols, v)
	}
	buds := make([]Budget, 0, len(m.Budgets))
	for _, v := range m.Budgets {
		buds = append(buds, v)
	}
	keys := make([]APIKey, 0, len(m.Keys))
	for _, v := range m.Keys {
		keys = append(keys, v)
	}
	cache := make([]CacheEntry, 0, len(m.Cache))
	for _, v := range m.Cache {
		cache = append(cache, v)
	}
	usage := append([]UsageEvent(nil), m.Usage...)
	decs := append([]RoutingDecision(nil), m.Decisions...)
	runs := append([]PlaygroundRun(nil), m.Runs...)
	mcps := make([]MCPServer, 0, len(m.MCPServers))
	for _, v := range m.MCPServers {
		mcps = append(mcps, v)
	}
	tools := append([]ToolInvocation(nil), m.ToolCalls...)
	m.mu.Unlock()

	for _, p := range provs {
		if _, err := pool.Exec(ctx, `INSERT INTO providers(id,name,type,enabled,base_url,created_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT (id) DO UPDATE SET name=$2,type=$3,enabled=$4`, p.ID, p.Name, p.Type, p.Enabled, p.BaseURL, p.CreatedAt); err != nil {
			return err
		}
	}
	for _, mo := range models {
		if _, err := pool.Exec(ctx, `INSERT INTO models(id,provider_id,name,capabilities,context_limit,price_in_micros_per_1k,price_out_micros_per_1k,latency_p50_ms,quality) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT (id) DO NOTHING`, mo.ID, mo.ProviderID, mo.Name, mo.Capabilities, mo.ContextLimit, mo.PriceIn, mo.PriceOut, mo.LatencyP50Ms, mo.Quality); err != nil {
			log.Printf("sync model: %v", err)
		}
	}
	for _, p := range pols {
		if _, err := pool.Exec(ctx, `INSERT INTO routing_policies(id,name,max_price_out_micros_per_1k,require_caps,prefer,created_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT (id) DO UPDATE SET name=$2,prefer=$5`, p.ID, p.Name, p.MaxPriceOut, p.RequireCaps, p.Prefer, p.CreatedAt); err != nil {
			log.Printf("sync policy: %v", err)
		}
	}
	for _, b := range buds {
		if _, err := pool.Exec(ctx, `INSERT INTO budgets(id,name,limit_micros,spent_micros,reserved_micros) VALUES($1,$2,$3,$4,$5) ON CONFLICT (id) DO UPDATE SET spent_micros=$4,reserved_micros=$5,limit_micros=$3`, b.ID, b.Name, b.LimitMicros, b.SpentMicros, b.ReservedMicros); err != nil {
			log.Printf("sync budget: %v", err)
		}
	}
	// role column may not exist on older DBs (001 only); add if missing.
	_, _ = pool.Exec(ctx, `ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT ''`)
	for _, k := range keys {
		if _, err := pool.Exec(ctx, `INSERT INTO api_keys(id,name,hash,prefix,scopes,role,revoked,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (id) DO UPDATE SET revoked=$7,scopes=$5,role=$6`, k.ID, k.Name, k.Hash, k.Prefix, k.Scopes, k.Role, k.Revoked, k.CreatedAt); err != nil {
			log.Printf("sync key: %v", err)
		}
	}
	for _, e := range cache {
		if _, err := pool.Exec(ctx, `INSERT INTO cache_entries(key,model_id,response,created_at) VALUES($1,$2,$3,$4) ON CONFLICT (key) DO NOTHING`, e.Key, e.ModelID, e.Response, e.CreatedAt); err != nil {
			log.Printf("sync cache: %v", err)
		}
	}
	for _, u := range usage {
		if _, err := pool.Exec(ctx, `INSERT INTO usage_events(id,model_id,prompt_tokens,completion_tokens,cost_micros,created_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT (id) DO NOTHING`, u.ID, u.ModelID, u.PromptTok, u.CompTok, u.CostMicros, u.CreatedAt); err != nil {
			log.Printf("sync usage: %v", err)
		}
	}
	for _, d := range decs {
		if _, err := pool.Exec(ctx, `INSERT INTO routing_decisions(id,policy_id,model_id,reason,created_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT (id) DO NOTHING`, d.ID, d.PolicyID, d.ModelID, d.Reason, d.CreatedAt); err != nil {
			log.Printf("sync decision: %v", err)
		}
	}
	for _, r := range runs {
		if _, err := pool.Exec(ctx, `INSERT INTO playground_runs(id,session_id,model_id,prompt,output,latency_ms,created_at) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO NOTHING`, r.ID, r.SessionID, r.ModelID, r.Prompt, r.Output, r.LatencyMs, r.CreatedAt); err != nil {
			log.Printf("sync run: %v", err)
		}
	}
	for _, s := range mcps {
		if _, err := pool.Exec(ctx, `INSERT INTO mcp_servers(id,name,url,created_at) VALUES($1,$2,$3,$4) ON CONFLICT (id) DO NOTHING`, s.ID, s.Name, s.URL, s.CreatedAt); err != nil {
			log.Printf("sync mcp: %v", err)
		}
	}
	for _, t := range tools {
		ab, _ := json.Marshal(t.Args)
		if _, err := pool.Exec(ctx, `INSERT INTO tool_invocations(id,server_id,tool,args,result,approved,created_at) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO NOTHING`, t.ID, "local-demo", t.Tool, string(ab), t.Result, t.Approved, t.CreatedAt); err != nil {
			log.Printf("sync tool: %v", err)
		}
	}
	return nil
}

// BestEffortSync never blocks the request path.
func BestEffortSync(m *Memory, databaseURL string) {
	if databaseURL == "" {
		return
	}
	go func() {
		if err := SyncToPostgres(m, databaseURL); err != nil {
			log.Printf("pg sync: %v", err)
		}
	}()
}
