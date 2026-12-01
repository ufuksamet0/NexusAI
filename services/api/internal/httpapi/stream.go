package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"nexusai/api/internal/store"
	"nexusai/api/internal/vendors"
	"time"
)

func (s *Server) streamVendor(w http.ResponseWriter, r *http.Request, cid string, provider store.Provider, model store.Model, messages []chatMsg, reserved int64, policyID string) {
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	started := false
	send := func(data any) error {
		if !started {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("X-Request-ID", cid)
			started = true
		}
		raw, _ := json.Marshal(data)
		if _, err := fmt.Fprintf(w, "data: %s\n\n", raw); err != nil {
			return err
		}
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
		return nil
	}
	converted := make([]vendors.ChatMessage, len(messages))
	for i, message := range messages {
		converted[i] = vendors.ChatMessage{Role: message.Role, Content: message.Content}
	}
	result, err := vendors.StreamChat(ctx, provider.BaseURL, vendorKeyFor(provider.ID), model.Name, converted, func(text string) error {
		return send(map[string]any{"id": "chatcmpl-" + cid, "object": "chat.completion.chunk", "model": model.ID, "choices": []any{map[string]any{"index": 0, "delta": map[string]string{"content": text}, "finish_reason": nil}}})
	})
	actual := (int64(result.PromptTokens)*model.PriceIn + int64(result.CompTokens)*model.PriceOut) / 1000
	s.Store.Reconcile("bud-default", reserved, actual)
	if result.PromptTokens > 0 || result.CompTokens > 0 {
		s.Store.RecordUsage(store.UsageEvent{ID: store.NewID("use"), ModelID: model.ID, PromptTok: result.PromptTokens, CompTok: result.CompTokens, CostMicros: actual, CreatedAt: time.Now().UTC()})
	}
	if err != nil {
		if !started {
			writeProblem(w, cid, 502, "Upstream Error", "Provider stream unavailable")
		} else {
			_ = send(map[string]any{"error": map[string]string{"message": "Provider stream interrupted; partial response was not cached"}})
		}
		return
	}
	s.Store.RecordDecision(store.RoutingDecision{ID: store.NewID("dec"), PolicyID: policyID, ModelID: model.ID, Reason: "upstream-stream", CreatedAt: time.Now().UTC()})
	_ = send(map[string]any{"id": "chatcmpl-" + cid, "object": "chat.completion.chunk", "model": model.ID, "choices": []any{map[string]any{"index": 0, "delta": map[string]string{}, "finish_reason": "stop"}}, "usage": map[string]any{"prompt_tokens": result.PromptTokens, "completion_tokens": result.CompTokens, "reported": result.PromptTokens > 0 || result.CompTokens > 0}})
	fmt.Fprint(w, "data: [DONE]\n\n")
}
