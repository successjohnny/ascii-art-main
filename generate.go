package main

import (
	"strings"
)

// GenerateInput builds the full ASCII art output for the given input string
func GenerateInput(input string, banner map[rune][]string) string {
	var build strings.Builder

	if input == "" {
		return ""
	}

	split := SplitInput(input)

	// check if every segment is empty (input is all newlines)
	allempty := true
	for i := 0; i < len(split); i++ {
		if split[i] != "" {
			allempty = false
		}
	}

	// input is only newlines — output one newline per separator
	if allempty {
		for i := 0; i < len(split)-1; i++ {
			build.WriteString("\n")
		}
		return build.String()
	}

	for _, word := range split {
		if word == "" {
			build.WriteString("\n")
			continue
		}

		// render each word and write its 8 lines to the builder
		result := renderInput(word, banner)
		for _, line := range result {
			build.WriteString(line)
			build.WriteByte('\n')
		}
	}
	return build.String()
}