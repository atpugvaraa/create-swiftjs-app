package main

import (
	"embed"
	"flag"
	"fmt"
	"github.com/atpugvaraa/create-swiftjs-app/internal/generator"
	"os"
	"path/filepath"
)

//go:embed templates/*
var templateFS embed.FS

func main() {
	// Command Router
	if len(os.Args) < 2 || os.Args[1] != "new" {
		printUsage()
		os.Exit(1)
	}

	// Parse 'new' command
	newCmd := flag.NewFlagSet("new", flag.ExitOnError)
	var templateName string
	newCmd.StringVar(&templateName, "template", "starter", "The template to use")

	// Parse flags starting from index 2
	newCmd.Parse(os.Args[2:])

	// Get output directory (positional arg after flags)
	args := newCmd.Args()
	if len(args) < 1 {
		fmt.Println("❌ Error: Output directory required")
		os.Exit(1)
	}
	targetPath := args[0]

	// Run Generator
	scaffolder := generator.Scaffolder{Templates: templateFS}
	absPath, _ := filepath.Abs(targetPath)

	fmt.Printf("🚀 Scaffolding '%s' in %s...\n", templateName, absPath)
	err := scaffolder.Create(absPath, templateName)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: create-swiftjs-app new <output-dir> [--template <name>]")
}
