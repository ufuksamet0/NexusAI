package engine

import (
	"testing"

	"nexusai/api/internal/store"
)

func TestPreviewWinnerDeterministic(t *testing.T) {
	s := store.NewMemory()
	pol := s.Policies["pol-default"]
	_, w1, err := Preview(s, pol)
	if err != nil {
		t.Fatal(err)
	}
	_, w2, err := Preview(s, pol)
	if err != nil {
		t.Fatal(err)
	}
	if w1 != w2 {
		t.Fatalf("non-deterministic: %s vs %s", w1, w2)
	}
}

func TestPreviewNoEligible(t *testing.T) {
	s := store.NewMemory()
	pol := store.RoutingPolicy{ID: "x", RequireCaps: []string{"video-generation-8k"}}
	if _, _, err := Preview(s, pol); err == nil {
		t.Fatal("expected no eligible models error")
	}
}

func TestCircuitBreakerSkipsUnhealthy(t *testing.T) {
	s := store.NewMemory()
	s.Health["prov-demo"] = false
	pol := s.Policies["pol-default"]
	if _, _, err := Preview(s, pol); err == nil {
		t.Fatal("expected no eligible when provider unhealthy")
	}
	s.Health["prov-demo"] = true
	if _, _, err := Preview(s, pol); err != nil {
		t.Fatal(err)
	}
}

func TestCheapestPrefersLowerPrice(t *testing.T) {
	s := store.NewMemory()
	s.Models["expensive-1"] = store.Model{ID: "expensive-1", ProviderID: "prov-demo", Name: "expensive-1", Capabilities: []string{"chat"}, PriceOut: 50000, LatencyP50Ms: 5, Quality: 0.9}
	pol := store.RoutingPolicy{ID: "p", RequireCaps: []string{"chat"}, Prefer: "cheapest"}
	_, winner, err := Preview(s, pol)
	if err != nil {
		t.Fatal(err)
	}
	if winner == "expensive-1" {
		t.Fatal("cheapest policy chose expensive model")
	}
}
