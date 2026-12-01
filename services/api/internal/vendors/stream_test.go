package vendors

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStreamPreservesDeltasAndUsage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer private" {
			t.Error("missing credential")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, `data: {"choices":[{"delta":{"content":"Hello "}}]}`+"\n\n")
		w.(http.Flusher).Flush()
		fmt.Fprint(w, `data: {"choices":[{"delta":{"content":"world"}}]}`+"\n\n")
		fmt.Fprint(w, `data: {"choices":[],"usage":{"prompt_tokens":8,"completion_tokens":2}}`+"\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	var chunks []string
	result, err := StreamChat(context.Background(), server.URL, "private", "model", []ChatMessage{{Role: "user", Content: "hello"}}, func(delta string) error { chunks = append(chunks, delta); return nil })
	if err != nil || strings.Join(chunks, "") != "Hello world" || len(chunks) != 2 || result.PromptTokens != 8 || result.CompTokens != 2 {
		t.Fatalf("invalid stream: %+v %v %v", result, chunks, err)
	}
}
func TestPartialStreamFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `data: {"choices":[{"delta":{"content":"partial"}}]}`+"\n\n")
	}))
	defer server.Close()
	result, err := StreamChat(context.Background(), server.URL, "", "model", nil, func(string) error { return nil })
	if err == nil || result.Output != "partial" {
		t.Fatal("incomplete upstream must fail")
	}
}
