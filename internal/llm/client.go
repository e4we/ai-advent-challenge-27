package llm

import "context"

// LLMClient is the interface for communicating with a language model.
// Implementations must be safe for concurrent use.
type LLMClient interface {
	// Complete sends messages to the model and returns a token stream.
	// The caller must always call stream.Close() and check stream.Err() after
	// the stream is exhausted.
	Complete(ctx context.Context, messages []Message, opts Options) (TokenStream, error)

	// ListModels returns the models available on this provider.
	ListModels(ctx context.Context) ([]ModelInfo, error)
}
