package session

import "mychat/internal/llm"

// ChatSession holds the in-memory message history for one conversation.
type ChatSession struct {
	messages     []llm.Message
	systemPrompt string
}

// New creates a ChatSession with an optional system prompt.
func New(systemPrompt string) *ChatSession {
	return &ChatSession{systemPrompt: systemPrompt}
}

// AddMessage appends a message to the history.
func (s *ChatSession) AddMessage(msg llm.Message) {
	s.messages = append(s.messages, msg)
}

// Messages returns the full message list suitable for sending to an LLM.
// If a system prompt is set it is prepended as the first message.
// Returns a new slice so callers cannot mutate internal state.
func (s *ChatSession) Messages() []llm.Message {
	if s.systemPrompt == "" {
		result := make([]llm.Message, len(s.messages))
		copy(result, s.messages)
		return result
	}
	result := make([]llm.Message, 0, len(s.messages)+1)
	result = append(result, llm.Message{Role: llm.RoleSystem, Content: s.systemPrompt})
	result = append(result, s.messages...)
	return result
}

// Clear removes all messages. The system prompt is preserved.
func (s *ChatSession) Clear() {
	s.messages = s.messages[:0]
}

// Len returns the number of messages, not counting the system prompt.
func (s *ChatSession) Len() int {
	return len(s.messages)
}
