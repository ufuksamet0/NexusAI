package vendors

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// OpenAI-compatible chat completion via HTTP. Used for type=openai-compatible
// providers with credential from env (never logged). Timeouts map to 503 with
// fallback advice; 401/429/5xx preserve upstream semantics (no silent emulation).

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model     string        `json:"model"`
	Messages  []ChatMessage `json:"messages"`
	Stream    bool          `json:"stream"`
	MaxTokens int           `json:"max_tokens"`
}

type ChatResponse struct {
	Output       string
	PromptTokens int
	CompTokens   int
	UpstreamCode int
}

func PostChat(ctx context.Context, baseURL, apiKey, model string, msgs []ChatMessage, timeout time.Duration) (ChatResponse, error) {
	if baseURL == "" {
		return ChatResponse{}, fmt.Errorf("missing base_url")
	}
	baseURL = strings.TrimRight(baseURL, "/")
	body, _ := json.Marshal(ChatRequest{Model: model, Messages: msgs, MaxTokens: 2048})
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return ChatResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("upstream timeout/unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 {
		return ChatResponse{UpstreamCode: 401}, fmt.Errorf("upstream unauthorized")
	}
	if resp.StatusCode == 429 {
		return ChatResponse{UpstreamCode: 429}, fmt.Errorf("upstream rate limited")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ChatResponse{UpstreamCode: resp.StatusCode}, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 2<<20)).Decode(&out); err != nil {
		_ = bufio.NewReader(nil)
		return ChatResponse{}, fmt.Errorf("bad upstream body")
	}
	if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return ChatResponse{}, fmt.Errorf("empty upstream choices")
	}
	return ChatResponse{Output: out.Choices[0].Message.Content, PromptTokens: out.Usage.PromptTokens, CompTokens: out.Usage.CompletionTokens, UpstreamCode: 200}, nil
}
