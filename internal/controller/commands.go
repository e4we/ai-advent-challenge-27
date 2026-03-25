package controller

import (
	"strings"
)

const helpText = `Available commands:
  /quit, /exit  — end the session
  /clear        — clear message history
  /model        — show current model
  /help         — show this help`

// handleCommand processes a slash command. Returns true to continue the loop,
// false to exit (e.g. /quit).
func (c *ChatController) handleCommand(input string) bool {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return true
	}
	cmd := strings.ToLower(parts[0])

	switch cmd {
	case "/quit", "/exit":
		return false

	case "/clear":
		c.session.Clear()
		c.ui.WriteSystem("History cleared")
		return true

	case "/model":
		c.ui.WriteSystem(c.options.Model)
		return true

	case "/help":
		c.ui.WriteSystem(helpText)
		return true

	default:
		c.ui.WriteSystem("Unknown command: " + parts[0] + ". Type /help for available commands.")
		return true
	}
}
