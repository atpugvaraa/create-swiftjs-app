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
		fmt.Println("  create-swiftjs-app new <project-name> [--template-version <tag>]")
		os.Exit(1)
	}

	command := args[1]
	projectName := args[2]

	switch command {
	case "new":
		// Parse optional --template-version flag
		templateVersion := ""
		for i, arg := range args {
			if arg == "--template-version" && i+1 < len(args) {
				templateVersion = args[i+1]
			}
		}

		err := generator.Generate(projectName, templateVersion)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}

	default:
		fmt.Println("Unknown command:", command)
		os.Exit(1)
	}
}
