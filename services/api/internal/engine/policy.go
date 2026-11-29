package engine

import (
	"errors"
	"sort"

	"nexusai/api/internal/store"
)

// Score eligible models by latency, quality, price. Deterministic tie-break by model ID.
// Filters: provider enabled + healthy (circuit breaker), capability match, budget cap.

type Candidate struct {
	Model store.Model
	Score float64
}

func Preview(s *store.Memory, policy store.RoutingPolicy) ([]Candidate, string, error) {
	var out []Candidate
	for _, m := range s.Models {
		p, ok := s.Providers[m.ProviderID]
		if !ok || !p.Enabled {
			continue
		}
		if healthy, ok := s.Health[m.ProviderID]; ok && !healthy {
			continue // circuit open
		}
		if !hasCaps(m.Capabilities, policy.RequireCaps) {
			continue
		}
		if policy.MaxPriceOut > 0 && m.PriceOut > policy.MaxPriceOut {
			continue
		}
		score := scoreModel(m, policy.Prefer)
		out = append(out, Candidate{Model: m, Score: score})
	}
	if len(out) == 0 {
		return nil, "", errors.New("no eligible models")
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].Model.ID < out[j].Model.ID // deterministic tie-break
		}
		return out[i].Score > out[j].Score
	})
	winner := out[0].Model.ID
	return out, winner, nil
}

func hasCaps(have, need []string) bool {
	set := map[string]bool{}
	for _, c := range have {
		set[c] = true
	}
	for _, c := range need {
		if !set[c] {
			return false
		}
	}
	return true
}

func scoreModel(m store.Model, prefer string) float64 {
	// Normalize: quality 0..1 (higher better), latency inverted, price inverted.
	lat := 1.0 / (1.0 + float64(m.LatencyP50Ms))
	price := 1.0 / (1.0 + float64(m.PriceOut)/1000.0)
	switch prefer {
	case "cheapest":
		return price*0.7 + m.Quality*0.2 + lat*0.1
	case "fastest":
		return lat*0.7 + m.Quality*0.2 + price*0.1
	default: // balanced
		return m.Quality*0.5 + lat*0.25 + price*0.25
	}
}
