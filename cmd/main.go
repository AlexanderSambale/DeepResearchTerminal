package main

import (
	"fmt"
	"log"
	"os"
)

// main is the entry point for the DeepResearchTerminal application.
// It loads configuration, validates it, loads research configuration,
// and executes the research pipeline.
func main() {
	args := os.Args

	// Check for --help before any config loading
	if containsHelp(args) {
		printHelp()
		os.Exit(0)
	}

	// Load configuration (LLM + search_engine)
	cfg, err := loadConfigFromEnvOrFlag(args)
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	// Load research configuration
	researchCfg, err := loadResearchConfig(args, NewStdinPrompter())
	if err != nil {
		log.Fatalf("Error loading research configuration: %v", err)
	}

	// Validate research configuration
	if err := researchCfg.Validate(); err != nil {
		log.Fatalf("Research configuration validation failed: %v", err)
	}

	// Check if research is already complete
	if os.Getenv("SKIP_RESEARCH") == "true" {
		dir := researchCfg.ResultsDirectory
		if _, err := os.Stat(dir); err == nil {
			fmt.Println("Research already complete, skipping tavily search.")
			os.Exit(0)
		}
	}

	// Run research pipeline
	runResearchResult, err := runResearch(cfg, researchCfg)
	if err != nil {
		log.Fatalf("Research failed: %v", err)
	}
	if runResearchResult {
		fmt.Println("Research already complete, continuing to next step...")
	}

	// Print configuration
	fmt.Println(cfg.String())
	fmt.Println(researchCfg.String())
	fmt.Println("Configuration loaded and validated successfully!")
}

// containsHelp checks if --help flag is present in args.
func containsHelp(args []string) bool {
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			return true
		}
	}
	return false
}

// printHelp displays usage information about the CLI.
func printHelp() {
	fmt.Println(`DeepResearchTerminal - Automated deep research agent

USAGE:
  ./deepresearch [OPTIONS]

OPTIONS:
  --config <path>     Path to configuration file (default: ./configuration.toml)
  -c <path>           Shorthand for --config
  --research-config <path>  Path to research configuration file (default: ./research.toml)
  --help              Display this help message

ENVIRONMENT VARIABLES:
  DEEP_RESEARCH_CONFIG    Path to configuration file (takes precedence over --config flag)

DEFAULT CONFIGURATION:
  Configuration file: ./configuration.toml
  Research file:      ./research.toml

EXAMPLES:
  ./deepresearch                          Run with default configuration
  ./deepresearch --config custom.toml      Run with custom configuration
  ./deepresearch -c /path/to/config.toml   Run with shorthand flag
  DEEP_RESEARCH_CONFIG=/path/config.toml ./deepresearch  Run with env var`)
}
