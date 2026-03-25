package controller_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"mychat/internal/controller"
	"mychat/internal/llm"
	"mychat/internal/session"
)

func newCommandController(t *testing.T, uiMock *mockChatUI, model string) *controller.ChatController {
	t.Helper()
	return controller.New(controller.Config{
		Client:  &mockLLMClient{},
		UI:      uiMock,
		Session: session.New(""),
		Options: llm.Options{Model: model},
	}, io.Discard)
}

func TestCommand_Quit(t *testing.T) {
	uiMock := newMockUI("/quit")
	c := newCommandController(t, uiMock, "llama3")

	if err := c.Run(testBackground()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	// Run should exit without error
}

func TestCommand_Exit(t *testing.T) {
	uiMock := newMockUI("/exit")
	c := newCommandController(t, uiMock, "llama3")

	if err := c.Run(testBackground()); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

func TestCommand_Clear(t *testing.T) {
	sess := session.New("")
	sess.AddMessage(llm.Message{Role: llm.RoleUser, Content: "previous"})

	uiMock := newMockUI("/clear")
	c := controller.New(controller.Config{
		Client:  &mockLLMClient{},
		UI:      uiMock,
		Session: sess,
		Options: llm.Options{},
	}, io.Discard)

	c.Run(testBackground()) //nolint:errcheck

	if sess.Len() != 0 {
		t.Errorf("expected session cleared, got %d messages", sess.Len())
	}
	if len(uiMock.systemMsgs) == 0 || !strings.Contains(uiMock.systemMsgs[0], "cleared") {
		t.Errorf("expected 'cleared' message, got %v", uiMock.systemMsgs)
	}
}

func TestCommand_Model(t *testing.T) {
	uiMock := newMockUI("/model")
	c := newCommandController(t, uiMock, "llama3")

	c.Run(testBackground()) //nolint:errcheck

	if len(uiMock.systemMsgs) == 0 || !strings.Contains(uiMock.systemMsgs[0], "llama3") {
		t.Errorf("expected model name in output, got %v", uiMock.systemMsgs)
	}
}

func TestCommand_Help(t *testing.T) {
	uiMock := newMockUI("/help")
	c := newCommandController(t, uiMock, "llama3")

	c.Run(testBackground()) //nolint:errcheck

	if len(uiMock.systemMsgs) == 0 {
		t.Fatal("expected help text in systemMsgs")
	}
	help := uiMock.systemMsgs[0]
	for _, cmd := range []string{"/quit", "/clear", "/model", "/help"} {
		if !strings.Contains(help, cmd) {
			t.Errorf("help text missing %q", cmd)
		}
	}
}

func TestCommand_Unknown(t *testing.T) {
	uiMock := newMockUI("/foo")
	c := newCommandController(t, uiMock, "llama3")

	c.Run(testBackground()) //nolint:errcheck

	if len(uiMock.systemMsgs) == 0 || !strings.Contains(uiMock.systemMsgs[0], "Unknown command") {
		t.Errorf("expected unknown command message, got %v", uiMock.systemMsgs)
	}
}

func testBackground() context.Context {
	return context.Background()
}
