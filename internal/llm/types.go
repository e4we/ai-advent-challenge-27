package llm

import "time"

// Role represents the role of a message participant.
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleSystem    Role = "system"
)

// Message is a single chat message.
type Message struct {
	Role    Role
	Content string
}

// Options controls LLM generation parameters.
// Stream defaults to false (zero value); set to true for streaming.
type Options struct {
	Model       string
	Temperature float64
	MaxTokens   int
	Stream      bool
}

// ModelInfo describes an available model.
type ModelInfo struct {
	Name       string
	ModifiedAt time.Time
	Size       int64
}

// ProviderConfig holds configuration for a provider.
// MVP fields for Ollama; APIKey and Extra will be added for OpenAI/Anthropic.
type ProviderConfig struct {
	BaseURL      string
	DefaultModel string
}
