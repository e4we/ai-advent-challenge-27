package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"mychat/internal/llm"
)

// OllamaClient communicates with a local Ollama instance.
// It implements llm.LLMClient and can be used as an llm.Factory.
type OllamaClient struct {
	httpClient   *http.Client
	baseURL      string
	defaultModel string
}

// New constructs an OllamaClient from a ProviderConfig.
// It satisfies the llm.Factory signature.
func New(cfg llm.ProviderConfig) (llm.LLMClient, error) {
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("ollama: BaseURL is required")
	}

	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: 5 * time.Second,
		}).DialContext,
	}

	return &OllamaClient{
		httpClient:   &http.Client{Transport: transport},
		baseURL:      strings.TrimRight(cfg.BaseURL, "/"),
		defaultModel: cfg.DefaultModel,
	}, nil
}

// Complete sends messages to Ollama and returns a token stream.
// When opts.Stream is false the full response is wrapped in a singleTokenStream.
func (c *OllamaClient) Complete(ctx context.Context, messages []llm.Message, opts llm.Options) (llm.TokenStream, error) {
	model := opts.Model
	if model == "" {
		model = c.defaultModel
	}

	msgs := make([]chatMessage, len(messages))
	for i, m := range messages {
		msgs[i] = chatMessage{Role: string(m.Role), Content: m.Content}
	}

	req := chatRequest{
		Model:    model,
		Messages: msgs,
		Stream:   opts.Stream,
		Options: chatOptions{
			Temperature: opts.Temperature,
			NumPredict:  opts.MaxTokens,
		},
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("ollama: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ollama: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if isConnectionRefused(err) {
			return nil, fmt.Errorf("cannot reach Ollama at %s: %w", c.baseURL, llm.ErrConnectionFailed)
		}
		return nil, fmt.Errorf("ollama: %w", llm.ErrConnectionFailed)
	}

	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, fmt.Errorf("model %q not found: %w", model, llm.ErrModelNotFound)
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		msg, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}

	if !opts.Stream {
		defer resp.Body.Close()
		var chunk chatResponseChunk
		if err := json.NewDecoder(resp.Body).Decode(&chunk); err != nil {
			return nil, fmt.Errorf("ollama: decode response: %w", llm.ErrStreamInterrupted)
		}
		if chunk.Error != "" {
			if strings.Contains(strings.ToLower(chunk.Error), "not found") {
				return nil, fmt.Errorf("%s: %w", chunk.Error, llm.ErrModelNotFound)
			}
			return nil, fmt.Errorf("ollama: %s", chunk.Error)
		}
		return llm.NewSingleTokenStream(chunk.Message.Content), nil
	}

	return newOllamaStream(resp), nil
}

// ListModels returns all models available on the Ollama instance.
func (c *OllamaClient) ListModels(ctx context.Context) ([]llm.ModelInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/tags", nil)
	if err != nil {
		return nil, fmt.Errorf("ollama: create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if isConnectionRefused(err) {
			return nil, fmt.Errorf("cannot reach Ollama at %s: %w", c.baseURL, llm.ErrConnectionFailed)
		}
		return nil, fmt.Errorf("ollama: %w", llm.ErrConnectionFailed)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}

	var mr modelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&mr); err != nil {
		return nil, fmt.Errorf("ollama: decode models: %w", err)
	}

	models := make([]llm.ModelInfo, len(mr.Models))
	for i, m := range mr.Models {
		models[i] = llm.ModelInfo{
			Name:       m.Name,
			ModifiedAt: m.ModifiedAt,
			Size:       m.Size,
		}
	}
	return models, nil
}

// isConnectionRefused reports whether err represents a refused TCP connection.
func isConnectionRefused(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "connection refused") ||
		strings.Contains(err.Error(), "dial tcp") ||
		strings.Contains(err.Error(), "no connection could be made")
}
