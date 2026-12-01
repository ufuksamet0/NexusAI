package store

import (
	"os"
	"strings"
	"time"
)

// ConfigureFromEnv registers the user's provider without persisting its credential.
func ConfigureFromEnv(m *Memory) {
	if os.Getenv("AI_MODE") != "provider" {
		return
	}
	base, model := os.Getenv("AI_BASE_URL"), os.Getenv("AI_MODEL")
	if base == "" || model == "" {
		return
	}
	if strings.Contains(model, " ") {
		model = strings.ReplaceAll(strings.ToLower(model), " ", "-")
	}
	m.Providers["configured"] = Provider{ID: "configured", Name: "Configured AI provider", Type: "openai-compatible", Enabled: true, BaseURL: base, CreatedAt: time.Now().UTC()}
	m.Models[model] = Model{ID: model, Name: model, ProviderID: "configured", Capabilities: []string{"chat"}, ContextLimit: 8192, Quality: 1, LatencyP50Ms: 1000}
	m.Health["configured"] = true
	for id, provider := range m.Providers {
		if provider.Type == "local-demo" {
			provider.Enabled = false
			m.Providers[id] = provider
		}
	}
	local := os.Getenv("OLLAMA_URL")
	if local == "" {
		local = "http://127.0.0.1:11434"
	}
	embedding := os.Getenv("EMBEDDING_MODEL")
	if embedding == "" {
		embedding = "bge-m3"
	}
	m.Providers["local-embeddings"] = Provider{ID: "local-embeddings", Name: "Local embeddings", Type: "ollama", Enabled: true, BaseURL: local, CreatedAt: time.Now().UTC()}
	m.Models[embedding] = Model{ID: embedding, Name: embedding, ProviderID: "local-embeddings", Capabilities: []string{"embeddings"}, ContextLimit: 8192, Quality: 1}
	m.Health["local-embeddings"] = true
}
