package main

import (
	"DeepResearchTerminal/config"
)

// Default config paths.
const (
	defaultConfigPath   = "./configuration.toml"
	defaultResearchPath = "./research.toml"
)

// loadConfigFromEnvOrFlag loads configuration using env var or flag.
// Per ADR-002: env var DEEP_RESEARCH_CONFIG takes precedence.
func loadConfigFromEnvOrFlag(args []string) (*config.Config, error) {
	// Check environment variable first
	if path := config.ResolveConfigPath(); path != "" {
		return config.LoadConfig(path)
	}

	// Fall back to flag-based approach
	for i, arg := range args {
		if (arg == "--config" || arg == "-c") && i+1 < len(args) {
			return config.LoadConfig(args[i+1])
		}
	}

	// Default to ./configuration.toml
	return config.LoadConfig(defaultConfigPath)
}

// loadOrPrompt wraps a loader: on error, falls back to prompting.
func loadOrPrompt(path string, p Prompter) (*config.ResearchConfig, error) {
	cfg, err := config.LoadResearch(path)
	if err != nil {
		return promptForResearchConfig(p)
	}
	return cfg, nil
}

// validateOrPrompt validates a config: on error, falls back to prompting.
func validateOrPrompt(cfg *config.ResearchConfig, p Prompter) (*config.ResearchConfig, error) {
	if err := cfg.Validate(); err != nil {
		return promptForResearchConfig(p)
	}
	return cfg, nil
}

// loadResearchConfig loads research configuration from flag or interactive prompt.
func loadResearchConfig(args []string, p Prompter) (*config.ResearchConfig, error) {
	// Check for --research-config flag
	for i, arg := range args {
		if arg == "--research-config" && i+1 < len(args) {
			cfg, err := loadOrPrompt(args[i+1], p)
			if err != nil {
				return nil, err
			}
			return validateOrPrompt(cfg, p)
		}
	}

	// Fall back to ./research.toml
	cfg, err := loadOrPrompt(defaultResearchPath, p)
	if err != nil {
		return nil, err
	}

	return validateOrPrompt(cfg, p)
}
