package testfiles

import (
	"fmt"
	"go-reloaded/tree"
	"testing"
)

func TestArticle(t *testing.T) {
	tests := []string{
		"There is no greater agony than bearing a untold story inside you.",
	}

	for _, t := range tests {
		result := tree.Article(t)
		fmt.Println("Input :", t)
		fmt.Println("Output:", result)
		fmt.Println()
	}
}