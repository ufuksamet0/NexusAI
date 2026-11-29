package demo

import (
	"context"
	"crypto/sha256"
	"strings"
	"time"
)

// Adapter is the deterministic local demo adapter.
// Clearly distinguished from real integrations: Type == "local-demo",
// zero price, fixed behavior, no network calls.
type Adapter struct {
	LatencyMs int
}

type Result struct {
	Output        string
	PromptTokens  int
	CompTokens    int
	LatencyMs     int
}

func countTokens(s string) int {
	if s == "" {
		return 0
	}
	return len(strings.Fields(s))
}

// Embed is deterministic local-demo embedding: SHA256 → 8-dim float in [-1,1].
// Clearly synthetic; for similarity smoke tests only, not a real model.
func Embed(text string) []float64 {
	h := sha256.Sum256([]byte("nexus-demo-embed:" + text))
	out := make([]float64, 8)
	for i := 0; i < 8; i++ {
		v := float64(h[i*2])*256 + float64(h[i*2+1]) // 0..65535
		out[i] = v/32767.5 - 1.0
	}
	return out
}

// Generate is deterministic: echo for demo-echo-1, reverse-words for demo-reverse-1.
func (a Adapter) Generate(ctx context.Context, modelID string, prompt string) (Result, error) {
	start := time.Now()
	select {
	case <-ctx.Done():
		return Result{}, ctx.Err()
	case <-time.After(time.Duration(a.LatencyMs) * time.Millisecond):
	}
	var out string
	switch modelID {
	case "demo-reverse-1":
		w := strings.Fields(prompt)
		for i, j := 0, len(w)-1; i < j; i, j = i+1, j-1 {
			w[i], w[j] = w[j], w[i]
		}
		out = "demo-reverse-1: " + strings.Join(w, " ")
	default:
		out = "demo-echo-1: " + prompt
	}
	return Result{
		Output:       out,
		PromptTokens: countTokens(prompt),
		CompTokens:   countTokens(out),
		LatencyMs:    int(time.Since(start).Milliseconds()),
	}, nil
}
