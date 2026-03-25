package config

import (
	"os"
	"path/filepath"
)

// AppConfig holds all runtime configuration for mychat.
// Values are populated from: defaults → config file → env vars → CLI flags.
type AppConfig struct {
	Provider     string
	Model        string
	Endpoint     string
	Temperature  float64
	MaxTokens    int
	SystemPrompt string
	Verbose      bool
	NoStream     bool
}

// DefaultConfig returns the hardcoded defaults used when no config file exists.
func DefaultConfig() AppConfig {
	return AppConfig{
		Provider:    "ollama",
		Model:       "llama3",
		Endpoint:    "http://localhost:11434",
		Temperature: 0.7,
	}
}

// ConfigDir returns the platform-appropriate config directory for mychat.
// Uses os.UserConfigDir() for cross-platform compatibility:
//   - Linux/macOS: ~/.config/mychat
//   - Windows:     %AppData%\mychat
func ConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "mychat"), nil
}

// ConfigFilePath returns the full path to the config YAML file.
func ConfigFilePath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}
