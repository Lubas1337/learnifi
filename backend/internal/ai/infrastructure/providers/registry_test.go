package providers

import (
	"errors"
	"testing"

	"lubax.net/internal/ai/application/ports"
)

func TestRegistry_Create(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		cfg      ProviderConfig
		wantName string
		wantErr  error
	}{
		{
			name:     "registered stub provider",
			provider: "stub",
			wantName: "stub",
		},
		{
			name:     "registered openrouter provider",
			provider: "openrouter",
			cfg:      ProviderConfig{APIKey: "sk-test", BaseURL: "https://example.com"},
			wantName: "openrouter",
		},
		{
			name:     "unregistered provider",
			provider: "unknown",
			wantErr:  ErrProviderNotRegistered,
		},
		{
			name:     "openrouter without api key",
			provider: "openrouter",
			wantErr:  ErrAPIKeyRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewRegistry()

			p, err := r.Create(tt.provider, tt.cfg)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if p.Name() != tt.wantName {
				t.Errorf("Name() = %q, want %q", p.Name(), tt.wantName)
			}
		})
	}
}

func TestRegistry_RegisterCustom(t *testing.T) {
	r := NewRegistry()

	r.Register("custom", func(_ ProviderConfig) (ports.LLMProvider, error) {
		return NewStubProvider(), nil
	})

	p, err := r.Create("custom", ProviderConfig{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p == nil {
		t.Fatal("provider is nil")
	}
}

var errOverwritten = errors.New("overwritten factory")

func TestRegistry_RegisterOverwrite(t *testing.T) {
	r := NewRegistry()

	r.Register("stub", func(_ ProviderConfig) (ports.LLMProvider, error) {
		return nil, errOverwritten
	})

	_, err := r.Create("stub", ProviderConfig{})
	if !errors.Is(err, errOverwritten) {
		t.Fatalf("expected errOverwritten, got: %v", err)
	}
}
