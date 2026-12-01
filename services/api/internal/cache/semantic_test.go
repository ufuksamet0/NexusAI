package cache

import "testing"

func TestCosine(t *testing.T) {
	if got := Cosine([]float64{1, 0}, []float64{1, 0}); got != 1 {
		t.Fatalf("identical = %v", got)
	}
	if got := Cosine([]float64{1, 0}, []float64{0, 1}); got != 0 {
		t.Fatalf("orthogonal = %v", got)
	}
	if _, _, _, ok := (*Semantic)(nil).Lookup([]float64{1}); ok {
		t.Fatal("nil receiver must miss")
	}
}

func TestSemanticNearDup(t *testing.T) {
	s := NewSemantic()
	v := []float64{0.5, 0.5, 0.5, 0.5}
	s.Store("k1", "m1", "hello", v)
	if _, _, _, ok := s.Lookup([]float64{0, 0, 0, 0}); ok {
		t.Fatal("zero vector must miss")
	}
	k, m, r, ok := s.Lookup([]float64{0.5, 0.5, 0.5, 0.5})
	if !ok || k != "k1" || m != "m1" || r != "hello" {
		t.Fatalf("exact vector must hit: %v %v %v %v", k, m, r, ok)
	}
	if _, _, _, ok := s.Lookup([]float64{1, -1, 1, -1}); ok {
		t.Fatal("dissimilar must miss at 0.99 threshold")
	}
}
