package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// GeneralConfig holds the general configuration settings
type GeneralConfig struct {
	Model         string `toml:"MODEL"`
	BaseURL       string `toml:"BASE_URL"`
	APIKey        string `toml:"API_KEY"`
	TavilyAPIKey  string `toml:"TAVILY_API_KEY"`
}

// ResearchConfig holds the research-specific configuration settings
type ResearchConfig struct {
	Topic                   string `toml:"TOPIC"`
	MaxResearcherIterations int    `toml:"MAX_RESEARCHER_ITERATIONS"`
	MaxConcurrentResearchers int   `toml:"MAX_CONCURRENT_RESEARCHERS"`
	ResultsDirectory        string `toml:"RESULTS_DIRECTORY"`
	ResultDirectory         string `toml:"RESULT_DIRECTORY"`
}

// Config is the top-level configuration structure
type Config struct {
	General  GeneralConfig  `toml:"general"`
	Research ResearchConfig `toml:"research"`
}

// LoadConfig reads and parses the configuration file from the given path
func LoadConfig(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

// Validate checks if the configuration has all required fields with valid values
func (c *Config) Validate() error {
	// Validate General config
	if c.General.Model == "" {
		return fmt.Errorf("MODEL is required in general configuration")
	}
	if c.General.BaseURL == "" {
		return fmt.Errorf("BASE_URL is required in general configuration")
	}
	if c.General.APIKey == "" || strings.Contains(c.General.APIKey, "<your-") {
		return fmt.Errorf("API_KEY is required and must be set (not a placeholder)")
	}
	if c.General.TavilyAPIKey == "" || strings.Contains(c.General.TavilyAPIKey, "<your-") {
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
			"  General:\n"+
			"    Model: %s\n"+
			"    Base URL: %s\n"+
			"    API Key: %s\n"+
			"    Tavily API Key: %s\n"+
			"  Research:\n"+
			"    Topic: %s\n"+
			"    Max Researcher Iterations: %d\n"+
			"    Max Concurrent Researchers: %d\n"+
			"    Results Directory: %s\n"+
			"    Result Directory: %s\n",
		c.General.Model,
		c.General.BaseURL,
		maskAPIKey(c.General.APIKey),
		maskAPIKey(c.General.TavilyAPIKey),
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