package api

import "context"

type ChatClient interface {
	ChatCompletion(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	TextCompletion(ctx context.Context, req *TextRequest) (*TextResponse, error)
}

type GenerationParams struct {
	Model            string   `json:"model"`
	Temperature      *float32 `json:"temperature,omitempty"`
	MaxTokens        *int     `json:"max_tokens,omitempty"`
	TopP             *float32 `json:"top_p,omitempty"`
	FrequencyPenalty *float32 `json:"frequency_penalty,omitempty"`
	PresencePenalty  *float32 `json:"presence_penalty,omitempty"`
	Stop             []string `json:"stop,omitempty"`
	Stream           *bool    `json:"stream,omitempty"`
	Seed             *int     `json:"seed,omitempty"`
}

type ChatRequest struct {
	GenerationParams
	Messages []*Message `json:"messages"`
}

type ChatResponse struct {
	ID      string        `json:"id"`
	Model   string        `json:"model"`
	Choices []*ChatChoice `json:"choices"`
	Usage   *Usage        `json:"usage,omitempty"`
}

type TextRequest struct {
	GenerationParams
	Prompt string `json:"prompt"`
}

type TextResponse struct {
	ID      string        `json:"id"`
	Object  string        `json:"object"`
	Created int64         `json:"created"`
	Model   string        `json:"model"`
	Choices []*TextChoice `json:"choices"`
	Usage   *Usage        `json:"usage,omitempty"`
}

type TextChoice struct {
	Text         string      `json:"text"`
	Index        int         `json:"index"`
	FinishReason string      `json:"finish_reason"`
	Logprobs     interface{} `json:"logprobs,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatChoice struct {
	Message      *Message `json:"message"`
	FinishReason string   `json:"finish_reason"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}
