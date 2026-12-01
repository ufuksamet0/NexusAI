package vendors

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func Embeddings(ctx context.Context, base, key, model string, texts []string, ollama bool) ([][]float64, error) {
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	endpoint := "/embeddings"
	if ollama {
		endpoint = "/api/embed"
		base = strings.TrimSuffix(base, "/v1")
	}
	body, _ := json.Marshal(map[string]any{"model": model, "input": texts})
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(base, "/")+endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embedding service unavailable")
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return nil, fmt.Errorf("embedding service returned HTTP %d", response.StatusCode)
	}
	var result struct {
		Embeddings [][]float64 `json:"embeddings"`
		Data       []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err = json.NewDecoder(http.MaxBytesReader(nil, response.Body, 16<<20)).Decode(&result); err != nil {
		return nil, fmt.Errorf("invalid embedding response")
	}
	vectors := result.Embeddings
	if !ollama {
		vectors = nil
		for _, item := range result.Data {
			vectors = append(vectors, item.Embedding)
		}
	}
	if len(vectors) != len(texts) {
		return nil, fmt.Errorf("embedding count mismatch")
	}
	for _, vector := range vectors {
		if len(vector) == 0 {
			return nil, fmt.Errorf("empty embedding")
		}
	}
	return vectors, nil
}
