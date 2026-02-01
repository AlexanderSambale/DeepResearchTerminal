package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"DeepResearchTerminal/config"
)

const (
	defaultConfigPath = "./configuration.toml"
	version           = "0.1.0"
)

func main() {
	// Define command-line flags
	configPath := flag.String("config", defaultConfigPath, "Path to the configuration file")
	showVersion := flag.Bool("version", false, "Show version information")
	flag.Parse()

	// Handle version flag
	if *showVersion {
		fmt.Printf("DeepResearchTerminal v%s\n", version)
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	// Print configuration
	fmt.Println(cfg.String())
	fmt.Println("Configuration loaded and validated successfully!")
}
