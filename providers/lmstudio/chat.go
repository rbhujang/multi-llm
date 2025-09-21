package lmstudio

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/rbhujang/multi-llm/api"
)

func (p *Provider) ChatCompletion(ctx context.Context, req *api.ChatRequest) (*api.ChatResponse, error) {
	lmReq := &lmstudioChatRequest{
		Model:       req.Model,
		Messages:    req.Messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      false,
	}

	bodyBytes, err := json.Marshal(lmReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := p.client.Post(ctx, "/api/v0/chat/completions", bodyBytes)
	if err != nil {
		return nil, fmt.Errorf("chat request failed: %v", err)
	}
	body, err := io.ReadAll(resp.Body())
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}
	defer resp.Body().Close()

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, p.handleError(body)
	}

	lmResp := &lmstudioChatResponse{}
	if err := json.Unmarshal(body, lmResp); err != nil {
		return nil, fmt.Errorf("failed to parse chat response: %w", err)
	}

	return lmResp.toStandardResponse(), nil
}

type lmstudioChatRequest struct {
	Model       string         `json:"model"`
	Messages    []*api.Message `json:"messages"`
	Temperature *float32       `json:"temperature,omitempty"`
	MaxTokens   *int           `json:"max_tokens,omitempty"`
	Stream      bool           `json:"stream"`
	Stop        []string       `json:"stop,omitempty"` // Adding stop sequences
}

type lmstudioChatResponse struct {
	ID        string                `json:"id"`
	Object    string                `json:"object"`
	Created   int64                 `json:"created"`
	Model     string                `json:"model"`
	Choices   []*lmstudioChatChoice `json:"choices"`
	Usage     *lmstudioUsage        `json:"usage,omitempty"`
	Stats     *lmstudioStats        `json:"stats,omitempty"`
	ModelInfo *lmstudioModelInfo    `json:"model_info,omitempty"`
	Runtime   *lmstudioRuntime      `json:"runtime,omitempty"`
}

type lmstudioChatChoice struct {
	Index        int              `json:"index"`
	LogProbs     interface{}      `json:"logprobs,omitempty"`
	FinishReason string           `json:"finish_reason"`
	Message      *lmstudioMessage `json:"message"`
}

func (lmResp *lmstudioChatResponse) toStandardResponse() *api.ChatResponse {
	if lmResp == nil {
		return nil
	}

	resp := &api.ChatResponse{
		ID:    lmResp.ID,
		Model: lmResp.Model,
	}
	if lmResp.Usage != nil {
		resp.Usage = &api.Usage{
			PromptTokens:     lmResp.Usage.PromptTokens,
			CompletionTokens: lmResp.Usage.CompletionTokens,
			TotalTokens:      lmResp.Usage.TotalTokens,
		}
	}

	chatChoices := make([]*api.ChatChoice, len(lmResp.Choices))
	for i, choice := range lmResp.Choices {
		chatChoices[i] = &api.ChatChoice{
			FinishReason: choice.FinishReason,
			Message: &api.Message{
				Role:    choice.Message.Role,
				Content: choice.Message.Content,
			},
		}
	}
	resp.Choices = chatChoices
	return resp
}
