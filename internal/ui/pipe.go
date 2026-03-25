package ui

import (
	"bufio"
	"fmt"
	"io"
)

// PipeUI is a non-interactive ChatUI for pipe/redirect mode.
// It reads the entire stdin in one call and writes plain output.
type PipeUI struct {
	reader    io.Reader
	writer    *bufio.Writer
	errWriter io.Writer
	consumed  bool
}

// NewPipeUI creates a PipeUI.
func NewPipeUI(in io.Reader, out io.Writer, errOut io.Writer) *PipeUI {
	return &PipeUI{
		reader:    in,
		writer:    bufio.NewWriter(out),
		errWriter: errOut,
	}
}

// ReadInput reads all remaining bytes from the input source.
// Subsequent calls return io.EOF. An empty input also returns io.EOF.
func (p *PipeUI) ReadInput() (string, error) {
	if p.consumed {
		return "", io.EOF
	}
	p.consumed = true

	data, err := io.ReadAll(p.reader)
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", io.EOF
	}
	return string(data), nil
}

// WriteToken writes a token to stdout and flushes immediately.
func (p *PipeUI) WriteToken(token string) {
	p.writer.WriteString(token) //nolint:errcheck
	p.writer.Flush()            //nolint:errcheck
}

// WriteSystem writes a plain message to stderr (no decorations in pipe mode).
func (p *PipeUI) WriteSystem(msg string) {
	fmt.Fprintf(p.errWriter, "%s\n", msg)
}

// Flush writes a trailing newline and flushes the output buffer.
func (p *PipeUI) Flush() {
	p.writer.WriteString("\n") //nolint:errcheck
	p.writer.Flush()           //nolint:errcheck
}
