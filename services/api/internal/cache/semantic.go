package cache

import (
	"math"
	"sync"
)

// Semantic is a labeled near-dup cache: cosine similarity over embedding
// vectors (deterministic demo.Embed by default; real vendor vectors when
// the embedding provider is configured). Threshold default 0.99 — only
// near-duplicates hit. Not a paraphrase engine: hash vectors carry no
// paraphrase semantics (documented in STATUS/capability matrix).
type entry struct {
	key      string
	modelID  string
	response string
	vector   []float64
}

type Semantic struct {
	mu        sync.RWMutex
	entries   []entry
	Threshold float64
	Max       int
}

func NewSemantic() *Semantic {
	return &Semantic{Threshold: 0.99, Max: 512}
}

func Cosine(a, b []float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func (s *Semantic) Store(key, modelID, response string, vector []float64) {
	if s == nil || len(vector) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := append([]float64(nil), vector...)
	s.entries = append(s.entries, entry{key, modelID, response, cp})
	if len(s.entries) > s.Max {
		s.entries = s.entries[len(s.entries)-s.Max:]
	}
}

func (s *Semantic) Lookup(vector []float64) (key, modelID, response string, ok bool) {
	if s == nil || len(vector) == 0 {
		return "", "", "", false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	best := -1.0
	bi := -1
	for i, e := range s.entries {
		if sim := Cosine(vector, e.vector); sim > best {
			best, bi = sim, i
		}
	}
	if bi >= 0 && best >= s.Threshold {
		e := s.entries[bi]
		return e.key, e.modelID, e.response, true
	}
	return "", "", "", false
}
