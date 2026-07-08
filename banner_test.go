package main

import (
	"os"
	"strings"
	"testing"
)

func TestLoadBanner(t *testing.T) {
	t.Run("Valid file loading validation", func(t *testing.T) {
		// Mock data simulating exactly 855 lines where each character block has 9 lines 
		var sb strings.Builder
		for i := 0; i < 95; i++ {
			sb.WriteString("\n") // Prefix blank spacer line
			for j := 0; j < 8; j++ {
				sb.WriteString("[text]\n")
			}
		}
		
		tmpFile, err := os.CreateTemp("", "mock_banner_*.txt")
		if err != nil {
			t.Fatalf("Failed to create temp file: %v", err)
		}
		defer os.Remove(tmpFile.Name())

		if _, err := tmpFile.WriteString(sb.String()); err != nil {
			t.Fatalf("Failed to write mock data: %v", err)
		}
		tmpFile.Close()

		_, err = loadBanner(tmpFile.Name())
		if err != nil {
			t.Errorf("loadBanner() returned an unexpected parsing error: %v", err)
		}
	})

	t.Run("Missing file error handling", func(t *testing.T) {
		_, err := loadBanner("missing_banner_file_xyz.txt")
		if err == nil {
			t.Error("Expected an error for non-existent file path, but returned nil")
		}
	})
}