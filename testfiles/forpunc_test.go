package testfiles

import (
	"fmt"
	"go-reloaded/tree"
	"testing"
)

func TestForPunc(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hi , my ! name : is ; ' Mabel ' what is yours ?!", "hi, my! name: is; 'Mabel' what is yours?!"},
	}

	for _, test := range tests {
		result := tree.ForPunc(test.input)
		if result != test.expected {
			t.Errorf("Input: %q, Expected: %q, Got: %q", test.input, test.expected, result)
		}
		fmt.Println("Input :", test.input)
		fmt.Println("Output:", result)
		fmt.Println()
	}
}
