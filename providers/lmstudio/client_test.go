package lmstudio

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rbhujang/multi-llm/api"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		want    string // expected provider name
	}{
		{
			name:    "valid baseURL with http",
			baseURL: "http://localhost:1234",
			want:    "lmstudio",
		},
		{
			name:    "valid baseURL with https",
			baseURL: "https://api.lmstudio.com",
			want:    "lmstudio",
		},
		{
			name:    "baseURL with trailing slash",
			baseURL: "http://localhost:1234/",
			want:    "lmstudio",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := New(tt.baseURL)
			// Check that provider implements api.Provider interface
			if provider == nil {
				t.Fatal("New() returned nil provider")
			}
			// Check provider name
			if got := provider.Name(); got != tt.want {
				t.Errorf("Provider.Name() = %v, want %v", got, tt.want)
			}
			// Check that provider has required methods
			if provider.Chat() == nil {
				t.Error("Provider.Chat() returned nil")
			}
			if provider.Models() == nil {
				t.Error("Provider.Models() returned nil")
			}
			// Verify it's actually our Provider type
			if _, ok := provider.(*Provider); !ok {
				t.Error("New() did not return *Provider type")
			}
		})
	}
}

func TestProvider_Name(t *testing.T) {
	provider := New("http://localhost:1234")

	got := provider.Name()
	want := "lmstudio"

	if got != want {
		t.Errorf("Provider.Name() = %v, want %v", got, want)
	}

	// Test that Name() is consistent across multiple calls
	got2 := provider.Name()
	if got != got2 {
		t.Errorf("Provider.Name() not consistent: first call = %v, second call = %v", got, got2)
	}
}

func TestProvider_HealthCheck(t *testing.T) {
	tests := []struct {
		name          string
		responseCode  int
		responseBody  string
		expectedError bool
	}{
		{
			name:          "successful health check",
			responseCode:  http.StatusOK,
			responseBody:  `{"object": "list", "data": []}`,
			expectedError: false,
		},
		{
			name:          "server error",
			responseCode:  http.StatusInternalServerError,
			responseBody:  `{"error": "internal server error"}`,
			expectedError: true,
		},
		{
			name:          "service unavailable",
			responseCode:  http.StatusServiceUnavailable,
			responseBody:  `{"error": "service unavailable"}`,
			expectedError: true,
		},
		{
			name:          "invalid JSON response",
			responseCode:  http.StatusOK,
			responseBody:  `invalid json`,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify the request path
				if r.URL.Path != "/api/v0/models" {
					t.Errorf("Expected request to /api/v0/models, got %s", r.URL.Path)
				}

				w.WriteHeader(tt.responseCode)
				w.Write([]byte(tt.responseBody))
			}))
			defer server.Close()

			// Create provider with test server URL
			provider := New(server.URL)

			// Test health check
			err := provider.HealthCheck(context.Background())

			if tt.expectedError && err == nil {
				t.Error("Expected error but got none")
			}

			if !tt.expectedError && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}
		})
	}
}

func TestProvider_Chat(t *testing.T) {
	provider := New("http://localhost:1234")

	chatClient := provider.Chat()

	if chatClient == nil {
		t.Fatal("Provider.Chat() returned nil")
	}

	// Verify it implements api.ChatClient interface
	_, ok := chatClient.(api.ChatClient)
	if !ok {
		t.Error("Provider.Chat() does not implement api.ChatClient interface")
	}

	// Test that Chat() is consistent across multiple calls
	chatClient2 := provider.Chat()
	if chatClient != chatClient2 {
		t.Error("Provider.Chat() not consistent across multiple calls")
	}
}

func TestProvider_Models(t *testing.T) {
	provider := New("http://localhost:1234")

	modelsClient := provider.Models()

	if modelsClient == nil {
		t.Fatal("Provider.Models() returned nil")
	}

	// Verify it implements api.ModelClient interface
	_, ok := modelsClient.(api.ModelClient)
	if !ok {
		t.Error("Provider.Models() does not implement api.ModelClient interface")
	}

	// Test that Models() is consistent across multiple calls
	modelsClient2 := provider.Models()
	if modelsClient != modelsClient2 {
		t.Error("Provider.Models() not consistent across multiple calls")
	}
}
