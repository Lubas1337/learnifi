package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"lubax.net/internal/ai/application/commands"
	"lubax.net/internal/ai/domain/entities"
	"lubax.net/pkg/httputil"
)

var errInvalidContentFormat = errors.New("invalid content format")

// Defaults содержит значения по умолчанию для параметров completion.
type Defaults struct {
	Model       string
	MaxTokens   int
	Temperature float64
}

// ChatHandler обрабатывает HTTP запросы к AI.
type ChatHandler struct {
	sendMessage   *commands.SendMessageHandler
	streamMessage *commands.StreamMessageHandler
	defaults      Defaults
}

// NewChatHandler создаёт новый chat handler.
func NewChatHandler(sendMessage *commands.SendMessageHandler, streamMessage *commands.StreamMessageHandler, defaults Defaults) *ChatHandler {
	return &ChatHandler{
		sendMessage:   sendMessage,
		streamMessage: streamMessage,
		defaults:      defaults,
	}
}

// --- Request types ---

type completionRequest struct {
	Messages    []requestMessage      `json:"messages"`
	Model       string                `json:"model,omitempty"`
	MaxTokens   *int                  `json:"max_tokens,omitempty"`
	Temperature *float64              `json:"temperature,omitempty"`
	Stream      *bool                 `json:"stream,omitempty"`
	Modalities  []string              `json:"modalities,omitempty"`
	ImageConfig *entities.ImageConfig `json:"image_config,omitempty"`
}

type requestMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

// CreateCompletion обрабатывает POST /api/v1/chat/completions.
func (h *ChatHandler) CreateCompletion(w http.ResponseWriter, r *http.Request) {
	var req completionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.Messages) == 0 {
		httputil.Error(w, http.StatusBadRequest, "messages are required")
		return
	}

	messages, err := parseMessages(req.Messages)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if errMsg := validateMessages(messages); errMsg != "" {
		httputil.Error(w, http.StatusBadRequest, errMsg)
		return
	}

	params := h.buildParams(req, messages)

	if req.Stream != nil && *req.Stream {
		h.createStreamingCompletion(w, r, params)
		return
	}

	result, err := h.sendMessage.Handle(r.Context(), params)
	if err != nil {
		httputil.Error(w, http.StatusBadGateway, err.Error())
		return
	}

	httputil.JSON(w, http.StatusOK, result)
}

func validateMessages(messages []entities.Message) string {
	for _, msg := range messages {
		if !msg.HasParts() && msg.Content == "" {
			return "message content cannot be empty"
		}
		if msg.Role != entities.RoleSystem && msg.Role != entities.RoleUser && msg.Role != entities.RoleAssistant {
			return "invalid role: " + string(msg.Role)
		}
	}
	return ""
}

func (h *ChatHandler) buildParams(req completionRequest, messages []entities.Message) entities.CompletionParams {
	params := entities.CompletionParams{
		Messages:    messages,
		Model:       req.Model,
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
		Modalities:  req.Modalities,
		ImageConfig: req.ImageConfig,
	}

	if params.Model == "" {
		params.Model = h.defaults.Model
	}
	if params.MaxTokens == nil {
		params.MaxTokens = &h.defaults.MaxTokens
	}
	if params.Temperature == nil {
		params.Temperature = &h.defaults.Temperature
	}
	return params
}

func parseMessages(raw []requestMessage) ([]entities.Message, error) {
	messages := make([]entities.Message, len(raw))
	for i, rm := range raw {
		msg := entities.Message{
			Role: entities.Role(rm.Role),
		}

		var content string
		if err := json.Unmarshal(rm.Content, &content); err == nil {
			msg.Content = content
			messages[i] = msg
			continue
		}

		var parts []entities.ContentPart
		if err := json.Unmarshal(rm.Content, &parts); err == nil {
			msg.Parts = parts
			for _, p := range parts {
				if p.Type == entities.ContentTypeText && p.Text != "" {
					msg.Content = p.Text
					break
				}
			}
			messages[i] = msg
			continue
		}

		return nil, fmt.Errorf("%w in message %d", errInvalidContentFormat, i)
	}
	return messages, nil
}

// --- SSE types ---

type sseChunk struct {
	ID      string      `json:"id"`
	Object  string      `json:"object"`
	Model   string      `json:"model"`
	Choices []sseChoice `json:"choices"`
	Usage   *sseUsage   `json:"usage,omitempty"`
}

type sseChoice struct {
	Index        int      `json:"index"`
	Delta        sseDelta `json:"delta"`
	FinishReason *string  `json:"finish_reason"`
}

type sseDelta struct {
	Role    string               `json:"role,omitempty"`
	Content string               `json:"content,omitempty"`
	Images  []entities.ImageData `json:"images,omitempty"`
}

type sseUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

func (h *ChatHandler) createStreamingCompletion(w http.ResponseWriter, r *http.Request, params entities.CompletionParams) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		httputil.Error(w, http.StatusInternalServerError, "streaming not supported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	err := h.streamMessage.Handle(r.Context(), params, func(chunk entities.StreamChunk) error {
		sc := sseChunk{
			ID:     chunk.ID,
			Object: "chat.completion.chunk",
			Model:  chunk.Model,
			Choices: []sseChoice{
				{
					Index: 0,
					Delta: sseDelta{
						Role:    string(chunk.Delta.Role),
						Content: chunk.Delta.Content,
						Images:  chunk.Delta.Images,
					},
				},
			},
		}

		if chunk.FinishReason != "" {
			sc.Choices[0].FinishReason = &chunk.FinishReason
		}

		if chunk.Usage != nil {
			sc.Usage = &sseUsage{
				PromptTokens:     chunk.Usage.PromptTokens,
				CompletionTokens: chunk.Usage.CompletionTokens,
				TotalTokens:      chunk.Usage.TotalTokens,
			}
		}

		data, err := json.Marshal(sc)
		if err != nil {
			return fmt.Errorf("marshal chunk: %w", err)
		}

		if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
			return fmt.Errorf("write chunk: %w", err)
		}
		flusher.Flush()

		return nil
	})

	if err != nil {
		return
	}

	_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")
	flusher.Flush()
}
