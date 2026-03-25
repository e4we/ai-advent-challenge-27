package controller_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"mychat/internal/controller"
	"mychat/internal/llm"
	"mychat/internal/session"
)

func newController(t *testing.T, client llm.LLMClient, ui *mockChatUI, opts llm.Options) *controller.ChatController {
	t.Helper()
	return controller.New(controller.Config{
		Client:  client,
		UI:      ui,
		Session: session.New(""),
		Options: opts,
	}, io.Discard)
}

func TestRun_NormalConversation(t *testing.T) {
	stream1 := newMockStream("Hello", " there")
	stream2 := newMockStream("Hi")
	callCount := 0
	client := &mockLLMClient{}

	uiMock := newMockUI("first question", "second question")
	sess := session.New("")
	c := controller.New(controller.Config{
		Client:  client,
		UI:      uiMock,
		Session: sess,
		Options: llm.Options{Stream: true},
	}, io.Discard)

	client.stream = nil
	// Override Complete per call
	_ = callCount
	_ = stream1
	_ = stream2

	// Use a simpler approach: single stream that has enough tokens
	client.stream = newMockStream("response1", "response2")
	if err := c.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if uiMock.flushCount != 2 {
		t.Errorf("expected Flush called 2 times, got %d", uiMock.flushCount)
	}
	if sess.Len() != 4 { // 2 user + 2 assistant
		t.Errorf("expected 4 messages in session, got %d", sess.Len())
	}
}

func TestRun_EmptyInput(t *testing.T) {
	client := &mockLLMClient{stream: newMockStream("ok")}
	uiMock := newMockUI("", "hello")
	sess := session.New("")
	c := controller.New(controller.Config{
		Client:  client,
		UI:      uiMock,
		Session: sess,
		Options: llm.Options{Stream: true},
	}, io.Discard)

	if err := c.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	// Only one real request (empty input skipped)
	if sess.Len() != 2 {
		t.Errorf("expected 2 messages (1 user + 1 assistant), got %d", sess.Len())
	}
}

func TestRun_EOF(t *testing.T) {
	client := &mockLLMClient{}
	uiMock := newMockUI() // immediately EOF
	c := newController(t, client, uiMock, llm.Options{})

	if err := c.Run(context.Background()); err != nil {
		t.Fatalf("expected nil on EOF, got %v", err)
	}
}

func TestRunOnce(t *testing.T) {
	client := &mockLLMClient{stream: newMockStream("world")}
	uiMock := newMockUI()
	c := newController(t, client, uiMock, llm.Options{Stream: true})

	if err := c.RunOnce(context.Background(), "hello"); err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	if len(uiMock.tokens) != 1 || uiMock.tokens[0] != "world" {
		t.Errorf("expected token 'world', got %v", uiMock.tokens)
	}
	if uiMock.flushCount != 1 {
		t.Errorf("expected Flush called once, got %d", uiMock.flushCount)
	}
}

func TestRun_ConnectionError(t *testing.T) {
	client := &mockLLMClient{err: llm.ErrConnectionFailed}
	uiMock := newMockUI("hello")
	c := newController(t, client, uiMock, llm.Options{})

	if err := c.Run(context.Background()); err != nil {
		t.Fatalf("Run should not return error on LLM error: %v", err)
	}
	if len(uiMock.systemMsgs) == 0 {
		t.Fatal("expected WriteSystem to be called")
	}
	if !strings.Contains(uiMock.systemMsgs[0], "Cannot connect") {
		t.Errorf("expected connection error message, got %q", uiMock.systemMsgs[0])
	}
}

func TestRun_ModelNotFound(t *testing.T) {
	client := &mockLLMClient{err: llm.ErrModelNotFound}
	uiMock := newMockUI("hello")
	c := newController(t, client, uiMock, llm.Options{})

	c.Run(context.Background()) //nolint:errcheck
	if len(uiMock.systemMsgs) == 0 || !strings.Contains(uiMock.systemMsgs[0], "Model not found") {
		t.Errorf("expected model not found message, got %v", uiMock.systemMsgs)
	}
}

func TestRun_StreamError(t *testing.T) {
	stream := newMockStream() // no tokens
	stream.err = llm.ErrStreamInterrupted
	client := &mockLLMClient{stream: stream}
	uiMock := newMockUI("hello")
	c := newController(t, client, uiMock, llm.Options{})

	c.Run(context.Background()) //nolint:errcheck
	if len(uiMock.systemMsgs) == 0 || !strings.Contains(uiMock.systemMsgs[0], "interrupted") {
		t.Errorf("expected stream interrupted message, got %v", uiMock.systemMsgs)
	}
}

func TestRun_ContextCancelled(t *testing.T) {
	client := &mockLLMClient{stream: newMockStream()}
	uiMock := newMockUI("hello")
	c := newController(t, client, uiMock, llm.Options{})

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	if err := c.Run(ctx); err != nil {
		t.Fatalf("expected nil on cancelled context, got %v", err)
	}
}

func TestRunOnce_Error(t *testing.T) {
	client := &mockLLMClient{err: errors.New("some error")}
	uiMock := newMockUI()
	c := newController(t, client, uiMock, llm.Options{})

	err := c.RunOnce(context.Background(), "hello")
	if err == nil {
		t.Fatal("expected error from RunOnce")
	}
}
