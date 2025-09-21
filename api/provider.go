package api

import "context"

type Provider interface {
	Name() string
	Chat() ChatClient
	Models() ModelClient
	HealthCheck(ctx context.Context) error
}

type ProviderConfig struct {
	BaseURL    string
	APIKey     string
	Timeout    int
	MaxRetries int

	Custom map[string]interface{}
}
