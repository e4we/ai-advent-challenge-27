package ui

import (
	"bufio"
	"fmt"
	"io"
)

// SimpleREPL is an interactive ChatUI that reads from a terminal.
// The prompt is written to errOut (stderr) so it does not pollute stdout pipes.
type SimpleREPL struct {
	scanner   *bufio.Scanner
	writer    *bufio.Writer
	errWriter io.Writer
	prompt    string
}

// NewSimpleREPL creates a SimpleREPL.
// in/out/errOut accept io.Reader/Writer for testability (pass os.Stdin/Stdout/Stderr in production).
func NewSimpleREPL(in io.Reader, out io.Writer, errOut io.Writer, prompt string) *SimpleREPL {
	return &SimpleREPL{
		scanner:   bufio.NewScanner(in),
		writer:    bufio.NewWriter(out),
		errWriter: errOut,
		prompt:    prompt,
	}
}

// ReadInput prints the prompt to stderr and reads one line from stdin.
// Returns io.EOF on Ctrl+D or end of input.
func (r *SimpleREPL) ReadInput() (string, error) {
	fmt.Fprint(r.errWriter, r.prompt)
	if !r.scanner.Scan() {
		if err := r.scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return r.scanner.Text(), nil
}

// WriteToken writes a token to stdout and flushes immediately.
func (r *SimpleREPL) WriteToken(token string) {
	r.writer.WriteString(token) //nolint:errcheck
	r.writer.Flush()            //nolint:errcheck
}

// WriteSystem writes an informational or error message to stderr.
func (r *SimpleREPL) WriteSystem(msg string) {
	fmt.Fprintf(r.errWriter, "\n[system] %s\n", msg)
}

// Flush writes a trailing blank line and flushes the output buffer.
func (r *SimpleREPL) Flush() {
	r.writer.WriteString("\n\n") //nolint:errcheck
	r.writer.Flush()             //nolint:errcheck
}
