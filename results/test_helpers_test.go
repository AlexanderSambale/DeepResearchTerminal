package results_test

import (
	"strings"
	"testing"
)

func assertEqStr(t *testing.T, label string, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("[%s] got %q, want %q", label, got, want)
	}
}

func assertEqInt(t *testing.T, label string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("[%s] got %d, want %d", label, got, want)
	}
}

func assertContains(t *testing.T, got, sub string) {
	t.Helper()
	if !strings.Contains(got, sub) {
		t.Errorf("want %q in %q", sub, got)
	}
}

func assertNotContains(t *testing.T, got, sub string) {
	t.Helper()
	if strings.Contains(got, sub) {
		t.Errorf("unexpected %q in %q", sub, got)
	}
}

func assertNotEmpty(t *testing.T, s string) {
	t.Helper()
	if s == "" {
		t.Error("expected non-empty string")
	}
}

func assertNoConsecutiveHyphens(t *testing.T, s string) {
	t.Helper()
	if strings.Contains(s, "--") {
		t.Errorf("expected no consecutive hyphens, got %q", s)
	}
}
