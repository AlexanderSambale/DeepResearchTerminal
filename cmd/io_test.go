package main

import (
	"errors"
	"strings"
	"testing"
)

// mockPrompter captures inputs and returns them in order.
type mockPrompter struct {
	inputs []string
	index  int
	err    error
}

func (m *mockPrompter) Input(label string, target *string) error {
	if m.err != nil {
		return m.err
	}
	if m.index < len(m.inputs) {
		*target = m.inputs[m.index]
		m.index++
		return nil
	}
	return errors.New("no more inputs")
}

func TestPromptForResearchConfig_HappyPath(t *testing.T) {
	mp := &mockPrompter{
		inputs: []string{"topic", "/results", "15", "3"},
	}
	cfg, err := promptForResearchConfig(mp)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.Topic != "topic" {
		t.Errorf("expected topic 'topic', got '%s'", cfg.Topic)
	}
	if cfg.ResultsDirectory != "/results" {
		t.Errorf("expected results directory '/results', got '%s'", cfg.ResultsDirectory)
	}
	if cfg.MaxResearcherIterations != 15 {
		t.Errorf("expected max iterations 15, got %d", cfg.MaxResearcherIterations)
	}
	if cfg.MaxConcurrentResearchers != 3 {
		t.Errorf("expected max concurrent researchers 3, got %d", cfg.MaxConcurrentResearchers)
	}
}

func TestPromptForResearchConfig_InputError(t *testing.T) {
	mp := &mockPrompter{
		err: errors.New("stdin error"),
	}
	_, err := promptForResearchConfig(mp)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to input topic") {
		t.Errorf("expected topic input error, got %v", err)
	}
}

func TestPromptForResearchConfig_InvalidIterations(t *testing.T) {
	mp := &mockPrompter{
		inputs: []string{"topic", "/results", "abc", "3", "3"},
	}
	cfg, err := promptForResearchConfig(mp)
	if err != nil {
		t.Fatalf("expected no error after retry, got %v", err)
	}
	if cfg.MaxResearcherIterations != 3 {
		t.Errorf("expected max iterations 3, got %d", cfg.MaxResearcherIterations)
	}
	if cfg.MaxConcurrentResearchers != 3 {
		t.Errorf("expected max concurrent researchers 3, got %d", cfg.MaxConcurrentResearchers)
	}
}

func TestPromptForResearchConfig_ZeroIterations(t *testing.T) {
	mp := &mockPrompter{
		inputs: []string{"topic", "/results", "0", "5", "3"},
	}
	cfg, err := promptForResearchConfig(mp)
	if err != nil {
		t.Fatalf("expected no error after retry, got %v", err)
	}
	if cfg.MaxResearcherIterations != 5 {
		t.Errorf("expected max iterations 5, got %d", cfg.MaxResearcherIterations)
	}
	if cfg.MaxConcurrentResearchers != 3 {
		t.Errorf("expected max concurrent researchers 3, got %d", cfg.MaxConcurrentResearchers)
	}
}

func TestPromptForResearchConfig_NegativeConcurrent(t *testing.T) {
	mp := &mockPrompter{
		inputs: []string{"topic", "/results", "15", "-1", "2"},
	}
	cfg, err := promptForResearchConfig(mp)
	if err != nil {
		t.Fatalf("expected no error after retry, got %v", err)
	}
	if cfg.MaxResearcherIterations != 15 {
		t.Errorf("expected max iterations 15, got %d", cfg.MaxResearcherIterations)
	}
	if cfg.MaxConcurrentResearchers != 2 {
		t.Errorf("expected max concurrent researchers 2, got %d", cfg.MaxConcurrentResearchers)
	}
}

// TestPromptForResearchConfig_WithNewline tests that input with a trailing
// newline (as produced by bufio.Reader.ReadString) is handled correctly.
// Without stripping whitespace, the newline would cause strconv.Atoi to fail
// and the prompt would incorrectly report "Invalid input.".
func TestPromptForResearchConfig_WithNewline(t *testing.T) {
	mp := &mockPrompter{
		inputs: []string{"topic", "/results", "3\n", "2\n"},
	}
	cfg, err := promptForResearchConfig(mp)
	if err != nil {
		t.Fatalf("expected no error after retry, got %v", err)
	}
	if cfg.MaxResearcherIterations != 3 {
		t.Errorf("expected max iterations 3, got %d", cfg.MaxResearcherIterations)
	}
	if cfg.MaxConcurrentResearchers != 2 {
		t.Errorf("expected max concurrent researchers 2, got %d", cfg.MaxConcurrentResearchers)
	}
}

func TestPromptForResearchConfig_ParseError(t *testing.T) {
	mp := &mockPrompter{
		inputs: []string{"topic", "/results", "not_a_number"},
	}
	_, err := promptForResearchConfig(mp)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to input max researcher iterations") {
		t.Errorf("expected input error, got %v", err)
	}
}
