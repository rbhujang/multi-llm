package api

import (
	"context"
	"fmt"
)

type ModelClient interface {
	List(ctx context.Context) (*ModelList, error)
	Get(ctx context.Context, modelID string) (*Model, error)
}

type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created,omitempty"`
	OwnedBy string `json:"owned_by,omitempty"`

	Type             string `json:"type,omitempty"`
	Architecture     string `json:"arch,omitempty"`
	State            string `json:"state,omitempty"`
	MaxContextLength int    `json:"max_context_length,omitempty"`
	Quantization     string `json:"quantization,omitempty"`
}

func (m *Model) String() string {
	if m == nil {
		return "Model: <nil>"
	}

	return fmt.Sprintf("Model: %s [%s] (type=%s, arch=%s, context=%d, quant=%s)",
		m.ID,
		m.State,
		m.Type,
		m.Architecture,
		m.MaxContextLength,
		m.Quantization,
	)
}

type ModelList struct {
	Object string   `json:"object"`
	Data   []*Model `json:"data"`
}

// In api/types.go, add this method to ModelList

func (ml *ModelList) String() string {
	if ml == nil || len(ml.Data) == 0 {
		return "No models available"
	}

	var result string
	result = fmt.Sprintf("Models (%d):\n", len(ml.Data))
	for i, model := range ml.Data {
		result += fmt.Sprintf("  %d. %s [%s] - %s\n",
			i+1,
			model.ID,
			model.State,
			model.Type,
		)
	}
	return result
}
