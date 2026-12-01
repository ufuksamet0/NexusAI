package vendors

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// StreamChat forwards actual upstream content as it arrives. A partial stream is
// never concatenated with another model's response after an upstream failure.
func StreamChat(ctx context.Context, baseURL, key, model string, messages []ChatMessage, delta func(string) error) (ChatResponse, error) {
	payload := map[string]any{"model": model, "messages": messages, "stream": true, "max_tokens": 2048, "stream_options": map[string]bool{"include_usage": true}}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(baseURL, "/")+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return ChatResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("upstream unavailable")
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return ChatResponse{UpstreamCode: response.StatusCode}, fmt.Errorf("upstream status %d", response.StatusCode)
	}
	scanner := bufio.NewScanner(io.LimitReader(response.Body, 8<<20))
	scanner.Buffer(make([]byte, 4096), 2<<20)
	result := ChatResponse{UpstreamCode: 200}
	var text strings.Builder
	finished := false
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			finished = true
			break
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
			Usage struct {
				Prompt     int `json:"prompt_tokens"`
				Completion int `json:"completion_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			return result, fmt.Errorf("invalid upstream stream")
		}
		if chunk.Usage.Prompt > 0 {
			result.PromptTokens = chunk.Usage.Prompt
		}
		if chunk.Usage.Completion > 0 {
			result.CompTokens = chunk.Usage.Completion
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				text.WriteString(choice.Delta.Content)
				if err := delta(choice.Delta.Content); err != nil {
					return result, err
				}
			}
		}
	}
	result.Output = text.String()
	if err := scanner.Err(); err != nil {
		return result, fmt.Errorf("upstream stream interrupted")
	}
	if text.Len() == 0 {
		return result, fmt.Errorf("upstream returned no text")
	}
	if !finished {
		return result, fmt.Errorf("upstream stream ended before completion")
	}
	return result, nil
}
