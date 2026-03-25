package llm

// TokenStream is an iterator over tokens produced by an LLM.
// Usage pattern (mirrors bufio.Scanner):
//
//	for token, ok := stream.Next(); ok; token, ok = stream.Next() {
//	    process(token)
//	}
//	if err := stream.Err(); err != nil {
//	    // handle error
//	}
//	stream.Close()
type TokenStream interface {
	// Next returns the next token and true, or ("", false) when done.
	// After Next returns false, always check Err().
	Next() (string, bool)

	// Err returns the first error encountered during streaming.
	// Returns nil if the stream ended normally or was cancelled via context.
	Err() error

	// Close releases resources (e.g. HTTP response body).
	Close() error
}

// singleTokenStream wraps a complete response string as a one-token stream.
// Used by --no-stream mode: the provider fetches the full response and returns
// it as a stream so the controller always works with TokenStream.
type singleTokenStream struct {
	content string
	done    bool
}

// NewSingleTokenStream creates a TokenStream that yields content once then EOF.
func NewSingleTokenStream(content string) TokenStream {
	return &singleTokenStream{content: content}
}

func (s *singleTokenStream) Next() (string, bool) {
	if s.done {
		return "", false
	}
	s.done = true
	return s.content, true
}

func (s *singleTokenStream) Err() error  { return nil }
func (s *singleTokenStream) Close() error { return nil }
