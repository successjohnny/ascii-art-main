package main

import (
	"fmt"
)

func validateInput(input string) error {
	for _, ch := range input {
		if (ch < ' ' || ch > '~') && ch != 0 {
			return fmt.Errorf("%c is an unsupported ascii character", ch)
		}
	}
	return nil
}
