package config_test

import (
	"strings"
	"testing"

	"mychat/internal/config"
)

func TestDefaultConfig(t *testing.T) {
	cfg := config.DefaultConfig()

	if cfg.Provider != "ollama" {
		t.Errorf("Provider: want %q, got %q", "ollama", cfg.Provider)
	}
	if cfg.Model != "llama3" {
		t.Errorf("Model: want %q, got %q", "llama3", cfg.Model)
	}
	if cfg.Endpoint != "http://localhost:11434" {
		t.Errorf("Endpoint: want %q, got %q", "http://localhost:11434", cfg.Endpoint)
	}
	if cfg.Temperature != 0.7 {
		t.Errorf("Temperature: want 0.7, got %v", cfg.Temperature)
	}
	if cfg.Verbose {
		t.Error("Verbose should default to false")
	}
	if cfg.NoStream {
		t.Error("NoStream should default to false")
	}
}

func TestConfigDir_EndsWithMychat(t *testing.T) {
	dir, err := config.ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir() error: %v", err)
	}
	if !strings.HasSuffix(dir, "mychat") {
		t.Errorf("ConfigDir() should end with 'mychat', got %q", dir)
	}
}

func TestConfigFilePath_IsYAML(t *testing.T) {
	path, err := config.ConfigFilePath()
	if err != nil {
		t.Fatalf("ConfigFilePath() error: %v", err)
	}
	if !strings.HasSuffix(path, "config.yaml") {
		t.Errorf("ConfigFilePath() should end with 'config.yaml', got %q", path)
	}
}
