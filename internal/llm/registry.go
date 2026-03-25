package llm

import "fmt"

// Factory is a constructor function for an LLMClient.
// It is registered in a ProviderRegistry under a provider name.
type Factory func(cfg ProviderConfig) (LLMClient, error)

// ProviderRegistry maps provider names to their factory functions.
type ProviderRegistry struct {
	factories map[string]Factory
}

// NewRegistry creates an empty ProviderRegistry.
func NewRegistry() *ProviderRegistry {
	return &ProviderRegistry{factories: make(map[string]Factory)}
}

// Register associates name with factory.
// Panics if name is already registered — duplicate registration is a
// programming error, not a runtime condition.
func (r *ProviderRegistry) Register(name string, factory Factory) {
	if _, exists := r.factories[name]; exists {
		panic(fmt.Sprintf("llm: provider %q already registered", name))
	}
	r.factories[name] = factory
}

// Get returns the factory for name, or ErrProviderNotFound if not registered.
func (r *ProviderRegistry) Get(name string) (Factory, error) {
	f, ok := r.factories[name]
	if !ok {
		return nil, fmt.Errorf("provider %q: %w", name, ErrProviderNotFound)
	}
	return f, nil
}
