package testfiles

import (
	"fmt"
	"go-reloaded/tree"
	"testing"
)

func TestCaseSensitive(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"it (cap) was the best of times", "It was the best of times"},
		{"it was the worst of times (up)", "it was the worst of TIMES"},
		{"IT WAS THE (low, 3) winter of despair", "it was the winter of despair"},
		{"it was the age of foolishness (cap, 6) ", "It Was The Age Of Foolishness"},
	}

	for _, test := range tests {
		result := tree.CaseSensitive(test.input)
		if result != test.expected {
			t.Errorf("Input: %s, Expected: %s, Got: %s", test.input, test.expected, result)
		}
		fmt.Println("Input :", test.input)
		fmt.Println("Output:", result)
		fmt.Println()
	}
}