package ollama

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"mychat/internal/llm"
)

// OllamaStream reads tokens from an Ollama NDJSON streaming response.
type OllamaStream struct {
	resp    *http.Response
	scanner *bufio.Scanner
	err     error
	done    bool
}

func newOllamaStream(resp *http.Response) *OllamaStream {
	return &OllamaStream{
		resp:    resp,
		scanner: bufio.NewScanner(resp.Body),
	}
}

// Next returns the next token from the stream.
// Returns ("", false) on completion or error; check Err() afterwards.
func (s *OllamaStream) Next() (string, bool) {
	if s.done {
		return "", false
	}

	if !s.scanner.Scan() {
		if scanErr := s.scanner.Err(); scanErr != nil {
			s.err = fmt.Errorf("reading stream: %w", llm.ErrStreamInterrupted)
		} else {
			// Unexpected EOF before "done:true" chunk
			s.err = fmt.Errorf("stream ended unexpectedly: %w", llm.ErrStreamInterrupted)
		}
		s.done = true
		return "", false
	}

	line := s.scanner.Text()
	if line == "" {
		// Skip blank lines
		return s.Next()
	}

	var chunk chatResponseChunk
	if err := json.Unmarshal([]byte(line), &chunk); err != nil {
		s.err = fmt.Errorf("parsing stream: %w", llm.ErrStreamInterrupted)
		s.done = true
		return "", false
	}

	if chunk.Error != "" {
		if strings.Contains(strings.ToLower(chunk.Error), "not found") {
			s.err = fmt.Errorf("%s: %w", chunk.Error, llm.ErrModelNotFound)
		} else {
			s.err = fmt.Errorf("%s: %w", chunk.Error, llm.ErrStreamInterrupted)
		}
		s.done = true
		return "", false
	}

	if chunk.Done {
		s.done = true
		return "", false
	}

	return chunk.Message.Content, true
}

// Err returns the first error encountered during streaming.
func (s *OllamaStream) Err() error { return s.err }

// Close releases the HTTP response body.
func (s *OllamaStream) Close() error { return s.resp.Body.Close() }
