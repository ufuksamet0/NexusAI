package store

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// Domain records — field subset of DATA_MODEL.md, enough for vertical slice.
// Full schema lives in migrations/001_init.sql; memory impl mirrors it.

type Provider struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // local-demo | openai-compatible | anthropic | ollama | vllm
	Enabled   bool      `json:"enabled"`
	BaseURL   string    `json:"base_url,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Model struct {
	ID           string  `json:"id"`
	ProviderID   string  `json:"provider_id"`
	Name         string  `json:"name"`
	Capabilities []string `json:"capabilities"` // chat, embeddings, images, tools
	ContextLimit int     `json:"context_limit"`
	PriceIn      int64   `json:"price_in_micros_per_1k"`  // micros USD per 1k tokens
	PriceOut     int64   `json:"price_out_micros_per_1k"`
	LatencyP50Ms int     `json:"latency_p50_ms"`
	Quality      float64 `json:"quality"` // 0..1 synthetic benchmark label
}

type RoutingPolicy struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	MaxPriceOut int64     `json:"max_price_out_micros_per_1k"`
	RequireCaps []string  `json:"require_caps"`
	Prefer      string    `json:"prefer"` // cheapest | fastest | balanced
	CreatedAt   time.Time `json:"created_at"`
}

type RoutingDecision struct {
	ID        string    `json:"id"`
	PolicyID  string    `json:"policy_id"`
	ModelID   string    `json:"model_id"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type UsageEvent struct {
	ID        string    `json:"id"`
	ModelID   string    `json:"model_id"`
	PromptTok int       `json:"prompt_tokens"`
	CompTok   int       `json:"completion_tokens"`
	CostMicros int64    `json:"cost_micros"`
	CreatedAt time.Time `json:"created_at"`
}

type Budget struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	LimitMicros  int64  `json:"limit_micros"`
	SpentMicros  int64  `json:"spent_micros"`
	ReservedMicros int64 `json:"reserved_micros"`
}

type APIKey struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Hash      string    `json:"-"`
	Prefix    string    `json:"prefix"`
	Scopes    []string  `json:"scopes"`
	Role      string    `json:"role"` // owner | admin | member | viewer
	Revoked   bool      `json:"revoked"`
	CreatedAt time.Time `json:"created_at"`
}

type MCPServer struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

type ToolInvocation struct {
	ID        string    `json:"id"`
	Tool      string    `json:"tool"`
	Args      map[string]any `json:"args"`
	Result    string    `json:"result"`
	Approved  bool      `json:"approved"`
	CreatedAt time.Time `json:"created_at"`
}

type CacheEntry struct {
	Key       string    `json:"key"`
	ModelID   string    `json:"model_id"`
	Response  string    `json:"response"`
	CreatedAt time.Time `json:"created_at"`
}

type PlaygroundRun struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id"`
	ModelID   string    `json:"model_id"`
	Prompt    string    `json:"prompt"`
	Output    string    `json:"output"`
	LatencyMs int       `json:"latency_ms"`
	CostMicros int64    `json:"cost_micros"`
	CreatedAt time.Time `json:"created_at"`
}

type Memory struct {
	mu        sync.Mutex
	Providers map[string]Provider
	Models    map[string]Model
	Policies  map[string]RoutingPolicy
	Decisions []RoutingDecision
	Usage     []UsageEvent
	Budgets   map[string]Budget
	Keys      map[string]APIKey
	Cache     map[string]CacheEntry
	Runs      []PlaygroundRun
	MCPServers map[string]MCPServer
	ToolCalls []ToolInvocation
	Audit     []string
	Health    map[string]bool // providerID -> healthy (circuit breaker)
}

func NewMemory() *Memory {
	m := &Memory{
		Providers: map[string]Provider{},
		Models:    map[string]Model{},
		Policies:  map[string]RoutingPolicy{},
		Budgets:   map[string]Budget{},
		Keys:      map[string]APIKey{},
		Cache:     map[string]CacheEntry{},
		MCPServers: map[string]MCPServer{},
		Health:    map[string]bool{},
	}
	// Deterministic seed fixtures — clearly labeled synthetic.
	now := time.Now().UTC()
	m.Providers["prov-demo"] = Provider{ID: "prov-demo", Name: "local-demo", Type: "local-demo", Enabled: true, CreatedAt: now}
	m.Health["prov-demo"] = true
	m.Models["demo-echo-1"] = Model{ID: "demo-echo-1", ProviderID: "prov-demo", Name: "demo-echo-1", Capabilities: []string{"chat"}, ContextLimit: 4096, PriceIn: 0, PriceOut: 0, LatencyP50Ms: 5, Quality: 0.5}
	m.Models["demo-reverse-1"] = Model{ID: "demo-reverse-1", ProviderID: "prov-demo", Name: "demo-reverse-1", Capabilities: []string{"chat"}, ContextLimit: 4096, PriceIn: 0, PriceOut: 0, LatencyP50Ms: 8, Quality: 0.6}
	m.Models["demo-embed-1"] = Model{ID: "demo-embed-1", ProviderID: "prov-demo", Name: "demo-embed-1", Capabilities: []string{"embeddings"}, ContextLimit: 4096, LatencyP50Ms: 3, Quality: 0.4}
	m.Policies["pol-default"] = RoutingPolicy{ID: "pol-default", Name: "default", RequireCaps: []string{"chat"}, Prefer: "balanced", CreatedAt: now}
	m.Budgets["bud-default"] = Budget{ID: "bud-default", Name: "default", LimitMicros: 100000000} // $100
	return m
}

func NewID(prefix string) string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}
