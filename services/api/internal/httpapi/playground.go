package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"nexusai/api/internal/store"
	"time"
)

type capturedChat struct {
	header http.Header
	code   int
	body   bytes.Buffer
}

func (c *capturedChat) Header() http.Header    { return c.header }
func (c *capturedChat) WriteHeader(status int) { c.code = status }
func (c *capturedChat) Write(data []byte) (int, error) {
	if c.code == 0 {
		c.code = 200
	}
	return c.body.Write(data)
}
func (s *Server) handlePlaygroundRun(w http.ResponseWriter, r *http.Request) {
	cid := corrID(r)
	var input struct {
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input) != nil || input.Prompt == "" {
		writeProblem(w, cid, 400, "Bad Request", "prompt required")
		return
	}
	payload, _ := json.Marshal(map[string]any{"model": input.Model, "messages": []chatMsg{{Role: "user", Content: input.Prompt}}})
	request := r.Clone(r.Context())
	request.Body = io.NopCloser(bytes.NewReader(payload))
	captured := &capturedChat{header: make(http.Header)}
	start := time.Now()
	s.handleChat(captured, request)
	if captured.code >= 400 {
		for key, values := range captured.header {
			w.Header()[key] = values
		}
		w.WriteHeader(captured.code)
		w.Write(captured.body.Bytes())
		return
	}
	var completion struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(captured.body.Bytes(), &completion) != nil || len(completion.Choices) == 0 {
		writeProblem(w, cid, 502, "Invalid Completion", "Chat did not return a valid result")
		return
	}
	run := store.PlaygroundRun{ID: store.NewID("run"), SessionID: "sess-default", ModelID: completion.Model, Prompt: input.Prompt, Output: completion.Choices[0].Message.Content, LatencyMs: int(time.Since(start).Milliseconds()), CreatedAt: time.Now().UTC()}
	s.Store.Runs = append(s.Store.Runs, run)
	writeJSON(w, 201, run, cid)
}
