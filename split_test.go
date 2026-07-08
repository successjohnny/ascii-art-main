package main

import (
	"reflect"
	"testing"
)

func TestSplitInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"Single line", "Hello", []string{"Hello"}},
		{"Two lines", "Hello\\nWorld", []string{"Hello", "World"}},
		{"Multiple consecutive newlines", "A\\n\\nB", []string{"A", "", "B"}},
		{"Trailing newline", "Hello\\n", []string{"Hello", ""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SplitInput(tt.input); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SplitInput() = %v, want %v", got, tt.want)
			}
		})
	}
}