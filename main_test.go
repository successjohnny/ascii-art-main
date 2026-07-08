package main

import (
	"os"
	"testing"
)

func TestMainFunctionArgsCheck(t *testing.T) {
	// Save original args to restore them later
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	t.Run("Main exits or prints usage gracefully with no args", func(t *testing.T) {
		// Simulate running just: go run .
		os.Args = []string{"cmd"}
		
		main() 
	})
}