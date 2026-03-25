package ollama_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newStreamServer creates a test HTTP server that returns rawBody as a streaming response.
func newStreamServer(t *testing.T, rawBody string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Write([]byte(rawBody)) //nolint:errcheck
	}))
}

func testCtx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return ctx
}
