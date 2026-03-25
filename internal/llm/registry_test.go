package llm_test

import (
	"errors"
	"testing"

	"mychat/internal/llm"
)

func TestRegistry_RegisterAndGet(t *testing.T) {
	r := llm.NewRegistry()
	factory := func(cfg llm.ProviderConfig) (llm.LLMClient, error) { return nil, nil }
	r.Register("test", factory)

	got, err := r.Get("test")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if got == nil {
		t.Fatal("Get returned nil factory")
	}
}

func TestRegistry_GetNotFound(t *testing.T) {
	r := llm.NewRegistry()
	_, err := r.Get("nonexistent")
	if !errors.Is(err, llm.ErrProviderNotFound) {
		t.Fatalf("expected ErrProviderNotFound, got %v", err)
	}
}

func TestRegistry_DuplicateRegister_Panics(t *testing.T) {
	r := llm.NewRegistry()
	factory := func(cfg llm.ProviderConfig) (llm.LLMClient, error) { return nil, nil }
	r.Register("dup", factory)

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on duplicate Register, got none")
		}
	}()
	r.Register("dup", factory)
}
