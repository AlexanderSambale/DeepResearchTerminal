package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"DeepResearchTerminal/config"
)

// Prompter abstracts I/O for interactive prompting, enabling testability.
type Prompter interface {
	// Input prompts the user with a label and reads input into target.
	Input(label string, target *string) error
}

// StdinPrompter implements Prompter using standard input/output.
type StdinPrompter struct {
	reader *bufio.Reader
}

// NewStdinPrompter creates a StdinPrompter with a cached bufio.Reader.
func NewStdinPrompter() *StdinPrompter {
	return &StdinPrompter{reader: bufio.NewReader(os.Stdin)}
}

// Input reads input from stdin after printing the label.
// Uses bufio to avoid newline-buffer issues with fmt.Scanln.
func (p *StdinPrompter) Input(label string, target *string) error {
	fmt.Print(label)
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}
	*target = strings.TrimSpace(line)
	return nil
}

// expandUserHome expands ~ to the user's home directory.
// If already expanded or no ~ prefix, returns input unchanged.
func expandUserHome(path string) string {
	if len(path) == 0 {
		return path
	}
	if path[0] != '~' {
		return path
	}
	if len(path) == 1 || path[1] == '/' || path[1] == '*' || path[1] == '?' {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		rest := path[1:]
		if len(rest) > 0 && rest[0] == '/' {
			rest = rest[1:]
		}
		if rest == "" {
			return home
		}
		return filepath.Join(home, rest)
	}
	return path
}

// promptForResearchConfig interactively prompts user for missing research values
// using the provided Prompter for testable I/O.
// Retries until valid input is received for each field.
func promptForResearchConfig(p Prompter) (*config.ResearchConfig, error) {
	cfg := &config.ResearchConfig{}

	home, _ := os.UserHomeDir()
	defaultResultsDir := filepath.Join(home, "research")

	// Prompt for topic first
	if cfg.Topic == "" {
		if err := p.Input(fmt.Sprintf("Enter research topic: "), &cfg.Topic); err != nil {
			return nil, fmt.Errorf("failed to input topic: %w", err)
		}
	}

	// Prompt for results directory
	if cfg.ResultsDirectory == "" {
		resultsDirPrompt := fmt.Sprintf("Enter results directory [%s]: ", defaultResultsDir)
		if err := p.Input(resultsDirPrompt, &cfg.ResultsDirectory); err != nil {
			return nil, fmt.Errorf("failed to input results directory: %w", err)
		}
	}
	cfg.ResultsDirectory = expandUserHome(cfg.ResultsDirectory)

	if cfg.MaxResearcherIterations <= 0 {
		var iterationsStr string
		for {
			if err := p.Input("Enter max researcher iterations: ", &iterationsStr); err != nil {
				return nil, fmt.Errorf("failed to input max researcher iterations: %w", err)
			}
			if parsePositiveInt(iterationsStr, &cfg.MaxResearcherIterations) {
				break
			}
			fmt.Println("Invalid input. Please enter a positive integer.")
		}
	}

	if cfg.MaxConcurrentResearchers <= 0 {
		var concurrentStr string
		for {
			if err := p.Input("Enter max concurrent researchers: ", &concurrentStr); err != nil {
				return nil, fmt.Errorf("failed to input max concurrent researchers: %w", err)
			}
			if parsePositiveInt(concurrentStr, &cfg.MaxConcurrentResearchers) {
				break
			}
			fmt.Println("Invalid input. Please enter a positive integer.")
		}
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("prompt validation failed: %w", err)
	}

	return cfg, nil
}

// parsePositiveInt parses a string as a positive integer.
// Returns true if the string is a valid positive integer.
// Whitespace is stripped before parsing to handle bufio input with newline.
func parsePositiveInt(s string, target *int) bool {
	s = strings.TrimSpace(s)
	parsed, err := strconv.Atoi(s)
	if err != nil || parsed <= 0 {
		return false
	}
	*target = parsed
	return true
}
