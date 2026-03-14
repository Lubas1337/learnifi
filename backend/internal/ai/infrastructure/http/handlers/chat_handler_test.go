package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"lubax.net/internal/ai/application/commands"
	"lubax.net/internal/ai/domain/entities"
	"lubax.net/pkg/httputil"
)

var errProviderFailed = errors.New("provider failed")

type mockProvider struct {
	result entities.CompletionResult
	err    error
}

func (m *mockProvider) Complete(_ context.Context, _ entities.CompletionParams) (entities.CompletionResult, error) {
	return m.result, m.err
}

func (m *mockProvider) CompleteStream(_ context.Context, _ entities.CompletionParams, _ func(entities.StreamChunk) error) error {
	return nil
}

func (m *mockProvider) Name() string { return "mock" }

func (m *mockProvider) Capabilities() entities.Capabilities {
	return entities.Capabilities{TextCompletion: true}
}

func newTestHandler(provider *mockProvider) *ChatHandler {
	logger := slog.Default()
	sendMsg := commands.NewSendMessageHandler(provider, logger)
	streamMsg := commands.NewStreamMessageHandler(provider, logger)
	return NewChatHandler(sendMsg, streamMsg, Defaults{
		Model:       "test-model",
		MaxTokens:   1024,
		Temperature: 0.7,
	})
}

func TestChatHandler_CreateCompletion(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		provider   *mockProvider
		wantStatus int
		wantOK     bool
	}{
		{
			name: "successful request",
			body: `{"messages":[{"role":"user","content":"hello"}]}`,
			provider: &mockProvider{
				result: entities.CompletionResult{
					ID:    "test-id",
					Model: "test-model",
					Message: entities.Message{
						Role:    entities.RoleAssistant,
						Content: "hi there",
					},
				},
			},
			wantStatus: http.StatusOK,
			wantOK:     true,
		},
		{
			name:       "empty body",
			body:       `{}`,
			provider:   &mockProvider{},
			wantStatus: http.StatusBadRequest,
			wantOK:     false,
		},
		{
			name:       "invalid json",
			body:       `{invalid}`,
			provider:   &mockProvider{},
			wantStatus: http.StatusBadRequest,
			wantOK:     false,
		},
		{
			name:       "empty message content",
			body:       `{"messages":[{"role":"user","content":""}]}`,
			provider:   &mockProvider{},
			wantStatus: http.StatusBadRequest,
			wantOK:     false,
		},
		{
			name:       "invalid role",
			body:       `{"messages":[{"role":"invalid","content":"hello"}]}`,
			provider:   &mockProvider{},
			wantStatus: http.StatusBadRequest,
			wantOK:     false,
		},
		{
			name: "provider error",
			body: `{"messages":[{"role":"user","content":"hello"}]}`,
			provider: &mockProvider{
				err: errProviderFailed,
			},
			wantStatus: http.StatusBadGateway,
			wantOK:     false,
		},
		{
			name: "multimodal content",
			body: `{"messages":[{"role":"user","content":[{"type":"text","text":"describe"},{"type":"image_url","image_url":{"url":"https://example.com/img.png"}}]}],"modalities":["image","text"]}`,
			provider: &mockProvider{
				result: entities.CompletionResult{
					ID:    "test-id",
					Model: "test-model",
					Message: entities.Message{
						Role:    entities.RoleAssistant,
						Content: "I see an image",
					},
				},
			},
			wantStatus: http.StatusOK,
			wantOK:     true,
		},
		{
			name: "image generation request",
			body: `{"messages":[{"role":"user","content":"draw a cat"}],"modalities":["image","text"],"image_config":{"aspect_ratio":"16:9"}}`,
			provider: &mockProvider{
				result: entities.CompletionResult{
					ID:    "test-id",
					Model: "test-model",
					Message: entities.Message{
						Role:    entities.RoleAssistant,
						Content: "Here is your image",
						Images: []entities.ImageData{
							{
								Type:     entities.ContentTypeImageURL,
								ImageURL: entities.ImageURL{URL: "data:image/png;base64,abc123"},
							},
						},
					},
				},
			},
			wantStatus: http.StatusOK,
			wantOK:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestHandler(tt.provider)

			req := httptest.NewRequestWithContext(
				context.Background(),
				http.MethodPost,
				"/api/v1/chat/completions",
				bytes.NewBufferString(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.CreateCompletion(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d, body: %s", w.Code, tt.wantStatus, w.Body.String())
			}

			var resp httputil.Response
			if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if resp.Success != tt.wantOK {
				t.Errorf("success = %v, want %v", resp.Success, tt.wantOK)
			}
		})
	}
}

func TestChatHandler_DefaultsApplied(t *testing.T) {
	var capturedParams entities.CompletionParams
	provider := &capturingProvider{
		result: entities.CompletionResult{
			ID:    "test",
			Model: "test-model",
			Message: entities.Message{
				Role:    entities.RoleAssistant,
				Content: "ok",
			},
		},
		capture: func(p entities.CompletionParams) {
			capturedParams = p
		},
	}

	logger := slog.Default()
	sendMsg := commands.NewSendMessageHandler(provider, logger)
	streamMsg := commands.NewStreamMessageHandler(provider, logger)
	handler := NewChatHandler(sendMsg, streamMsg, Defaults{
		Model:       "default-model",
		MaxTokens:   2048,
		Temperature: 0.5,
	})

	body := `{"messages":[{"role":"user","content":"hello"}]}`
	req := httptest.NewRequestWithContext(
		context.Background(),
		http.MethodPost,
		"/api/v1/chat/completions",
		bytes.NewBufferString(body),
	)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateCompletion(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if capturedParams.Model != "default-model" {
		t.Errorf("model = %s, want default-model", capturedParams.Model)
	}
	if capturedParams.MaxTokens == nil || *capturedParams.MaxTokens != 2048 {
		t.Error("expected default max_tokens=2048")
	}
	if capturedParams.Temperature == nil || *capturedParams.Temperature != 0.5 {
		t.Error("expected default temperature=0.5")
	}
}

func TestChatHandler_MultimodalParsing(t *testing.T) {
	var capturedParams entities.CompletionParams
	provider := &capturingProvider{
		result: entities.CompletionResult{
			ID:    "test",
			Model: "test-model",
			Message: entities.Message{
				Role:    entities.RoleAssistant,
				Content: "ok",
			},
		},
		capture: func(p entities.CompletionParams) {
			capturedParams = p
		},
	}

	logger := slog.Default()
	sendMsg := commands.NewSendMessageHandler(provider, logger)
	streamMsg := commands.NewStreamMessageHandler(provider, logger)
	handler := NewChatHandler(sendMsg, streamMsg, Defaults{
		Model:       "test-model",
		MaxTokens:   1024,
		Temperature: 0.7,
	})

	body := `{
		"messages":[{"role":"user","content":[{"type":"text","text":"edit this"},{"type":"image_url","image_url":{"url":"https://example.com/img.png"}}]}],
		"modalities":["image"],
		"image_config":{"aspect_ratio":"1:1","image_size":"2K"}
	}`
	req := httptest.NewRequestWithContext(
		context.Background(),
		http.MethodPost,
		"/api/v1/chat/completions",
		bytes.NewBufferString(body),
	)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateCompletion(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	if len(capturedParams.Messages) == 0 {
		t.Fatal("expected at least 1 message")
	}
	if len(capturedParams.Messages[0].Parts) != 2 {
		t.Fatalf("expected 2 content parts, got %d", len(capturedParams.Messages[0].Parts))
	}

	if len(capturedParams.Modalities) != 1 || capturedParams.Modalities[0] != "image" {
		t.Errorf("modalities = %v, want [image]", capturedParams.Modalities)
	}

	if capturedParams.ImageConfig == nil {
		t.Fatal("expected image_config to be set")
	}
	if capturedParams.ImageConfig.AspectRatio != "1:1" {
		t.Errorf("aspect_ratio = %s, want 1:1", capturedParams.ImageConfig.AspectRatio)
	}
	if capturedParams.ImageConfig.ImageSize != "2K" {
		t.Errorf("image_size = %s, want 2K", capturedParams.ImageConfig.ImageSize)
	}
}

type capturingProvider struct {
	result  entities.CompletionResult
	capture func(entities.CompletionParams)
}

func (p *capturingProvider) Complete(_ context.Context, params entities.CompletionParams) (entities.CompletionResult, error) {
	if p.capture != nil {
		p.capture(params)
	}
	return p.result, nil
}

func (p *capturingProvider) CompleteStream(_ context.Context, _ entities.CompletionParams, _ func(entities.StreamChunk) error) error {
	return nil
}

func (p *capturingProvider) Name() string { return "capturing" }

func (p *capturingProvider) Capabilities() entities.Capabilities {
	return entities.Capabilities{TextCompletion: true}
}
