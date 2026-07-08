package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Println("Usage: go run . [STRING][BANNER]")
		fmt.Println("Available banner: standard, shadow, thinkertoy")
		return
	}

	input := os.Args[1]

	bannerName := "standard" // Default banner if none is provided

	//if a banner argument is passed, capture it
	if len(os.Args) == 3 {
		bannerName = os.Args[2]
	}

	//Clean extension formatting
	bannerName = strings.TrimSuffix(bannerName, ".txt")

	//Sanitize against path traversal attecks
	safeBannerName := filepath.Base(bannerName)

	// Reconstruct the final file path with the forced .txt extension
	bannerFile := filepath.Join(".", safeBannerName+".txt")

	if err := validateInput(input); err != nil {
		fmt.Printf("Error %v\n", err)
		os.Exit(1)
	}

	bannerLines, err := loadBanner(bannerFile)
	if err != nil {
		fmt.Printf("Error %v\n", err)
		os.Exit(1)
	}
	fmt.Print(GenerateInput(input, bannerLines))
}