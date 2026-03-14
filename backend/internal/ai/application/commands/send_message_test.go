package commands

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"lubax.net/internal/ai/domain/entities"
)

var errProviderFailed = errors.New("provider failed")

type mockProvider struct {
	result entities.CompletionResult
	err    error
	name   string
}

func (m *mockProvider) Complete(_ context.Context, _ entities.CompletionParams) (entities.CompletionResult, error) {
	return m.result, m.err
}

func (m *mockProvider) CompleteStream(_ context.Context, _ entities.CompletionParams, _ func(entities.StreamChunk) error) error {
	return nil
}

func (m *mockProvider) Name() string { return m.name }

func (m *mockProvider) Capabilities() entities.Capabilities {
	return entities.Capabilities{TextCompletion: true}
}

func TestSendMessageHandler_Handle(t *testing.T) {
	tests := []struct {
		name      string
		provider  *mockProvider
		params    entities.CompletionParams
		wantErr   bool
		wantModel string
	}{
		{
			name: "successful completion",
			provider: &mockProvider{
				name: "test",
				result: entities.CompletionResult{
					ID:    "test-id",
					Model: "test-model",
					Message: entities.Message{
						Role:    entities.RoleAssistant,
						Content: "hello",
					},
					Usage: entities.Usage{
						PromptTokens:     10,
						CompletionTokens: 5,
						TotalTokens:      15,
					},
				},
			},
			params: entities.CompletionParams{
				Messages: []entities.Message{{Role: entities.RoleUser, Content: "hi"}},
				Model:    "test-model",
			},
			wantErr:   false,
			wantModel: "test-model",
		},
		{
			name: "provider error",
			provider: &mockProvider{
				name: "test",
				err:  errProviderFailed,
			},
			params: entities.CompletionParams{
				Messages: []entities.Message{{Role: entities.RoleUser, Content: "hi"}},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := slog.Default()
			handler := NewSendMessageHandler(tt.provider, logger)

			result, err := handler.Handle(context.Background(), tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("err = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && result.Model != tt.wantModel {
				t.Errorf("model = %s, want %s", result.Model, tt.wantModel)
			}
		})
	}
}
