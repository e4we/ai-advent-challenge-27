package ui

// ChatUI is the interface between the controller and the terminal.
// Implementations: SimpleREPL (interactive), PipeUI (non-interactive).
type ChatUI interface {
	// ReadInput returns the next line of user input.
	// Returns io.EOF when the input source is exhausted (Ctrl+D, pipe end).
	ReadInput() (string, error)

	// WriteToken writes one token of the LLM response to the output.
	WriteToken(token string)

	// WriteSystem writes a system message (error, info) to stderr.
	WriteSystem(msg string)

	// Flush finalises the current response output (newline + buffer flush).
	Flush()
}
