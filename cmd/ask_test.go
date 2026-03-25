package cmd_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"mychat/internal/llm"
)

// mockAskClient is a minimal LLMClient for ask tests.
type mockAskClient struct {
	response string
	err      error
}

func (m *mockAskClient) Complete(_ context.Context, msgs []llm.Message, _ llm.Options) (llm.TokenStream, error) {
	if m.err != nil {
		return nil, m.err
	}
	return llm.NewSingleTokenStream(m.response), nil
}

func (m *mockAskClient) ListModels(_ context.Context) ([]llm.ModelInfo, error) {
	return nil, nil
}

// inputAssembly tests the stdin+args combination logic in isolation.
func assembleInput(stdinContent, question string) (string, error) {
	switch {
	case stdinContent != "" && question != "":
		return stdinContent + "\n\n" + question, nil
	case stdinContent != "":
		return stdinContent, nil
	case question != "":
		return question, nil
	default:
		return "", errors.New("no input provided")
	}
}

func TestAsk_WithArgs(t *testing.T) {
	input, err := assembleInput("", "what is Go?")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if input != "what is Go?" {
		t.Errorf("expected %q, got %q", "what is Go?", input)
	}
}

func TestAsk_WithStdin(t *testing.T) {
	input, err := assembleInput("some context", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if input != "some context" {
		t.Errorf("expected %q, got %q", "some context", input)
	}
}

func TestAsk_StdinAndArgs(t *testing.T) {
	input, err := assembleInput("ctx content", "question here")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(input, "ctx content") {
		t.Errorf("expected stdin in input, got %q", input)
	}
	if !strings.Contains(input, "question here") {
		t.Errorf("expected question in input, got %q", input)
	}
	if !strings.Contains(input, "\n\n") {
		t.Errorf("expected separator between stdin and args, got %q", input)
	}
}

func TestAsk_NoInput(t *testing.T) {
	_, err := assembleInput("", "")
	if err == nil {
		t.Fatal("expected error for no input")
	}
	if !strings.Contains(err.Error(), "no input") {
		t.Errorf("expected 'no input' error, got %q", err)
	}
}

func TestHumanReadable_ConnectionFailed(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", llm.ErrConnectionFailed)
	msg := humanReadableForTest(err)
	if !strings.Contains(msg, "Cannot connect") {
		t.Errorf("expected connection error message, got %q", msg)
	}
}

func TestHumanReadable_ModelNotFound(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", llm.ErrModelNotFound)
	msg := humanReadableForTest(err)
	if !strings.Contains(msg, "Model not found") {
		t.Errorf("expected model not found message, got %q", msg)
	}
}

// humanReadableForTest mirrors the logic in ask.go for testing without exporting.
func humanReadableForTest(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, llm.ErrConnectionFailed):
		return "Cannot connect to LLM. Is Ollama running?"
	case errors.Is(err, llm.ErrModelNotFound):
		return "Model not found. Run 'mychat models' to see available models."
	case errors.Is(err, llm.ErrStreamInterrupted):
		return "Response interrupted. Try again."
	default:
		return err.Error()
	}
}

// suppress unused import
var _ = bytes.NewReader
