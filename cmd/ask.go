package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"mychat/internal/controller"
	"mychat/internal/llm"
	"mychat/internal/session"
	"mychat/internal/ui"
)

var askCmd = &cobra.Command{
	Use:   "ask [question]",
	Short: "Ask a single question and exit",
	Long: `Send a single message to the LLM and print the response.

Reads stdin as context when available:
  echo "error.log" | mychat ask "explain this"
  mychat ask "what is Go?"`,

	RunE: runAsk,

	SilenceUsage: true,
}

func init() {
	rootCmd.AddCommand(askCmd)
	askCmd.Flags().Int("max-tokens", 0, "maximum response length")
}

func runAsk(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	client := clientFromContext(ctx)
	cfg := configFromContext(ctx)

	// Override MaxTokens if set locally
	if v, _ := cmd.Flags().GetInt("max-tokens"); v > 0 {
		cfg.MaxTokens = v
	}

	question := strings.Join(args, " ")

	// Read stdin if it is a pipe/redirect (not a terminal).
	var stdinContent string
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("reading stdin: %w", err)
		}
		stdinContent = string(data)
	}

	// Compose input: stdin=context, args=question.
	var input string
	switch {
	case stdinContent != "" && question != "":
		input = stdinContent + "\n\n" + question
	case stdinContent != "":
		input = stdinContent
	case question != "":
		input = question
	default:
		return fmt.Errorf("no input provided: pass a question as argument or pipe text to stdin")
	}

	sess := session.New(cfg.SystemPrompt)
	pipeUI := ui.NewPipeUI(strings.NewReader(""), os.Stdout, os.Stderr)

	opts := llm.Options{
		Model:       cfg.Model,
		Temperature: cfg.Temperature,
		MaxTokens:   cfg.MaxTokens,
		Stream:      !cfg.NoStream,
	}

	ctrl := controller.New(controller.Config{
		Client:  client,
		UI:      pipeUI,
		Session: sess,
		Options: opts,
		Verbose: cfg.Verbose,
	}, os.Stderr)

	if err := ctrl.RunOnce(ctx, input); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", humanReadable(err))
		os.Exit(1)
	}
	return nil
}

func humanReadable(err error) string {
	switch {
	case isErr(err, llm.ErrConnectionFailed):
		return "Cannot connect to LLM. Is Ollama running?"
	case isErr(err, llm.ErrModelNotFound):
		return "Model not found. Run 'mychat models' to see available models."
	case isErr(err, llm.ErrStreamInterrupted):
		return "Response interrupted. Try again."
	default:
		return err.Error()
	}
}

func isErr(err, target error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), target.Error())
}
