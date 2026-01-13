package main

import (
	"fmt"
	"os"

	"hls-validator/validator"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ Playlist is valid!")
}

func run() error {
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: hls-validator <file-or-url>")
	}

	return validator.Validate(os.Args[1])
}
