//go:build integration

package source

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/niconiahi/docudocu/internal/targets"
)

func TestFetchGitHub_Integration(t *testing.T) {
	output_dir := filepath.Join("..", "..", "test_output")
	os.RemoveAll(output_dir)
	os.MkdirAll(output_dir, 0755)

	target, error := targets.Get("svelte")
	if error != nil {
		t.Fatalf("failed to get target: %v", error)
	}

	version := "5.16.0"
	dest_dir := filepath.Join(output_dir, "svelte", version, "documentation")

	t.Logf("Fetching %s@%s from GitHub...", target.Name, version)

	result, error := FetchGitHub(target, version, dest_dir)
	if error != nil {
		t.Fatalf("FetchGitHub failed: %v", error)
	}

	t.Logf("Downloaded %.2f MB", float64(result.SizeBytes)/1024/1024)
	t.Logf("Content hash: %s", result.ContentHash)
	t.Logf("URL: %s", result.URL)
	t.Logf("Docs path: %s", result.DocsPath)

	if _, error := os.Stat(dest_dir); os.IsNotExist(error) {
		t.Fatalf("docs directory not created: %s", dest_dir)
	}

	entries, error := os.ReadDir(dest_dir)
	if error != nil {
		t.Fatalf("failed to read docs directory: %v", error)
	}

	t.Logf("Extracted %d items:", len(entries))
	for _, entry := range entries {
		t.Logf("  - %s", entry.Name())
	}

	if len(entries) == 0 {
		t.Fatal("no documentation files extracted")
	}

	t.Logf("Results stored in: %s", output_dir)
}
