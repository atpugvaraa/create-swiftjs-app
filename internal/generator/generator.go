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
	"github.com/atpugvaraa/create-swiftjs-app/internal/templates"
)

func Generate(projectName string) error {
	template := templates.Starter

	tempArchive := "template.tar.gz"
	tempDir := ".swiftjs-temp"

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

	return cmd.Run()
}
