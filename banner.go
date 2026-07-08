package main


import (
	"fmt"
	"os"
	"strings"
)

// ASCII range and character block dimensions
const (
	asciiStart = 32
	asciiCount = 95
	charHeight = 8
)

// loadBanner reads a banner file and maps each ASCII character to its 8-line art block
func loadBanner(fileName string)(map[rune][]string, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, fmt.Errorf("Error reading file: %w", err)
	}

	content := string(data)

	// normalize Windows line endings to Unix
	content = strings.ReplaceAll(content, "\r\n", "\n")

	lines := strings.Split(content, "\n")

	// file is completely empty
	if len(content) == 0 || len(lines) == 1 && lines[0] == "" {
		return nil, fmt.Errorf("Empty file")
	}

	// file exists but is missing lines
	if len(lines) < 855 {
		return nil, fmt.Errorf("Incomplete ascci, expected 855 lines, but got %d lines", len(lines))
	}

	// map each rune to its 8-line art block
	banner := make(map[rune][]string, asciiCount)
	for i := 0; i < asciiCount; i++ {
		start := i * 9 + 1
		end := start + charHeight

		//Detect empty lines withinn a charactere block(skip line 0, its the separator)
		charLines := lines[start : end]
		for j, line := range charLines {
			if line == "" && j > 0 {
				//Line 0 is intentionally blank as a separator
				return nil, fmt.Errorf("banner file is Incomplete empty line found in charater bllock %d, line %d", i + asciiStart, j)
			}
		}
		banner[rune(i + asciiStart)] = charLines
	}
	return banner, nil
}