package providers

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"time"

	"lubax.net/internal/ai/domain/entities"
)

var (
	ErrUnauthorized       = errors.New("llm: unauthorized")
	ErrRateLimitExceeded  = errors.New("llm: rate limit exceeded")
	ErrInsufficientCredit = errors.New("llm: insufficient credits")
	ErrEmptyChoices       = errors.New("llm: empty choices in response")
	ErrAPIKeyRequired     = errors.New("AI_API_KEY is required for this provider")
	ErrUnexpectedStatus   = errors.New("llm: unexpected HTTP status")
)

// OpenAICompatConfig содержит конфигурацию OpenAI-совместимого провайдера.
type OpenAICompatConfig struct {
	Name         string
	APIKey       string
	BaseURL      string
	Headers      map[string]string
	Capabilities entities.Capabilities
	RequestHook  func(body map[string]any)
}

// OpenAICompatProvider реализует LLM провайдер для любого OpenAI-совместимого API.
type OpenAICompatProvider struct {
	client       *http.Client
	streamClient *http.Client
	config       OpenAICompatConfig
}

// NewOpenAICompatProvider создаёт провайдер для OpenAI-совместимого API.
func NewOpenAICompatProvider(cfg OpenAICompatConfig) *OpenAICompatProvider {
	return &OpenAICompatProvider{
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
		streamClient: &http.Client{},
		config:       cfg,
	}
}

// --- Request types ---

type oaiRequest struct {
	Model       string          `json:"model"`
	Messages    []oaiReqMsg     `json:"messages"`
	MaxTokens   *int            `json:"max_tokens,omitempty"`
	Temperature *float64        `json:"temperature,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
	Modalities  []string        `json:"modalities,omitempty"`
	ImageConfig *oaiImageConfig `json:"image_config,omitempty"`
}

type oaiReqMsg struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type oaiContentPart struct {
	Type     string     `json:"type"`
	Text     string     `json:"text,omitempty"`
	ImageURL *oaiImgURL `json:"image_url,omitempty"`
}

type oaiImgURL struct {
	URL string `json:"url"`
}

type oaiImageConfig struct {
	AspectRatio string `json:"aspect_ratio,omitempty"`
	ImageSize   string `json:"image_size,omitempty"`
}

// --- Response types ---

type oaiResponse struct {
	ID      string      `json:"id"`
	Model   string      `json:"model"`
	Choices []oaiChoice `json:"choices"`
	Usage   oaiUsage    `json:"usage"`
	Error   *oaiError   `json:"error,omitempty"`
}

type oaiChoice struct {
	Message oaiRespMsg `json:"message"`
}

type oaiRespMsg struct {
	Role    string         `json:"role"`
	Content string         `json:"content"`
	Images  []oaiImageData `json:"images,omitempty"`
}

type oaiUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type oaiError struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

type oaiImageData struct {
	Type     string    `json:"type"`
	ImageURL oaiImgURL `json:"image_url"`
}

// --- Streaming types ---

type oaiStreamChunk struct {
	ID      string            `json:"id"`
	Model   string            `json:"model"`
	Choices []oaiStreamChoice `json:"choices"`
	Usage   *oaiUsage         `json:"usage,omitempty"`
}

type oaiStreamChoice struct {
	Delta        oaiDelta `json:"delta"`
	FinishReason *string  `json:"finish_reason"`
}

type oaiDelta struct {
	Role    string         `json:"role,omitempty"`
	Content string         `json:"content,omitempty"`
	Images  []oaiImageData `json:"images,omitempty"`
}

// --- Methods ---

// Complete отправляет запрос к OpenAI-совместимому API.
func (p *OpenAICompatProvider) Complete(ctx context.Context, params entities.CompletionParams) (entities.CompletionResult, error) {
	body, err := p.marshalRequest(params, false)
	if err != nil {
		return entities.CompletionResult{}, err
	}

	req, err := p.newHTTPRequest(ctx, body)
	if err != nil {
		return entities.CompletionResult{}, err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return entities.CompletionResult{}, fmt.Errorf("send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return entities.CompletionResult{}, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return entities.CompletionResult{}, mapHTTPError(resp.StatusCode, respBody)
	}

	var oaiResp oaiResponse
	if err := json.Unmarshal(respBody, &oaiResp); err != nil {
		return entities.CompletionResult{}, fmt.Errorf("unmarshal response: %w", err)
	}

	if oaiResp.Error != nil {
		return entities.CompletionResult{}, fmt.Errorf("%w: %s", ErrUnauthorized, oaiResp.Error.Message)
	}

	if len(oaiResp.Choices) == 0 {
		return entities.CompletionResult{}, ErrEmptyChoices
	}

	choice := oaiResp.Choices[0]

	return entities.CompletionResult{
		ID: oaiResp.ID,
		Message: entities.Message{
			Role:    entities.Role(choice.Message.Role),
			Content: choice.Message.Content,
			Images:  mapImageData(choice.Message.Images),
		},
		Model: oaiResp.Model,
		Usage: entities.Usage{
			PromptTokens:     oaiResp.Usage.PromptTokens,
			CompletionTokens: oaiResp.Usage.CompletionTokens,
			TotalTokens:      oaiResp.Usage.TotalTokens,
		},
	}, nil
}

// CompleteStream отправляет streaming-запрос к OpenAI-совместимому API.
func (p *OpenAICompatProvider) CompleteStream(ctx context.Context, params entities.CompletionParams, onChunk func(entities.StreamChunk) error) error {
	body, err := p.marshalRequest(params, true)
	if err != nil {
		return err
	}

	req, err := p.newHTTPRequest(ctx, body)
	if err != nil {
		return err
	}

	resp, err := p.streamClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return mapHTTPError(resp.StatusCode, respBody)
	}

	return readSSEStream(resp.Body, onChunk)
}

// Name возвращает имя провайдера.
func (p *OpenAICompatProvider) Name() string {
	return p.config.Name
}

// Capabilities возвращает возможности провайдера.
func (p *OpenAICompatProvider) Capabilities() entities.Capabilities {
	return p.config.Capabilities
}

// --- Helpers ---

func (p *OpenAICompatProvider) buildRequest(params entities.CompletionParams, stream bool) oaiRequest {
	r := oaiRequest{
		Model:       params.Model,
		Messages:    buildMessages(params.Messages),
		MaxTokens:   params.MaxTokens,
		Temperature: params.Temperature,
		Stream:      stream,
		Modalities:  params.Modalities,
	}
	if params.ImageConfig != nil {
		r.ImageConfig = &oaiImageConfig{
			AspectRatio: params.ImageConfig.AspectRatio,
			ImageSize:   params.ImageConfig.ImageSize,
		}
	}
	return r
}

func (p *OpenAICompatProvider) marshalRequest(params entities.CompletionParams, stream bool) ([]byte, error) {
	req := p.buildRequest(params, stream)

	if len(params.Extra) == 0 && p.config.RequestHook == nil {
		body, err := json.Marshal(req)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		return body, nil
	}

	raw, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	var m map[string]any
	if unmarshalErr := json.Unmarshal(raw, &m); unmarshalErr != nil {
		return nil, fmt.Errorf("unmarshal to map: %w", unmarshalErr)
	}

	maps.Copy(m, params.Extra)

	if p.config.RequestHook != nil {
		p.config.RequestHook(m)
	}

	body, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("marshal merged request: %w", err)
	}

	return body, nil
}

func buildMessages(messages []entities.Message) []oaiReqMsg {
	msgs := make([]oaiReqMsg, len(messages))
	for i, m := range messages {
		msgs[i] = oaiReqMsg{Role: string(m.Role)}
		if m.HasParts() {
			msgs[i].Content = buildContentParts(m.Parts)
		} else {
			msgs[i].Content = m.Content
		}
	}
	return msgs
}

func buildContentParts(parts []entities.ContentPart) []oaiContentPart {
	result := make([]oaiContentPart, len(parts))
	for i, p := range parts {
		result[i] = oaiContentPart{Type: string(p.Type), Text: p.Text}
		if p.ImageURL != nil {
			result[i].ImageURL = &oaiImgURL{URL: p.ImageURL.URL}
		}
	}
	return result
}

func (p *OpenAICompatProvider) newHTTPRequest(ctx context.Context, body []byte) (*http.Request, error) {
	url := p.config.BaseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	for k, v := range p.config.Headers {
		req.Header.Set(k, v)
	}
	return req, nil
}

func mapImageData(imgs []oaiImageData) []entities.ImageData {
	if len(imgs) == 0 {
		return nil
	}
	result := make([]entities.ImageData, len(imgs))
	for i, img := range imgs {
		result[i] = entities.ImageData{
			Type:     entities.ContentTypeImageURL,
			ImageURL: entities.ImageURL{URL: img.ImageURL.URL},
		}
	}
	return result
}

func readSSEStream(body io.Reader, onChunk func(entities.StreamChunk) error) error {
	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		line := scanner.Text()

		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}

		data, ok := strings.CutPrefix(line, "data: ")
		if !ok {
			continue
		}

		if data == "[DONE]" {
			break
		}

		sc, err := parseStreamChunk(data)
		if err != nil {
			continue
		}

		if err := onChunk(sc); err != nil {
			return fmt.Errorf("onChunk callback: %w", err)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read stream: %w", err)
	}

	return nil
}

func parseStreamChunk(data string) (entities.StreamChunk, error) {
	var chunk oaiStreamChunk
	if err := json.Unmarshal([]byte(data), &chunk); err != nil {
		return entities.StreamChunk{}, fmt.Errorf("unmarshal chunk: %w", err)
	}

	sc := entities.StreamChunk{
		ID:    chunk.ID,
		Model: chunk.Model,
	}

	if len(chunk.Choices) > 0 {
		choice := chunk.Choices[0]
		sc.Delta = entities.Delta{
			Role:    entities.Role(choice.Delta.Role),
			Content: choice.Delta.Content,
			Images:  mapImageData(choice.Delta.Images),
		}
		if choice.FinishReason != nil {
			sc.FinishReason = *choice.FinishReason
		}
	}

	if chunk.Usage != nil {
		sc.Usage = &entities.Usage{
			PromptTokens:     chunk.Usage.PromptTokens,
			CompletionTokens: chunk.Usage.CompletionTokens,
			TotalTokens:      chunk.Usage.TotalTokens,
		}
	}

	return sc, nil
}

func mapHTTPError(status int, body []byte) error {
	var errResp struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	msg := string(body)
	if json.Unmarshal(body, &errResp) == nil && errResp.Error.Message != "" {
		msg = errResp.Error.Message
	}

	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("%w: %s", ErrUnauthorized, msg)
	case http.StatusTooManyRequests:
		return fmt.Errorf("%w: %s", ErrRateLimitExceeded, msg)
	case http.StatusPaymentRequired:
		return fmt.Errorf("%w: %s", ErrInsufficientCredit, msg)
	default:
		return fmt.Errorf("%w %d: %s", ErrUnexpectedStatus, status, msg)
	}
}
