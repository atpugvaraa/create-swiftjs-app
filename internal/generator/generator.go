package generator

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/atpugvaraa/create-swiftjs-app/internal/downloader"
	"github.com/atpugvaraa/create-swiftjs-app/internal/extractor"
	"github.com/atpugvaraa/create-swiftjs-app/internal/network"
	"github.com/atpugvaraa/create-swiftjs-app/internal/templates"
)

// Version is set at build time via -ldflags
var Version = "dev"

func Generate(projectName string, templateVersion string) error {
	owner := "atpugvaraa"
	templateRepo := "swiftjs-templates"
	runtimeRepo := "swiftjs-runtime-next"

	template := templates.Starter

	tempArchive := "template.tar.gz"
	tempDir := ".swiftjs-temp"

	// Resolve template version
	resolvedTag := templateVersion
	if resolvedTag == "" {
		tag, err := network.FetchLatestTag(owner, templateRepo)
		if err != nil {
			fmt.Println("⚠️  Could not fetch latest tag from GitHub. Using backup URL.")
			template.URL = template.BackupURL
			resolvedTag = "v0.1.0" // fallback version for config
		} else {
			resolvedTag = tag
			template.URL = "https://github.com/" + owner + "/" + templateRepo + "/archive/refs/tags/" + tag + ".tar.gz"
		}
	} else {
		template.URL = "https://github.com/" + owner + "/" + templateRepo + "/archive/refs/tags/" + resolvedTag + ".tar.gz"
	}

	err := downloader.Download(template.URL, tempArchive)
	if err != nil {
		return err
	}

	defer os.Remove(tempArchive)
	defer os.RemoveAll(tempDir)

	err = extractor.Extract(tempArchive, tempDir)
	if err != nil {
		return err
	}

	rootDir, err := findExtractedRoot(tempDir)
	if err != nil {
		return err
	}

	templatePath := filepath.Join(rootDir, template.Path)

	err = copyDir(templatePath, projectName)
	if err != nil {
		return err
	}

	err = updatePackageName(projectName)
	if err != nil {
		return err
	}

	// Resolve runtime version for the config lockfile
	runtimeTag, runtimeErr := network.FetchLatestTag(owner, runtimeRepo)
	if runtimeErr != nil {
		runtimeTag = "v0.1.0" // fallback
	}

	// Write swiftjs.config.json
	err = writeConfig(projectName, resolvedTag, runtimeTag)
	if err != nil {
		fmt.Println("⚠️  Could not write swiftjs.config.json:", err)
		// Non-fatal — the project still works without it
	}

	err = installDependencies(projectName)
	if err != nil {
		return err
	}

	fmt.Println()
	fmt.Println("SwiftJS app created successfully.")
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("  cd", projectName)
	fmt.Println("  bun dev")

	return nil
}

// writeConfig creates the swiftjs.config.json lockfile in the project root.
// This file is read by `swiftjs run` to maintain version compatibility.
func writeConfig(projectName string, templateTag string, runtimeTag string) error {
	config := map[string]interface{}{
		"name": filepath.Base(projectName),
		"versions": map[string]string{
			"template":           templateTag,
			"runtime":            runtimeTag,
			"create_swiftjs_app": Version,
		},
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	configPath := filepath.Join(projectName, "swiftjs.config.json")
	return os.WriteFile(configPath, data, 0644)
}

func findExtractedRoot(tempDir string) (string, error) {
	entries, err := os.ReadDir(tempDir)
	if err != nil {
		return "", err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			return filepath.Join(tempDir, entry.Name()), nil
		}
	}

	return "", fmt.Errorf("could not find extracted template root")
}

func copyDir(src string, dest string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		targetPath := filepath.Join(dest, relPath)

		if info.IsDir() {
			return os.MkdirAll(targetPath, info.Mode())
		}

		return copyFile(path, targetPath)
	})
}

func copyFile(src string, dest string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)

	return err
}

func updatePackageName(projectName string) error {
	packageJSONPath := filepath.Join(projectName, "package.json")

	data, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return err
	}

	var pkg map[string]interface{}

	err = json.Unmarshal(data, &pkg)
	if err != nil {
		return err
	}

	pkg["name"] = projectName

	updated, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(packageJSONPath, updated, 0644)
}

func installDependencies(projectName string) error {
	fmt.Println("Installing dependencies...")

	cmd := exec.Command("bun", "install")
	cmd.Dir = projectName

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		return err
	}

	fmt.Println("Updating browser mappings...")
	cmd2 := exec.Command("bunx", "update-browserslist-db@latest")
	cmd2.Dir = projectName
	cmd2.Stdout = os.Stdout
	cmd2.Stderr = os.Stderr

	return cmd2.Run()
}
