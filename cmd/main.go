package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"DeepResearchTerminal/config"
	"DeepResearchTerminal/results"
)

const (
	version = "0.1.0"
)

func main() {
	// Initialize Viper instance (best practice: use instance instead of global singleton)
	v := viper.New()

	// Set default values for configuration
	v.SetDefault("config", "./configuration.toml")
	v.SetDefault("llm.model", "glm-4.7")
	v.SetDefault("llm.base_url", "https://chat-ai.academiccloud.de/v1")
	v.SetDefault("research.max_researcher_iterations", 15)
	v.SetDefault("research.max_concurrent_researchers", 3)
	v.SetDefault("research.results_directory", "./results")

	// Define command-line flags using pflag
	// Configuration file
	pflag.StringP("config", "c", "./configuration.toml", "Path to the configuration file")

	// LLM settings
	pflag.String("llm-model", "", "LLM model to use (overrides config file)")
	pflag.String("llm-base-url", "", "LLM API base URL (overrides config file)")
	pflag.String("llm-api-key", "", "LLM API key (overrides config file)")

	// Search engine settings
	pflag.String("tavily-api-key", "", "Tavily API key for web search (overrides config file)")

	// Research settings
	pflag.String("topic", "", "Research topic (overrides config file)")
	pflag.Int("max-iterations", 0, "Maximum researcher iterations (overrides config file)")
	pflag.Int("max-concurrent", 0, "Maximum concurrent researchers (overrides config file)")
	pflag.String("results-dir", "", "Results directory path (overrides config file)")
	pflag.String("result-dir", "", "Result directory name (overrides config file)")

	// Research flags
	pflag.Bool("continue", true, "Continue research, skip already completed tavily search")
	pflag.Bool("skip-research", false, "Skip tavily search entirely if research is complete")

	// General flags
	pflag.BoolP("version", "v", false, "Show version information")
	pflag.BoolP("help", "h", false, "Show help information")

	// Parse command-line flags
	pflag.Parse()

	// Bind pflag to Viper
	if err := v.BindPFlags(pflag.CommandLine); err != nil {
		log.Fatalf("Error binding flags: %v", err)
	}

	// Handle help flag
	if v.GetBool("help") {
		printHelp()
		os.Exit(0)
	}

	// Handle version flag
	if v.GetBool("version") {
		fmt.Printf("DeepResearchTerminal v%s\n", version)
		os.Exit(0)
	}

	// Get config path from flags
	configPath := v.GetString("config")

	// Load configuration from file
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	// Override configuration with command-line flags if provided
	overrideConfigFromFlags(v, cfg)

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	// Check if research is already complete (skip tavily search if so)
	if v.GetBool("skip-research") {
		dir := filepath.Join(cfg.Research.ResultsDirectory, cfg.Research.ResultDirectory)
		if exists, _ := results.IsResearchComplete(dir); exists {
			fmt.Printf("Research already complete, skipping tavily search.")
			os.Exit(0)
		}
	}

	// Run research pipeline (includes tavily search if not already done)
	runResearchResult, err := runResearch(cfg)
	if err != nil {
		log.Fatalf("Research failed: %v", err)
	}
	if runResearchResult {
		fmt.Println("Research already complete, continuing to next step...")
	}

	// Print configuration
	fmt.Println(cfg.String())
	fmt.Println("Configuration loaded and validated successfully!")
}

// overrideConfigFromFlags overrides configuration values with command-line flags
func overrideConfigFromFlags(v *viper.Viper, cfg *config.Config) {
	// Override LLM settings
	if v.IsSet("llm-model") && v.GetString("llm-model") != "" {
		cfg.LLM.Model = v.GetString("llm-model")
	}
	if v.IsSet("llm-base-url") && v.GetString("llm-base-url") != "" {
		cfg.LLM.BaseURL = v.GetString("llm-base-url")
	}
	if v.IsSet("llm-api-key") && v.GetString("llm-api-key") != "" {
		cfg.LLM.APIKey = v.GetString("llm-api-key")
	}

	// Override search engine settings
	if v.IsSet("tavily-api-key") && v.GetString("tavily-api-key") != "" {
		cfg.SearchEngine.TavilyAPIKey = v.GetString("tavily-api-key")
	}

	// Override research settings
	if v.IsSet("topic") && v.GetString("topic") != "" {
		cfg.Research.Topic = v.GetString("topic")
	}
	if v.IsSet("max-iterations") && v.GetInt("max-iterations") > 0 {
		cfg.Research.MaxResearcherIterations = v.GetInt("max-iterations")
	}
	if v.IsSet("max-concurrent") && v.GetInt("max-concurrent") > 0 {
		cfg.Research.MaxConcurrentResearchers = v.GetInt("max-concurrent")
	}
	if v.IsSet("results-dir") && v.GetString("results-dir") != "" {
		cfg.Research.ResultsDirectory = v.GetString("results-dir")
	}
	if v.IsSet("result-dir") && v.GetString("result-dir") != "" {
		cfg.Research.ResultDirectory = v.GetString("result-dir")
	}
}

// printHelp displays usage information
func printHelp() {
	fmt.Printf("DeepResearchTerminal v%s - Terminal-based deep research agent\n\n", version)
	fmt.Println("Usage:")
	fmt.Println("  deepresearch [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -c, --config <path>           Path to the configuration file (default: ./configuration.toml)")
	fmt.Println("  --llm-model <model>           LLM model to use (overrides config file)")
	fmt.Println("  --llm-base-url <url>          LLM API base URL (overrides config file)")
	fmt.Println("  --llm-api-key <key>           LLM API key (overrides config file)")
	fmt.Println("  --tavily-api-key <key>        Tavily API key for web search (overrides config file)")
	fmt.Println("  --topic <topic>               Research topic (overrides config file)")
	fmt.Println("  --max-iterations <number>     Maximum researcher iterations (overrides config file)")
	fmt.Println("  --max-concurrent <number>     Maximum concurrent researchers (overrides config file)")
	fmt.Println("  --results-dir <path>          Results directory path (overrides config file)")
	fmt.Println("  --result-dir <name>           Result directory name (overrides config file)")
	fmt.Println("  --skip-research               Skip tavily search if research is already complete")
	fmt.Println("  --continue                    Continue from last step, skip already completed research")
	fmt.Println("  -v, --version                 Show version information")
	fmt.Println("  -h, --help                    Show this help message")
	fmt.Println()
	fmt.Println("Configuration precedence (highest to lowest):")
	fmt.Println("  1. Command-line flags")
	fmt.Println("  2. Environment variables")
	fmt.Println("  3. Configuration file")
	fmt.Println("  4. Default values")
}
