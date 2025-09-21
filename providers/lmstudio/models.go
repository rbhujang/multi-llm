package lmstudio

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/rbhujang/multi-llm/api"
)

func (p *Provider) List(ctx context.Context) (*api.ModelList, error) {
	resp, err := p.client.Get(ctx, "/api/v0/models")
	if err != nil {
		return nil, fmt.Errorf("failed to list models: %v", err)
	}

	body, err := io.ReadAll(resp.Body())
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}
	defer resp.Body().Close()

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, p.handleError(body)
	}

	var modelList api.ModelList
	if err := json.Unmarshal(body, &modelList); err != nil {
		return nil, fmt.Errorf("failed to parse models response: %w", err)
	}

	return &modelList, nil
}

func (p *Provider) Get(ctx context.Context, modelID string) (*api.Model, error) {
	path := fmt.Sprintf("/api/v0/models/%s", modelID)
	resp, err := p.client.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to get model %s: %v", modelID, err)
	}

	body, err := io.ReadAll(resp.Body())
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}
	defer resp.Body().Close()

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, p.handleError(body)
	}

	var model api.Model
	if err := json.Unmarshal(body, &model); err != nil {
		return nil, fmt.Errorf("failed to parse model response: %w", err)
	}

	return &model, nil
}
