package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . input.txt output.txt")

		return
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("error handling file:", err)
		return
	}

	result := Processed(string(data))

	err = os.WriteFile(os.Args[2], []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing file", err)
	}
	fmt.Println("Processing complete. Output written to", os.Args[2])
}