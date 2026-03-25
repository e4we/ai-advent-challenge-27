package session_test

import (
	"testing"

	"mychat/internal/llm"
	"mychat/internal/session"
)

func TestNew_WithSystemPrompt(t *testing.T) {
	s := session.New("you are helpful")
	msgs := s.Messages()
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message (system), got %d", len(msgs))
	}
	if msgs[0].Role != llm.RoleSystem {
		t.Errorf("expected RoleSystem, got %v", msgs[0].Role)
	}
	if msgs[0].Content != "you are helpful" {
		t.Errorf("expected system content, got %q", msgs[0].Content)
	}
}

func TestNew_WithoutSystemPrompt(t *testing.T) {
	s := session.New("")
	if len(s.Messages()) != 0 {
		t.Fatalf("expected empty Messages(), got %d", len(s.Messages()))
	}
}

func TestAddMessage(t *testing.T) {
	s := session.New("")
	s.AddMessage(llm.Message{Role: llm.RoleUser, Content: "hello"})
	s.AddMessage(llm.Message{Role: llm.RoleAssistant, Content: "hi"})

	msgs := s.Messages()
	if len(msgs) != 2 {
		t.Fatalf("expected 2, got %d", len(msgs))
	}
	if msgs[0].Content != "hello" || msgs[1].Content != "hi" {
		t.Errorf("unexpected order: %v", msgs)
	}
}

func TestMessages_WithSystemPrompt(t *testing.T) {
	s := session.New("sys")
	s.AddMessage(llm.Message{Role: llm.RoleUser, Content: "first"})
	s.AddMessage(llm.Message{Role: llm.RoleAssistant, Content: "second"})

	msgs := s.Messages()
	if len(msgs) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(msgs))
	}
	if msgs[0].Role != llm.RoleSystem {
		t.Errorf("first message should be system, got %v", msgs[0].Role)
	}
	if msgs[1].Content != "first" {
		t.Errorf("second should be 'first', got %q", msgs[1].Content)
	}
	if msgs[2].Content != "second" {
		t.Errorf("third should be 'second', got %q", msgs[2].Content)
	}
}

func TestClear(t *testing.T) {
	s := session.New("sys")
	s.AddMessage(llm.Message{Role: llm.RoleUser, Content: "hello"})
	s.AddMessage(llm.Message{Role: llm.RoleAssistant, Content: "hi"})
	s.Clear()

	msgs := s.Messages()
	if len(msgs) != 1 {
		t.Fatalf("expected only system message after Clear, got %d", len(msgs))
	}
	if msgs[0].Role != llm.RoleSystem {
		t.Errorf("expected system message, got %v", msgs[0].Role)
	}
}

func TestLen(t *testing.T) {
	s := session.New("sys")
	s.AddMessage(llm.Message{Role: llm.RoleUser, Content: "a"})
	s.AddMessage(llm.Message{Role: llm.RoleAssistant, Content: "b"})
	s.AddMessage(llm.Message{Role: llm.RoleUser, Content: "c"})

	if s.Len() != 3 {
		t.Errorf("expected Len()=3, got %d", s.Len())
	}
}

func TestMessages_ReturnsCopy(t *testing.T) {
	s := session.New("")
	s.AddMessage(llm.Message{Role: llm.RoleUser, Content: "original"})

	msgs := s.Messages()
	msgs[0].Content = "mutated"

	fresh := s.Messages()
	if fresh[0].Content != "original" {
		t.Errorf("internal state was mutated: got %q", fresh[0].Content)
	}
}
