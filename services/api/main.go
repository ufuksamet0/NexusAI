package main

import (
	"log"
	"net/http"
	"nexusai/api/internal/durable"
	"os"

	"nexusai/api/internal/cache"
	"nexusai/api/internal/config"
	"nexusai/api/internal/demo"
	"nexusai/api/internal/events"
	"nexusai/api/internal/httpapi"
	"nexusai/api/internal/obs"
	"nexusai/api/internal/ratelimit"
	"nexusai/api/internal/store"
)

func main() {
	cfg := config.FromEnv()
	mem := store.NewMemory()
	// Demo embedding model (deterministic, zero price).
	mem.Models["demo-embed-1"] = store.Model{ID: "demo-embed-1", ProviderID: "prov-demo", Name: "demo-embed-1", Capabilities: []string{"embeddings"}, ContextLimit: 4096, LatencyP50Ms: 3, Quality: 0.4}
	if cfg.DatabaseURL != "" {
		if err := store.LoadFromPostgres(mem, cfg.DatabaseURL); err != nil {
			log.Fatalf("pg load failed: %v", err)
		} else {
			log.Printf("pg load ok")
			if _, ok := mem.Models["demo-embed-1"]; !ok {
				mem.Models["demo-embed-1"] = store.Model{ID: "demo-embed-1", ProviderID: "prov-demo", Name: "demo-embed-1", Capabilities: []string{"embeddings"}, ContextLimit: 4096, LatencyP50Ms: 3, Quality: 0.4}
			}
		}
	}
	s := &httpapi.Server{
		Cfg: cfg, Store: mem, Demo: demo.Adapter{LatencyMs: cfg.DemoLatencyMs},
		Cache: cache.New(cfg.RedisURL), Sem: cache.NewSemantic(), Metrics: &obs.Metrics{}, Events: &events.Bus{URL: cfg.NATSURL},
		Limiter: ratelimit.New(cfg.RateLimitRPM, 40),
	}
	log.Printf("nexusai gateway listening on %s (anon=%v db=%v redis=%v nats=%v router=%v)", cfg.Addr, cfg.AllowAnon, cfg.DatabaseURL != "", cfg.RedisURL != "", cfg.NATSURL != "", cfg.RouterURL != "")
	handler := s.Routes()
	if path := os.Getenv("STATE_PATH"); path != "" {
		fields := durable.Fields("store", s.Store)
		disk, err := durable.Open(path, fields)
		if err != nil {
			log.Fatal(err)
		}

		handler = disk.Handler(handler)
	}
	store.ConfigureFromEnv(mem)
	if err := http.ListenAndServe(cfg.Addr, handler); err != nil {
		log.Fatal(err)
	}
}
