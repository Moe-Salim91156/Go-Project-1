package analyzer

import (
	"testing"
)

func TestAnalyzeLines(t *testing.T) {
	lines := []string{
		"ERROR: something failed",
		"normal line",
		"",
	}

	stats := AnalyzeLines(lines)

	if stats.Total != 3 {
		t.Errorf("expected total 3, got %d", stats.Total)
	}
	if stats.Errors != 1 {
		t.Errorf("expected errors 1, got %d", stats.Errors)
	}
	if stats.Empty != 1 {
		t.Errorf("expected empty 1, got %d", stats.Empty)
	}
}
