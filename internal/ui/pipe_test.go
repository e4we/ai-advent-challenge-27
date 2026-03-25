package ui_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"mychat/internal/ui"
)

func TestPipeReadInput_ReadsAll(t *testing.T) {
	in := strings.NewReader("line1\nline2\n")
	var out, errOut bytes.Buffer
	p := ui.NewPipeUI(in, &out, &errOut)

	got, err := p.ReadInput()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "line1\nline2\n" {
		t.Errorf("expected full content, got %q", got)
	}
}

func TestPipeReadInput_SecondCall_EOF(t *testing.T) {
	in := strings.NewReader("some content")
	var out, errOut bytes.Buffer
	p := ui.NewPipeUI(in, &out, &errOut)

	p.ReadInput()
	_, err := p.ReadInput()
	if err != io.EOF {
		t.Fatalf("expected io.EOF on second call, got %v", err)
	}
}

func TestPipeReadInput_EmptyStdin(t *testing.T) {
	in := strings.NewReader("")
	var out, errOut bytes.Buffer
	p := ui.NewPipeUI(in, &out, &errOut)

	_, err := p.ReadInput()
	if err != io.EOF {
		t.Fatalf("expected io.EOF for empty stdin, got %v", err)
	}
}

func TestPipeWriteToken(t *testing.T) {
	in := strings.NewReader("")
	var out, errOut bytes.Buffer
	p := ui.NewPipeUI(in, &out, &errOut)

	p.WriteToken("hi")
	if !strings.Contains(out.String(), "hi") {
		t.Errorf("expected stdout to contain 'hi', got %q", out.String())
	}
}

func TestPipeWriteSystem(t *testing.T) {
	in := strings.NewReader("")
	var out, errOut bytes.Buffer
	p := ui.NewPipeUI(in, &out, &errOut)

	p.WriteSystem("some error")
	if !strings.Contains(errOut.String(), "some error") {
		t.Errorf("expected stderr to contain message, got %q", errOut.String())
	}
}
