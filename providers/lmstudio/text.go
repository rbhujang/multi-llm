package lmstudio

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/rbhujang/multi-llm/api"
)

func (p *Provider) TextCompletion(ctx context.Context, req *api.TextRequest) (*api.TextResponse, error) {
	lmReq := &lmstudioTextRequest{
		Model:       req.Model,
		Prompt:      req.Prompt,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}
	if len(req.Stop) >= 1 {
		lmReq.Stop = req.Stop[0]
	}
	if req.Stream != nil {
		lmReq.Stream = *req.Stream
	}

	bodyBytes, err := json.Marshal(lmReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}
	resp, err := p.client.Post(ctx, "/api/v0/completions", bodyBytes)
	if err != nil {
		return nil, fmt.Errorf("text completion request failed: %v", err)
	}
	body, err := io.ReadAll(resp.Body())
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}
	defer resp.Body().Close()

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, p.handleError(body)
	}

	lmResp := &lmstudioTextResponse{}
	if err := json.Unmarshal(body, lmResp); err != nil {
		return nil, fmt.Errorf("failed to parse text completion response: %w", err)
	}

	return lmResp.toStandardTextResponse(), nil
}

type lmstudioTextRequest struct {
	Model       string   `json:"model"`
	Prompt      string   `json:"prompt"`
	Temperature *float32 `json:"temperature,omitempty"`
	MaxTokens   *int     `json:"max_tokens,omitempty"`
	Stop        string   `json:"stop,omitempty"`
	Stream      bool     `json:"stream"`
}

type lmstudioTextResponse struct {
	ID        string                `json:"id"`
	Object    string                `json:"object"`
	Created   int64                 `json:"created"`
	Model     string                `json:"model"`
	Choices   []*lmstudioTextChoice `json:"choices"`
	Usage     *lmstudioUsage        `json:"usage,omitempty"`
	Stats     *lmstudioStats        `json:"stats,omitempty"`
	ModelInfo *lmstudioModelInfo    `json:"model_info,omitempty"`
	Runtime   *lmstudioRuntime      `json:"runtime,omitempty"`
}

func (lmResp *lmstudioTextResponse) toStandardTextResponse() *api.TextResponse {
	if lmResp == nil {
		return nil
	}

	resp := &api.TextResponse{
		ID:      lmResp.ID,
		Object:  lmResp.Object,
		Created: lmResp.Created,
		Model:   lmResp.Model,
	}

	if lmResp.Usage != nil {
		resp.Usage = &api.Usage{
			PromptTokens:     lmResp.Usage.PromptTokens,
			CompletionTokens: lmResp.Usage.CompletionTokens,
			TotalTokens:      lmResp.Usage.TotalTokens,
		}
	}

	textChoices := make([]*api.TextChoice, len(lmResp.Choices))
	for i, choice := range lmResp.Choices {
		textChoices[i] = &api.TextChoice{
			Text:         choice.Text,
			Index:        choice.Index,
			FinishReason: choice.FinishReason,
			Logprobs:     choice.LogProbs,
		}
	}
	resp.Choices = textChoices
	return resp
}

type lmstudioTextChoice struct {
	Text         string      `json:"text"`
	Index        int         `json:"index"`
	LogProbs     interface{} `json:"logprobs,omitempty"`
	FinishReason string      `json:"finish_reason"`
}
