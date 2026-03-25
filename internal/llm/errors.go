package llm

import "errors"

// Sentinel errors for LLM operations.
// Use errors.Is() to check wrapped errors from providers.
var (
	// ErrConnectionFailed is returned when the provider cannot be reached.
	ErrConnectionFailed = errors.New("llm: connection failed")

	// ErrModelNotFound is returned when the requested model does not exist.
	ErrModelNotFound = errors.New("llm: model not found")

	// ErrStreamInterrupted is returned when a streaming response is cut short
	// due to a network error or invalid data.
	ErrStreamInterrupted = errors.New("llm: stream interrupted")

	// ErrProviderNotFound is returned by ProviderRegistry when the requested
	// provider name has not been registered.
	ErrProviderNotFound = errors.New("llm: provider not found")
)
