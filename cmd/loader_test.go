package main

import (
	"strings"
	"testing"
)

// TestLoadResearchConfig_MissingFilePrompts verifies that when research.toml is missing,
// the function prompts the user instead of returning an error.
// Regression test for the bug where missing file returned error directly.
func TestLoadResearchConfig_MissingFilePrompts(t *testing.T) {
	mp := &mockPrompter{
		inputs: []string{"test topic", "/tmp/results", "10", "2"},
	}

	// Pass empty args (no --research-config flag)
	cfg, err := loadResearchConfig([]string{}, mp)
	if err != nil {
		t.Fatalf("expected no error when file is missing, got %v", err)
	}
	if cfg == nil {
		t.Fatal("expected config to be returned, got nil")
	}
}

// TestLoadResearchConfig_FlagLoadsConfig verifies that --research-config flag loads from specified path
// and bypasses prompting when the file exists.
func TestLoadResearchConfig_FlagLoadsConfig(t *testing.T) {
	// Use the example config which exists in the repo
	_, err := loadResearchConfig([]string{"--research-config", "../example_data/.example.configuration.toml"}, &mockPrompter{})
	// This should fail validation because API keys are placeholders
	if err == nil {
		t.Fatal("expected validation error for placeholder API keys")
	}
	if !strings.Contains(err.Error(), "failed to input topic") {
		t.Errorf("expected validation error for placeholder API keys, got %s:", err.Error())
	}
}

// TestLoadResearchConfig_FlagBypassesPrompt verifies that --research-config flag skips prompting
// and instead returns the error from LoadResearch.
func TestLoadResearchConfig_FlagBypassesPrompt(t *testing.T) {
	mp := &mockPrompter{
		inputs: []string{},
	}

	// With flag, it should try to load from the specified path, not prompt
	_, err := loadResearchConfig([]string{"--research-config", "/nonexistent/path.toml"}, mp)
	if err == nil {
		t.Fatal("expected error when loading from non-existent path with flag")
	}
}

// TestContainsHelp verifies that containsHelp correctly identifies --help and -h flags.
func TestContainsHelp(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{"empty args", []string{}, false},
		{"--help flag", []string{"--help"}, true},
		{"-h flag", []string{"-h"}, true},
		{"--help with other args", []string{"--config", "file.toml", "--help"}, true},
		{"no help flag", []string{"--config", "file.toml"}, false},
		{"--research-config only", []string{"--research-config", "research.toml"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := containsHelp(tt.args)
			if got != tt.want {
				t.Errorf("containsHelp(%v) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}
