package llm_test

import (
	"testing"

	"mychat/internal/llm"
)

func TestSingleTokenStream_FirstNext(t *testing.T) {
	s := llm.NewSingleTokenStream("hello")
	token, ok := s.Next()
	if !ok {
		t.Fatal("expected ok=true on first Next()")
	}
	if token != "hello" {
		t.Fatalf("expected %q, got %q", "hello", token)
	}
}

func TestSingleTokenStream_SecondNext(t *testing.T) {
	s := llm.NewSingleTokenStream("hello")
	s.Next()
	token, ok := s.Next()
	if ok {
		t.Fatal("expected ok=false on second Next()")
	}
	if token != "" {
		t.Fatalf("expected empty token, got %q", token)
	}
}

func TestSingleTokenStream_Err(t *testing.T) {
	s := llm.NewSingleTokenStream("hello")
	s.Next()
	s.Next()
	if err := s.Err(); err != nil {
		t.Fatalf("expected nil Err(), got %v", err)
	}
}

func TestSingleTokenStream_Close(t *testing.T) {
	s := llm.NewSingleTokenStream("hello")
	if err := s.Close(); err != nil {
		t.Fatalf("expected nil Close(), got %v", err)
	}
}

func TestSingleTokenStream_EmptyContent(t *testing.T) {
	s := llm.NewSingleTokenStream("")
	token, ok := s.Next()
	if !ok {
		t.Fatal("expected ok=true even for empty content")
	}
	if token != "" {
		t.Fatalf("expected empty token, got %q", token)
	}
	_, ok = s.Next()
	if ok {
		t.Fatal("expected ok=false on second Next()")
	}
}
