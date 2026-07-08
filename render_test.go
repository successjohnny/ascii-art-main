package main

import (
	"testing"
)

func TestRenderInput(t *testing.T) {
	mockBanner := map[rune][]string{
		'H': {"█ █", "███", "█ █", "   ", "   ", "   ", "   ", "   "},
		'i': {" █ ", "   ", " █ ", " █ ", " █ ", "   ", "   ", "   "},
	}

	t.Run("Render single character row compilation", func(t *testing.T) {
		got := renderInput("Hi", mockBanner)

		// We expect an array of 8 strings
		if len(got) != 8 {
			t.Fatalf("Expected 8 vertical lines, got %d", len(got))
		}

		// Check if the first row correctly concatenated "█ █" and " █ "
		expectedFirstRow := "█ █ █ "
		if got[0] != expectedFirstRow {
			t.Errorf("Row 0 formatting mismatch: got %q, want %q", got[0], expectedFirstRow)
		}
	})
}