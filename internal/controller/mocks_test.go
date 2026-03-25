package controller_test

import (
	"context"
	"io"

	"mychat/internal/llm"
)

// mockLLMClient is a test double for llm.LLMClient.
type mockLLMClient struct {
	stream llm.TokenStream
	err    error
}

func (m *mockLLMClient) Complete(_ context.Context, _ []llm.Message, _ llm.Options) (llm.TokenStream, error) {
	return m.stream, m.err
}

func (m *mockLLMClient) ListModels(_ context.Context) ([]llm.ModelInfo, error) {
	return nil, nil
}

// mockTokenStream yields a fixed list of tokens then stops.
type mockTokenStream struct {
	tokens []string
	pos    int
	err    error
}

func newMockStream(tokens ...string) *mockTokenStream {
	return &mockTokenStream{tokens: tokens}
}

func (s *mockTokenStream) Next() (string, bool) {
	if s.pos >= len(s.tokens) {
		return "", false
	}
	t := s.tokens[s.pos]
	s.pos++
	return t, true
}

func (s *mockTokenStream) Err() error  { return s.err }
func (s *mockTokenStream) Close() error { return nil }

// mockChatUI records all interactions for assertion in tests.
type mockChatUI struct {
	inputs     []string
	inputPos   int
	tokens     []string
	systemMsgs []string
	flushCount int
}

func newMockUI(inputs ...string) *mockChatUI {
	return &mockChatUI{inputs: inputs}
}

func (m *mockChatUI) ReadInput() (string, error) {
	if m.inputPos >= len(m.inputs) {
		return "", io.EOF
	}
	v := m.inputs[m.inputPos]
	m.inputPos++
	return v, nil
}

func (m *mockChatUI) WriteToken(token string) { m.tokens = append(m.tokens, token) }
func (m *mockChatUI) WriteSystem(msg string)  { m.systemMsgs = append(m.systemMsgs, msg) }
func (m *mockChatUI) Flush()                  { m.flushCount++ }
