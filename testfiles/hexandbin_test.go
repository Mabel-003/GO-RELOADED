package testfiles

import (
	"fmt"
	"go-reloaded/tree"
	"testing"
)

func TestHandleHexAndBin(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Simply add 42 (hex) and 10 (bin) and you will see the result is 68.", "Simply add 66 and 2 and you will see the result is 68."},
	}

	for _, test := range tests {
		result := tree.HandleHexAndBin(test.input)
		if result != test.expected {
			t.Errorf("Input: %q, Expected: %q, Got: %q", test.input, test.expected, result)
		}
		fmt.Println("Input :", test.input)
		fmt.Println("Output:", result)
		fmt.Println()
	}
}