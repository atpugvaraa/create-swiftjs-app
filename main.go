package main

import (
	"fmt"
	"os"

	"github.com/atpugvaraa/create-swiftjs-app/internal/generator"
)

func main() {
	args := os.Args

	if len(args) < 3 {
		fmt.Println("Usage:")
		fmt.Println("  create-swiftjs-app new <project-name>")
		os.Exit(1)
	}

	command := args[1]
	projectName := args[2]

	switch command {
	case "new":
		err := generator.Generate(projectName)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}

	default:
		fmt.Println("Unknown command:", command)
		os.Exit(1)
	}
}
