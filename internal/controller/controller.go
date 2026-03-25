package controller

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"mychat/internal/llm"
	"mychat/internal/session"
	"mychat/internal/ui"
)

// Config holds the dependencies for ChatController.
type Config struct {
	Client  llm.LLMClient
	UI      ui.ChatUI
	Session *session.ChatSession
	Options llm.Options
	Verbose bool
}

// ChatController orchestrates the conversation loop between the user and the LLM.
type ChatController struct {
	client    llm.LLMClient
	ui        ui.ChatUI
	session   *session.ChatSession
	options   llm.Options
	verbose   bool
	errWriter io.Writer
}

// New creates a ChatController. errWriter receives verbose metrics (pass os.Stderr).
func New(cfg Config, errWriter io.Writer) *ChatController {
	return &ChatController{
		client:    cfg.Client,
		ui:        cfg.UI,
		session:   cfg.Session,
		options:   cfg.Options,
		verbose:   cfg.Verbose,
		errWriter: errWriter,
	}
}

// Run starts the interactive REPL loop. Returns nil on normal exit (EOF, /quit).
func (c *ChatController) Run(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return nil
		}

		input, err := c.ui.ReadInput()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading input: %w", err)
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		if strings.HasPrefix(input, "/") {
			if !c.handleCommand(input) {
				return nil
			}
			continue
		}

		if err := c.sendMessage(ctx, input); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil
			}
			c.ui.WriteSystem(humanReadableError(err))
		}
	}
}

// RunOnce sends a single message and writes the response. Used by `ask`.
func (c *ChatController) RunOnce(ctx context.Context, input string) error {
	return c.sendMessage(ctx, input)
}

// sendMessage adds the user message to the session, calls the LLM, and streams
// the response to the UI.
func (c *ChatController) sendMessage(ctx context.Context, input string) error {
	c.session.AddMessage(llm.Message{Role: llm.RoleUser, Content: input})

	start := time.Now()
	stream, err := c.client.Complete(ctx, c.session.Messages(), c.options)
	if err != nil {
		return err
	}
	defer stream.Close()

	var (
		fullResponse   strings.Builder
		firstTokenTime time.Duration
		tokenCount     int
	)

	for token, ok := stream.Next(); ok; token, ok = stream.Next() {
		if tokenCount == 0 {
			firstTokenTime = time.Since(start)
		}
		c.ui.WriteToken(token)
		fullResponse.WriteString(token)
		tokenCount++
	}

	if err := stream.Err(); err != nil &&
		!errors.Is(err, context.Canceled) &&
		!errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("stream error: %w", err)
	}

	c.ui.Flush()
	c.session.AddMessage(llm.Message{Role: llm.RoleAssistant, Content: fullResponse.String()})

	if c.verbose {
		c.printVerboseMetrics(firstTokenTime, time.Since(start), tokenCount)
	}

	return nil
}

// humanReadableError converts LLM errors to user-friendly messages.
func humanReadableError(err error) string {
	switch {
	case errors.Is(err, llm.ErrConnectionFailed):
		return "Cannot connect to LLM. Is Ollama running?"
	case errors.Is(err, llm.ErrModelNotFound):
		return "Model not found. Run 'mychat models' to see available models."
	case errors.Is(err, llm.ErrStreamInterrupted):
		return "Response interrupted. Try again."
	case errors.Is(err, llm.ErrProviderNotFound):
		return "Unknown provider. Check --provider flag."
	default:
		return err.Error()
	}
}

// printVerboseMetrics writes generation statistics to errWriter.
func (c *ChatController) printVerboseMetrics(firstToken, total time.Duration, tokens int) {
	fmt.Fprintf(c.errWriter,
		"[verbose] model=%s tokens=%d first_token=%s total=%s\n",
		c.options.Model, tokens,
		firstToken.Round(time.Millisecond),
		total.Round(time.Millisecond),
	)
}
