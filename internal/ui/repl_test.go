package ui_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"mychat/internal/ui"
)

func TestReadInput_ReturnsLine(t *testing.T) {
	in := strings.NewReader("hello\n")
	var out, errOut bytes.Buffer
	r := ui.NewSimpleREPL(in, &out, &errOut, "> ")

	line, err := r.ReadInput()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if line != "hello" {
		t.Errorf("expected %q, got %q", "hello", line)
	}
}

func TestReadInput_EOF(t *testing.T) {
	in := strings.NewReader("")
	var out, errOut bytes.Buffer
	r := ui.NewSimpleREPL(in, &out, &errOut, "> ")

	_, err := r.ReadInput()
	if err != io.EOF {
		t.Fatalf("expected io.EOF, got %v", err)
	}
}

func TestReadInput_EmptyLine(t *testing.T) {
	in := strings.NewReader("\n")
	var out, errOut bytes.Buffer
	r := ui.NewSimpleREPL(in, &out, &errOut, "> ")

	line, err := r.ReadInput()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if line != "" {
		t.Errorf("expected empty string, got %q", line)
	}
}

func TestWriteToken(t *testing.T) {
	in := strings.NewReader("")
	var out, errOut bytes.Buffer
	r := ui.NewSimpleREPL(in, &out, &errOut, "> ")

	r.WriteToken("hello")
	if !strings.Contains(out.String(), "hello") {
		t.Errorf("expected stdout to contain 'hello', got %q", out.String())
	}
}

func TestFlush(t *testing.T) {
	in := strings.NewReader("")
	var out, errOut bytes.Buffer
	r := ui.NewSimpleREPL(in, &out, &errOut, "> ")

	r.Flush()
	if !strings.Contains(out.String(), "\n\n") {
		t.Errorf("expected stdout to contain double newline after Flush, got %q", out.String())
	}
}

func TestWriteSystem(t *testing.T) {
	in := strings.NewReader("")
	var out, errOut bytes.Buffer
	r := ui.NewSimpleREPL(in, &out, &errOut, "> ")

	r.WriteSystem("something went wrong")
	if !strings.Contains(errOut.String(), "[system]") {
		t.Errorf("expected stderr to contain '[system]', got %q", errOut.String())
	}
	if !strings.Contains(errOut.String(), "something went wrong") {
		t.Errorf("expected stderr to contain message, got %q", errOut.String())
	}
}

func TestPrompt_InStderr(t *testing.T) {
	in := strings.NewReader("input\n")
	var out, errOut bytes.Buffer
	r := ui.NewSimpleREPL(in, &out, &errOut, "[test] > ")

	r.ReadInput()
	if !strings.Contains(errOut.String(), "[test] > ") {
		t.Errorf("expected prompt in stderr, got %q", errOut.String())
	}
	if strings.Contains(out.String(), "[test] > ") {
		t.Errorf("prompt should not appear in stdout, got %q", out.String())
	}
}
