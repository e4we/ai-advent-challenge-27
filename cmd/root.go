package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/term"

	"mychat/internal/config"
	"mychat/internal/controller"
	"mychat/internal/llm"
	"mychat/internal/llm/provider/ollama"
	"mychat/internal/session"
	"mychat/internal/ui"
)

// context key type — unexported to avoid collisions.
type ctxKey int

const (
	keyClient ctxKey = iota
	keyConfig
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "mychat",
	Short: "CLI chat with LLM",
	Long:  "Interactive REPL for chatting with local and remote LLMs.",

	PersistentPreRunE: persistentPreRunE,
	RunE:              runREPL,

	SilenceUsage: true,
}

func init() {
	cobra.OnInitialize(initConfig)

	pf := rootCmd.PersistentFlags()
	pf.StringVar(&cfgFile, "config", "", "config file (default: ~/.config/mychat/config.yaml)")
	pf.StringP("model", "m", "", "model name")
	pf.String("endpoint", "", "LLM backend URL")
	pf.String("provider", "", "provider name (default: ollama)")
	pf.BoolP("verbose", "v", false, "show generation metrics")
	pf.Bool("no-stream", false, "wait for full response instead of streaming")
	pf.Float64P("temperature", "t", 0, "generation temperature")
	pf.StringP("system", "s", "", "system prompt (or @file.txt)")

	viper.BindPFlag("model", pf.Lookup("model"))           //nolint:errcheck
	viper.BindPFlag("endpoint", pf.Lookup("endpoint"))     //nolint:errcheck
	viper.BindPFlag("provider", pf.Lookup("provider"))     //nolint:errcheck
	viper.BindPFlag("verbose", pf.Lookup("verbose"))       //nolint:errcheck
	viper.BindPFlag("no-stream", pf.Lookup("no-stream"))   //nolint:errcheck
	viper.BindPFlag("temperature", pf.Lookup("temperature")) //nolint:errcheck
	viper.BindPFlag("system", pf.Lookup("system"))         //nolint:errcheck
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		// Current directory first — convenient for per-project configs.
		viper.AddConfigPath(".")
		dir, err := config.ConfigDir()
		if err == nil {
			viper.AddConfigPath(dir)
		}
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	viper.SetEnvPrefix("MYCHAT")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			fmt.Fprintln(os.Stderr, "warning: no config found, using defaults")
		}
		// Other errors (malformed YAML, etc.) are ignored silently for MVP.
	}
}

func persistentPreRunE(cmd *cobra.Command, _ []string) error {
	cfg := config.DefaultConfig()

	// Provider: CLI flag > config default_provider > default
	if cmd.Flags().Changed("provider") {
		cfg.Provider = viper.GetString("provider")
	} else if v := viper.GetString("default_provider"); v != "" {
		cfg.Provider = v
	}

	// Model: CLI flag > env MYCHAT_MODEL > providers.<provider>.default_model > default
	if cmd.Flags().Changed("model") {
		cfg.Model = viper.GetString("model")
	} else if v := viper.GetString("model"); v != "" {
		cfg.Model = v
	} else if v := viper.GetString("providers." + cfg.Provider + ".default_model"); v != "" {
		cfg.Model = v
	}

	// Endpoint: CLI flag > env MYCHAT_ENDPOINT > providers.<provider>.endpoint > default
	if cmd.Flags().Changed("endpoint") {
		cfg.Endpoint = viper.GetString("endpoint")
	} else if v := viper.GetString("endpoint"); v != "" {
		cfg.Endpoint = v
	} else if v := viper.GetString("providers." + cfg.Provider + ".endpoint"); v != "" {
		cfg.Endpoint = v
	}
	if viper.GetBool("verbose") {
		cfg.Verbose = true
	}
	if viper.GetBool("no-stream") {
		cfg.NoStream = true
	}
	if v := viper.GetFloat64("temperature"); v != 0 {
		cfg.Temperature = v
	}

	// Resolve --system: @file.txt reads file, otherwise use as-is.
	if sys := viper.GetString("system"); sys != "" {
		if strings.HasPrefix(sys, "@") {
			data, err := os.ReadFile(sys[1:])
			if err != nil {
				return fmt.Errorf("reading system prompt file: %w", err)
			}
			cfg.SystemPrompt = string(data)
		} else {
			cfg.SystemPrompt = sys
		}
	}

	// Bootstrap registry and LLM client.
	registry := llm.NewRegistry()
	registry.Register("ollama", ollama.New)

	factory, err := registry.Get(cfg.Provider)
	if err != nil {
		return fmt.Errorf("unknown provider %q — use --provider ollama", cfg.Provider)
	}

	providerCfg := llm.ProviderConfig{
		BaseURL:      cfg.Endpoint,
		DefaultModel: cfg.Model,
	}
	client, err := factory(providerCfg)
	if err != nil {
		return fmt.Errorf("creating LLM client: %w", err)
	}

	ctx := cmd.Context()
	ctx = context.WithValue(ctx, keyClient, client)
	ctx = context.WithValue(ctx, keyConfig, cfg)
	cmd.SetContext(ctx)
	return nil
}

func runREPL(cmd *cobra.Command, _ []string) error {
	ctx := cmd.Context()
	client := ctx.Value(keyClient).(llm.LLMClient)
	cfg := ctx.Value(keyConfig).(config.AppConfig)

	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("stdin is not a terminal. Use 'mychat ask' for non-interactive mode")
	}

	sess := session.New(cfg.SystemPrompt)
	prompt := fmt.Sprintf("[%s] > ", cfg.Model)
	replUI := ui.NewSimpleREPL(os.Stdin, os.Stdout, os.Stderr, prompt)

	opts := llm.Options{
		Model:       cfg.Model,
		Temperature: cfg.Temperature,
		MaxTokens:   cfg.MaxTokens,
		Stream:      !cfg.NoStream,
	}

	ctrl := controller.New(controller.Config{
		Client:  client,
		UI:      replUI,
		Session: sess,
		Options: opts,
		Verbose: cfg.Verbose,
	}, os.Stderr)

	return ctrl.Run(ctx)
}

// Execute runs the root command with signal handling.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

// clientFromContext retrieves the LLMClient stored by persistentPreRunE.
func clientFromContext(ctx context.Context) llm.LLMClient {
	return ctx.Value(keyClient).(llm.LLMClient)
}

// configFromContext retrieves the AppConfig stored by persistentPreRunE.
func configFromContext(ctx context.Context) config.AppConfig {
	return ctx.Value(keyConfig).(config.AppConfig)
}
