package config

import (
	"os"
	"strconv"
)

type Config struct {
	Addr            string
	DatabaseURL     string
	RedisURL        string
	RouterURL       string
	NATSURL         string
	AllowAnon       bool
	AdminToken      string
	DemoLatencyMs   int
	RateLimitRPM    int
	DefaultBudgetUsd int64 // cents
}

func FromEnv() Config {
	return Config{
		Addr:            envOr("ADDR", ":8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		RedisURL:        os.Getenv("REDIS_URL"),
		RouterURL:       os.Getenv("ROUTER_URL"),
		NATSURL:         os.Getenv("NATS_URL"),
		AllowAnon:       envOr("ALLOW_ANON", "false") == "true",
		AdminToken:      os.Getenv("ADMIN_TOKEN"),
		DemoLatencyMs:   envInt("DEMO_LATENCY_MS", 5),
		RateLimitRPM:    envInt("RATE_LIMIT_RPM", 200),
		DefaultBudgetUsd: int64(envInt("DEFAULT_BUDGET_CENTS", 1000)),
	}
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func envInt(k string, d int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return d
}
