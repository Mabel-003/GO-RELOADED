package main

import (
	"fmt"
	"go-reloaded/tree"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("use: main.go, sample.txt, result.txt")
		return
	}

	sample := os.Args[1]
	result := os.Args[2]

	data, err := os.ReadFile(sample)
	if err != nil {
		fmt.Println("Error reading the file")
		return
	}

	text := string(data)
	processedText := tree.Article(
		tree.ForPunc(
			tree.CaseSensitive(
				tree.HandleHexAndBin(text))))


	err = os.WriteFile(result, []byte(processedText), 0644)
	if err != nil {
		fmt.Println("Error writing the file")
		return
	}

	//fmt.Println("done successfully")
}
