package ollama_test

import (
	"errors"
	"testing"

	"mychat/internal/llm"
	"mychat/internal/llm/provider/ollama"
)

func TestStream_InvalidJSON(t *testing.T) {
	srv := newStreamServer(t, "not-valid-json\n")
	client, _ := ollama.New(llm.ProviderConfig{BaseURL: srv.URL})
	stream, err := client.Complete(testCtx(t), nil, llm.Options{Stream: true})
	if err != nil {
		t.Fatalf("unexpected error from Complete: %v", err)
	}
	defer stream.Close()

	_, ok := stream.Next()
	if ok {
		t.Fatal("expected ok=false for invalid JSON")
	}
	if !errors.Is(stream.Err(), llm.ErrStreamInterrupted) {
		t.Fatalf("expected ErrStreamInterrupted, got %v", stream.Err())
	}
}

func TestStream_EmptyBody(t *testing.T) {
	srv := newStreamServer(t, "")
	client, _ := ollama.New(llm.ProviderConfig{BaseURL: srv.URL})
	stream, err := client.Complete(testCtx(t), nil, llm.Options{Stream: true})
	if err != nil {
		t.Fatalf("unexpected error from Complete: %v", err)
	}
	defer stream.Close()

	_, ok := stream.Next()
	if ok {
		t.Fatal("expected ok=false for empty body")
	}
	if !errors.Is(stream.Err(), llm.ErrStreamInterrupted) {
		t.Fatalf("expected ErrStreamInterrupted, got %v", stream.Err())
	}
}

func TestStream_Close(t *testing.T) {
	// Verify Close does not panic and can be called on an exhausted stream
	srv := newStreamServer(t, `{"message":{"content":"hi"},"done":false}`+"\n"+
		`{"done":true}`+"\n")
	client, _ := ollama.New(llm.ProviderConfig{BaseURL: srv.URL})
	stream, err := client.Complete(testCtx(t), nil, llm.Options{Stream: true})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	for {
		_, ok := stream.Next()
		if !ok {
			break
		}
	}
	if err := stream.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}
