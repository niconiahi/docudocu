package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/license"
	"github.com/niconiahi/docudocu/internal/lockfile"
	"github.com/niconiahi/docudocu/internal/source"
	"github.com/niconiahi/docudocu/internal/storage"
	"github.com/niconiahi/docudocu/internal/targets"
	"github.com/niconiahi/docudocu/internal/version"
)

func Sync(args []string) {
	if error := license.RequireLicense(); error != nil {
		fmt.Fprintln(os.Stderr, error)
		os.Exit(1)
	}

	// Check Ollama is running before doing anything
	ollama := embedding.NewOllamaClient()
	if error := ollama.Ping(context.Background()); error != nil {
		fmt.Fprintln(os.Stderr, "Ollama is not running!")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Start Ollama first:")
		fmt.Fprintln(os.Stderr, "  ollama serve")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Then pull the embedding model:")
		fmt.Fprintf(os.Stderr, "  ollama pull %s\n", ollama.Model())
		os.Exit(1)
	}

	// Check embedding model is available
	has_model, error := ollama.HasModel(context.Background(), ollama.Model())
	if error != nil {
		fmt.Fprintf(os.Stderr, "Failed to check Ollama models: %v\n", error)
		os.Exit(1)
	}
	if !has_model {
		fmt.Fprintf(os.Stderr, "Embedding model not found!\n")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Pull the model first:")
		fmt.Fprintf(os.Stderr, "  ollama pull %s\n", ollama.Model())
		os.Exit(1)
	}

	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: docudocu sync <package.json>")
		fmt.Fprintln(os.Stderr, "Example: docudocu sync ./package.json")
		os.Exit(1)
	}

	package_json_path := args[0]

	// Verify package.json exists
	if _, error := os.Stat(package_json_path); os.IsNotExist(error) {
		fmt.Fprintf(os.Stderr, "package.json not found: %s\n", package_json_path)
		os.Exit(1)
	}

	// Get absolute path
	package_json_path, _ = filepath.Abs(package_json_path)

	// Find lockfile
	lockfile_path, error := find_lockfile(filepath.Dir(package_json_path))
	if error != nil {
		fmt.Fprintln(os.Stderr, error)
		os.Exit(1)
	}

	// Parse package.json
	packages, error := lockfile.ParsePackageJSON(package_json_path)
	if error != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse package.json: %v\n", error)
		os.Exit(1)
	}

	// Parse lockfile
	lock, error := lockfile.ParsePnpmLock(lockfile_path)
	if error != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse pnpm-lock.yaml: %v\n", error)
		os.Exit(1)
	}

	// Find supported libraries
	type supported_lib struct {
		target  targets.Target
		version string
	}
	var supported []supported_lib

	for _, package_name := range packages {
		target, found := targets.GetByPackageName(package_name)
		if !found {
			continue
		}

		version_number, error := lock.GetVersion(package_name)
		if error != nil {
			fmt.Fprintf(os.Stderr, "Warning: %s found in package.json but not in lockfile\n", package_name)
			continue
		}

		supported = append(supported, supported_lib{target: target, version: version_number})
	}

	if len(supported) == 0 {
		fmt.Println("No supported libraries found in this project.")
		fmt.Println("Supported: svelte, @sveltejs/kit")
		return
	}

	// Display found libraries
	fmt.Printf("Found %d supported libraries:\n", len(supported))
	for _, lib := range supported {
		fmt.Printf("  %s@%s\n", lib.target.PackageName, lib.version)
	}
	fmt.Println()

	// Sync each library
	for _, lib := range supported {
		sync_library(lib.target, lib.version)
	}

	fmt.Println("Sync complete!")
}

func find_lockfile(dir string) (string, error) {
	path := filepath.Join(dir, "pnpm-lock.yaml")
	if _, error := os.Stat(path); error == nil {
		abs_path, _ := filepath.Abs(path)
		return abs_path, nil
	}
	return "", fmt.Errorf("pnpm-lock.yaml not found in %s", dir)
}

func sync_library(target targets.Target, version_number string) {
	fmt.Printf("Syncing %s@%s...\n", target.PackageName, version_number)

	// Check if already downloaded
	if version.Exists(target.ID, version_number) {
		fmt.Println("  Already downloaded")
	} else {
		// Download
		fmt.Print("  Downloading... ")
		docs_dir := storage.VersionDocsDir(target.ID, version_number)
		result, error := source.FetchGitHub(target, version_number, docs_dir)
		if error != nil {
			fmt.Printf("failed: %v\n", error)
			return
		}

		_, error = version.Create(target.ID, version_number, result)
		if error != nil {
			fmt.Printf("failed to save: %v\n", error)
			return
		}

		error = version.SetCurrent(target.ID, version_number)
		if error != nil {
			fmt.Printf("failed to set current: %v\n", error)
			return
		}

		fmt.Println("done")
	}

	// Index
	fmt.Print("  Indexing... ")
	error := run_indexing_pipeline(target, version_number)
	if error != nil {
		fmt.Printf("failed: %v\n", error)
		return
	}
	fmt.Println("done")
	fmt.Println()
}
