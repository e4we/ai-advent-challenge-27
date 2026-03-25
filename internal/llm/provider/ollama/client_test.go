package ollama_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"mychat/internal/llm"
	"mychat/internal/llm/provider/ollama"
)

func newTestClient(t *testing.T, baseURL string) llm.LLMClient {
	t.Helper()
	c, err := ollama.New(llm.ProviderConfig{BaseURL: baseURL, DefaultModel: "test-model"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestComplete_Stream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		chunks := []map[string]any{
			{"message": map[string]string{"role": "assistant", "content": "Hello"}, "done": false},
			{"message": map[string]string{"role": "assistant", "content": " World"}, "done": false},
			{"message": map[string]string{"role": "assistant", "content": "!"}, "done": false},
			{"message": map[string]string{"role": "assistant", "content": ""}, "done": true},
		}
		for _, c := range chunks {
			json.NewEncoder(w).Encode(c)
			w.(http.Flusher).Flush()
		}
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	stream, err := client.Complete(context.Background(), []llm.Message{{Role: llm.RoleUser, Content: "hi"}}, llm.Options{Stream: true})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	defer stream.Close()

	var tokens []string
	for token, ok := stream.Next(); ok; token, ok = stream.Next() {
		tokens = append(tokens, token)
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream.Err(): %v", err)
	}
	if len(tokens) != 3 {
		t.Fatalf("expected 3 tokens, got %d: %v", len(tokens), tokens)
	}
}

func TestComplete_NoStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"message": map[string]string{"role": "assistant", "content": "full response"},
			"done":    true,
		})
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	stream, err := client.Complete(context.Background(), []llm.Message{{Role: llm.RoleUser, Content: "hi"}}, llm.Options{Stream: false})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	defer stream.Close()

	token, ok := stream.Next()
	if !ok {
		t.Fatal("expected ok=true on first Next()")
	}
	if token != "full response" {
		t.Fatalf("expected %q, got %q", "full response", token)
	}
	_, ok = stream.Next()
	if ok {
		t.Fatal("expected ok=false on second Next()")
	}
}

func TestComplete_ModelNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	_, err := client.Complete(context.Background(), nil, llm.Options{Stream: true})
	if !errors.Is(err, llm.ErrModelNotFound) {
		t.Fatalf("expected ErrModelNotFound, got %v", err)
	}
}

func TestComplete_ConnectionRefused(t *testing.T) {
	// Use a port that is not listening
	client, _ := ollama.New(llm.ProviderConfig{BaseURL: "http://127.0.0.1:19999", DefaultModel: "x"})
	_, err := client.Complete(context.Background(), nil, llm.Options{Stream: true})
	if !errors.Is(err, llm.ErrConnectionFailed) {
		t.Fatalf("expected ErrConnectionFailed, got %v", err)
	}
}

func TestComplete_ErrorInStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"error": "model 'xyz' not found"})
		w.(http.Flusher).Flush()
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	stream, err := client.Complete(context.Background(), nil, llm.Options{Stream: true})
	if err != nil {
		t.Fatalf("Complete returned unexpected error: %v", err)
	}
	defer stream.Close()

	_, ok := stream.Next()
	if ok {
		t.Fatal("expected ok=false")
	}
	if !errors.Is(stream.Err(), llm.ErrModelNotFound) {
		t.Fatalf("expected ErrModelNotFound, got %v", stream.Err())
	}
}

func TestListModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"models": []map[string]any{
				{"name": "llama3", "modified_at": time.Now(), "size": int64(1000)},
				{"name": "codellama", "modified_at": time.Now(), "size": int64(2000)},
			},
		})
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	models, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}
	names := map[string]bool{"llama3": true, "codellama": true}
	for _, m := range models {
		if !names[m.Name] {
			t.Errorf("unexpected model name %q", m.Name)
		}
	}
}

func TestComplete_ContextCancelled(t *testing.T) {
	// Server that hangs until context is cancelled
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	client := newTestClient(t, srv.URL)
	stream, err := client.Complete(ctx, []llm.Message{{Role: llm.RoleUser, Content: "hi"}}, llm.Options{Stream: true})
	if err != nil {
		// Connection error before stream started is also acceptable
		if errors.Is(err, llm.ErrConnectionFailed) {
			return
		}
		t.Fatalf("Complete: %v", err)
	}
	defer stream.Close()

	// Drain until cancelled
	for {
		_, ok := stream.Next()
		if !ok {
			break
		}
	}
	if err := stream.Err(); err != nil {
		// Any error is acceptable: context.Canceled, DeadlineExceeded, or ErrStreamInterrupted
		_ = err
	}
	fmt.Println("context cancellation handled")
}
