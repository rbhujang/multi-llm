package lmstudio

import (
	"context"
	"net/http"

	"github.com/rbhujang/multi-llm/api"
	"github.com/rbhujang/reqwest"
)

const (
	ProviderName = "lmstudio"
)

type Provider struct {
	client  reqwest.Client
	baseURL string
}

func New(baseURL string) api.Provider {
	jsonContentTypeMiddleware := func(req *http.Request) error {
		req.Header.Add("Content-Type", "application/json")
		return nil
	}
	return &Provider{
		baseURL: baseURL,
		client: reqwest.NewClientBuilder().
			WithBaseURL(baseURL).
			WithMiddleware(jsonContentTypeMiddleware).
			WithRetries().
			Build(),
	}
}

func (p *Provider) Name() string {
	return ProviderName
}

func (p *Provider) HealthCheck(ctx context.Context) error {
	_, err := p.List(ctx)
	return err
}

func (p *Provider) Chat() api.ChatClient {
	return p
}

func (p *Provider) Models() api.ModelClient {
	return p
}
