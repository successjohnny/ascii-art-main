package main

import (
	"testing"
)

func TestGenerateInput(t *testing.T) {
	// Create minimal single character mock canvas mappings matching your map signature
	mockBanner := map[rune][]string{
		'A': {
			"  A  ",
			" A A ",
			"AAAAA",
			"A   A",
			"A   A",
			"     ",
			"     ",
			"     ",
		},
	}

	t.Run("Generate output validation", func(t *testing.T) {
		output := GenerateInput("A", mockBanner)
		if len(output) == 0 {
			t.Errorf("Expected structured output string matrix, got empty")
		}
	})

	t.Run("Empty parameter fallback", func(t *testing.T) {
		output := GenerateInput("", mockBanner)
		if output != "" {
			t.Errorf("Expected empty return payload for empty input string, got: %q", output)
		}
	})
}