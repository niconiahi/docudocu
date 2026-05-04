package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/niconiahi/docudocu/internal/license"
	"github.com/niconiahi/docudocu/internal/source"
	"github.com/niconiahi/docudocu/internal/storage"
	"github.com/niconiahi/docudocu/internal/targets"
	"github.com/niconiahi/docudocu/internal/version"
)

func Update(args []string) {
	if error := license.RequireLicense(); error != nil {
		fmt.Fprintln(os.Stderr, error)
		os.Exit(1)
	}

	force := false
	var target_version string

	for _, arg := range args {
		if arg == "--force" || arg == "-f" {
			force = true
		} else if !strings.HasPrefix(arg, "-") {
			target_version = arg
		}
	}

	if target_version == "" {
		fmt.Fprintln(os.Stderr, "Usage: docudocu update <target@version>")
		fmt.Fprintln(os.Stderr, "Example: docudocu update svelte@5.48.5")
		os.Exit(1)
	}

	target_id, version_number, error := targets.ParseTargetVersion(target_version)
	if error != nil {
		fmt.Fprintln(os.Stderr, error)
		os.Exit(1)
	}

	target, error := targets.Get(target_id)
	if error != nil {
		fmt.Fprintf(os.Stderr, "Unknown target: %s\n", target_id)
		os.Exit(1)
	}

	if version.Exists(target_id, version_number) && !force {
		fmt.Printf("Version %s@%s already exists.\n", target_id, version_number)
		fmt.Println("Use --force to re-download.")
		return
	}

	fmt.Printf("Fetching %s@%s from GitHub...\n", target.Name, version_number)

	docs_dir := storage.VersionDocsDir(target_id, version_number)
	result, error := source.FetchGitHub(target, version_number, docs_dir)
	if error != nil {
		fmt.Fprintf(os.Stderr, "Fetch failed: %v\n", error)
		os.Exit(1)
	}

	_, error = version.Create(target_id, version_number, result)
	if error != nil {
		fmt.Fprintf(os.Stderr, "Failed to save version: %v\n", error)
		os.Exit(1)
	}

	error = version.SetCurrent(target_id, version_number)
	if error != nil {
		fmt.Fprintf(os.Stderr, "Failed to set current version: %v\n", error)
		os.Exit(1)
	}

	size_mb := float64(result.SizeBytes) / 1024 / 1024
	fmt.Printf("✓ Downloaded %.1f MB\n", size_mb)
	fmt.Println("✓ Extracted documentation")
	fmt.Printf("✓ Version saved: %s@%s\n", target_id, version_number)
	fmt.Println()
	fmt.Printf("Run 'docudocu index %s@%s' to build the search index.\n", target_id, version_number)
}
