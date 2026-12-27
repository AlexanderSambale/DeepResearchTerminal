package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"DeepResearchTerminal/config"
	"DeepResearchTerminal/pipeline"
	"DeepResearchTerminal/tools"
)

const (
	version = "0.1.0"
	// mockFixturePath is the recorded search response used by --mock runs.
	mockFixturePath = "example_data/request.json"
)

func main() {
	v := setupFlags()
	handleInfoFlags(v)
	cfg := loadAndValidateConfig(v)

	fmt.Println(cfg.String())
	fmt.Println("Configuration loaded and validated successfully!")

	if err := runPipeline(cfg, v.GetBool("mock")); err != nil {
		log.Fatalf("Pipeline failed: %v", err)
	}
}

// runPipeline runs the research pipeline with a mock searcher in mock mode,
// and the live Tavily client otherwise.
func runPipeline(cfg *config.Config, mock bool) error {
	outDir := filepath.Join(cfg.Research.ResultsDirectory, cfg.Research.ResultDirectory)

	var s pipeline.Searcher
	if mock {
		s = pipeline.NewFakeSearcher(mockFixturePath)
	} else {
		s = tools.NewTavilyClient(cfg.SearchEngine.TavilyAPIKey)
	}

	return pipeline.Run(context.Background(), cfg, outDir, s)
}

// setupFlags registers command-line flags, parses them, and binds them to a
// fresh Viper instance, which is returned for config resolution.
func setupFlags() *viper.Viper {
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

	// General flags
	pflag.Bool("mock", false, "Run with mocked API calls instead of the live search API")
	pflag.BoolP("version", "v", false, "Show version information")
	pflag.BoolP("help", "h", false, "Show help information")

	pflag.Parse()

	v := viper.New()
	if err := v.BindPFlags(pflag.CommandLine); err != nil {
		log.Fatalf("Error binding flags: %v", err)
	}
	return v
}

// handleInfoFlags exits after printing help or version info when requested.
func handleInfoFlags(v *viper.Viper) {
	if v.GetBool("help") {
		printHelp()
		os.Exit(0)
	}
	if v.GetBool("version") {
		fmt.Printf("DeepResearchTerminal v%s\n", version)
		os.Exit(0)
	}
}

// loadAndValidateConfig loads the config file, applies flag overrides, and
// validates the result, exiting on any failure.
func loadAndValidateConfig(v *viper.Viper) *config.Config {
	cfg, err := config.LoadConfigWithDefaults(v.GetString("config"), config.DefaultValues())
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	overrideConfigFromFlags(v, cfg)

	validate := cfg.Validate
	if v.GetBool("mock") {
		validate = cfg.ValidateMock
	}

	if err := validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}
	return cfg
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
	fmt.Println("  --mock                        Run with mocked API calls (example_data/request.json)")
	fmt.Println("  -v, --version                 Show version information")
	fmt.Println("  -h, --help                    Show this help message")
	fmt.Println()
	fmt.Println("Configuration precedence (highest to lowest):")
	fmt.Println("  1. Command-line flags")
	fmt.Println("  2. Environment variables")
	fmt.Println("  3. Configuration file")
	fmt.Println("  4. Default values")
}
