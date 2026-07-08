package main

import (
	"strings"
)

// RenderInput builds the 8-line ASCII art representation for a single word
func renderInput(input string, banner map[rune][]string) []string {
	var res strings.Builder

	var result []string

	for i := 0; i < 8; i++ {
		for _, r := range input {
			lines, ok := banner[r]
			if !ok {
				continue
			}
			//Guard against character blocks shorter than expected
			if i < len(lines) {
				res.WriteString(lines[i])
			}
		}
		// Store completed row and reset for the next
		result = append(result, res.String())
		res.Reset()
	}
	return result
}