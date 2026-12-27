package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// LLMConfig holds the LLM-specific configuration settings
type LLMConfig struct {
	Model   string
	BaseURL string
	APIKey  string
}

// SearchEngineConfig holds the search engine configuration settings
type SearchEngineConfig struct {
	TavilyAPIKey string
}

// ResearchConfig holds the research-specific configuration settings
type ResearchConfig struct {
	Topic                    string
	MaxResearcherIterations  int
	MaxConcurrentResearchers int
	ResultsDirectory         string
	ResultDirectory          string
}

// Config is the top-level configuration structure
type Config struct {
	LLM          LLMConfig
	SearchEngine SearchEngineConfig
	Research     ResearchConfig
}

// Default configuration values applied when the config file omits a key.
const (
	DefaultModel         = "swift-qwen4"
	DefaultBaseURL       = "https://ollama.thinkstation"
	DefaultMaxIterations = 15
	DefaultMaxConcurrent = 3
	DefaultResultsDir    = "./results"
)

// DefaultValues returns the default configuration values applied when the
// configuration file omits a key. Keys are viper keys (matched case-insensitively).
func DefaultValues() map[string]any {
	return map[string]any{
		"llm.model":                           DefaultModel,
		"llm.base_url":                        DefaultBaseURL,
		"research.max_researcher_iterations":  DefaultMaxIterations,
		"research.max_concurrent_researchers": DefaultMaxConcurrent,
		"research.results_directory":          DefaultResultsDir,
	}
}

// LoadConfig reads and parses the configuration file from the given path using Viper.
// No defaults are applied; omitted keys stay zero valued.
func LoadConfig(filePath string) (*Config, error) {
	return loadConfig(filePath, nil)
}

// LoadConfigWithDefaults reads and parses the configuration file, filling keys the
// file does not define from defaults. File values win over defaults.
func LoadConfigWithDefaults(filePath string, defaults map[string]any) (*Config, error) {
	return loadConfig(filePath, defaults)
}

func loadConfig(filePath string, defaults map[string]any) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(filePath)

	for key, value := range defaults {
		v.SetDefault(key, value)
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	config := &Config{
		LLM: LLMConfig{
			Model:   v.GetString("llm.MODEL"),
			BaseURL: v.GetString("llm.BASE_URL"),
			APIKey:  v.GetString("llm.API_KEY"),
		},
		SearchEngine: SearchEngineConfig{
			TavilyAPIKey: v.GetString("search_engine.TAVILY_API_KEY"),
		},
		Research: ResearchConfig{
			Topic:                    v.GetString("research.TOPIC"),
			MaxResearcherIterations:  v.GetInt("research.MAX_RESEARCHER_ITERATIONS"),
			MaxConcurrentResearchers: v.GetInt("research.MAX_CONCURRENT_RESEARCHERS"),
			ResultsDirectory:         v.GetString("research.RESULTS_DIRECTORY"),
			ResultDirectory:          v.GetString("research.RESULT_DIRECTORY"),
		},
	}

	return config, nil
}

// Validate checks if the configuration has all required fields with valid
// values, including the API keys.
func (c *Config) Validate() error {
	return c.validate(true)
}

// ValidateMock checks every requirement except the API keys, which may be
// empty or placeholders in mock mode.
func (c *Config) ValidateMock() error {
	return c.validate(false)
}

// validate checks the configuration; requireKeys gates the API-key checks.
func (c *Config) validate(requireKeys bool) error {
	// Validate LLM config
	if c.LLM.Model == "" {
		return fmt.Errorf("MODEL is required in llm configuration")
	}
	if c.LLM.BaseURL == "" {
		return fmt.Errorf("BASE_URL is required in llm configuration")
	}
	if requireKeys && (c.LLM.APIKey == "" || strings.Contains(c.LLM.APIKey, "<your-")) {
		return fmt.Errorf("API_KEY is required and must be set (not a placeholder)")
	}

	// Validate SearchEngine config
	if requireKeys && (c.SearchEngine.TavilyAPIKey == "" || strings.Contains(c.SearchEngine.TavilyAPIKey, "<your-")) {
		return fmt.Errorf("TAVILY_API_KEY is required and must be set (not a placeholder)")
	}

	// Validate Research config
	if c.Research.Topic == "" {
		return fmt.Errorf("TOPIC is required in research configuration")
	}
	if c.Research.MaxResearcherIterations <= 0 {
		return fmt.Errorf("MAX_RESEARCHER_ITERATIONS must be greater than 0")
	}
	if c.Research.MaxConcurrentResearchers <= 0 {
		return fmt.Errorf("MAX_CONCURRENT_RESEARCHERS must be greater than 0")
	}
	if c.Research.ResultsDirectory == "" {
		return fmt.Errorf("RESULTS_DIRECTORY is required in research configuration")
	}
	if c.Research.ResultDirectory == "" {
		return fmt.Errorf("RESULT_DIRECTORY is required in research configuration")
	}

	return nil
}

// String returns a formatted string representation of the configuration
func (c *Config) String() string {
	return fmt.Sprintf(
		"Configuration:\n"+
			"  LLM:\n"+
			"    Model: %s\n"+
			"    Base URL: %s\n"+
			"    API Key: %s\n"+
			"  Search Engine:\n"+
			"    Tavily API Key: %s\n"+
			"  Research:\n"+
			"    Topic: %s\n"+
			"    Max Researcher Iterations: %d\n"+
			"    Max Concurrent Researchers: %d\n"+
			"    Results Directory: %s\n"+
			"    Result Directory: %s\n",
		c.LLM.Model,
		c.LLM.BaseURL,
		maskAPIKey(c.LLM.APIKey),
		maskAPIKey(c.SearchEngine.TavilyAPIKey),
		c.Research.Topic,
		c.Research.MaxResearcherIterations,
		c.Research.MaxConcurrentResearchers,
		c.Research.ResultsDirectory,
		c.Research.ResultDirectory,
	)
}

// maskAPIKey masks the API key for display purposes
func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}
