package version

import (
	"os"
	"testing"
	"time"

	"github.com/niconiahi/docudocu/internal/source"
)

func TestCreate(t *testing.T) {
	temp_dir := t.TempDir()
	os.Setenv("DOCUDOCU_DATA_DIR", temp_dir)
	defer os.Unsetenv("DOCUDOCU_DATA_DIR")

	result := &source.Result{
		ContentHash: "abc123",
		FetchedAt:   time.Now().UTC(),
		URL:         "https://github.com/sveltejs/svelte/archive/refs/tags/svelte@5.48.5.tar.gz",
		SizeBytes:   1024,
		DocsPath:    "/tmp/docs",
	}

	version, error := Create("svelte", "5.48.5", result)
	if error != nil {
		t.Fatalf("Create failed: %v", error)
	}

	if version.Target != "svelte" {
		t.Errorf("expected target svelte, got %s", version.Target)
	}
	if version.Version != "5.48.5" {
		t.Errorf("expected version 5.48.5, got %s", version.Version)
	}
	if version.ContentHash != "abc123" {
		t.Errorf("expected hash abc123, got %s", version.ContentHash)
	}
}

func TestExists(t *testing.T) {
	temp_dir := t.TempDir()
	os.Setenv("DOCUDOCU_DATA_DIR", temp_dir)
	defer os.Unsetenv("DOCUDOCU_DATA_DIR")

	if Exists("svelte", "5.48.5") {
		t.Error("expected version to not exist")
	}

	result := &source.Result{
		ContentHash: "abc123",
		FetchedAt:   time.Now().UTC(),
		URL:         "https://example.com",
		SizeBytes:   1024,
		DocsPath:    "/tmp/docs",
	}

	_, error := Create("svelte", "5.48.5", result)
	if error != nil {
		t.Fatalf("Create failed: %v", error)
	}

	if !Exists("svelte", "5.48.5") {
		t.Error("expected version to exist")
	}
}

func TestGet(t *testing.T) {
	temp_dir := t.TempDir()
	os.Setenv("DOCUDOCU_DATA_DIR", temp_dir)
	defer os.Unsetenv("DOCUDOCU_DATA_DIR")

	version, error := Get("svelte", "5.48.5")
	if error != nil {
		t.Fatalf("Get failed: %v", error)
	}
	if version != nil {
		t.Error("expected nil version for non-existent")
	}

	result := &source.Result{
		ContentHash: "abc123",
		FetchedAt:   time.Now().UTC(),
		URL:         "https://example.com",
		SizeBytes:   1024,
		DocsPath:    "/tmp/docs",
	}

	_, error = Create("svelte", "5.48.5", result)
	if error != nil {
		t.Fatalf("Create failed: %v", error)
	}

	version, error = Get("svelte", "5.48.5")
	if error != nil {
		t.Fatalf("Get failed: %v", error)
	}
	if version == nil {
		t.Fatal("expected version to exist")
	}
	if version.Version != "5.48.5" {
		t.Errorf("expected version 5.48.5, got %s", version.Version)
	}
}

func TestSetCurrentAndGetCurrent(t *testing.T) {
	temp_dir := t.TempDir()
	os.Setenv("DOCUDOCU_DATA_DIR", temp_dir)
	defer os.Unsetenv("DOCUDOCU_DATA_DIR")

	result := &source.Result{
		ContentHash: "abc123",
		FetchedAt:   time.Now().UTC(),
		URL:         "https://example.com",
		SizeBytes:   1024,
		DocsPath:    "/tmp/docs",
	}

	_, error := Create("svelte", "5.48.5", result)
	if error != nil {
		t.Fatalf("Create failed: %v", error)
	}

	error = SetCurrent("svelte", "5.48.5")
	if error != nil {
		t.Fatalf("SetCurrent failed: %v", error)
	}

	current, error := GetCurrent("svelte")
	if error != nil {
		t.Fatalf("GetCurrent failed: %v", error)
	}
	if current == nil {
		t.Fatal("expected current version")
	}
	if current.Version != "5.48.5" {
		t.Errorf("expected current version 5.48.5, got %s", current.Version)
	}
}

func TestList(t *testing.T) {
	temp_dir := t.TempDir()
	os.Setenv("DOCUDOCU_DATA_DIR", temp_dir)
	defer os.Unsetenv("DOCUDOCU_DATA_DIR")

	versions, error := List("svelte")
	if error != nil {
		t.Fatalf("List failed: %v", error)
	}
	if len(versions) != 0 {
		t.Errorf("expected empty list, got %d versions", len(versions))
	}

	result := &source.Result{
		ContentHash: "abc123",
		FetchedAt:   time.Now().UTC(),
		URL:         "https://example.com",
		SizeBytes:   1024,
		DocsPath:    "/tmp/docs",
	}

	_, error = Create("svelte", "5.48.5", result)
	if error != nil {
		t.Fatalf("Create failed: %v", error)
	}

	result.ContentHash = "def456"
	_, error = Create("svelte", "5.47.0", result)
	if error != nil {
		t.Fatalf("Create failed: %v", error)
	}

	versions, error = List("svelte")
	if error != nil {
		t.Fatalf("List failed: %v", error)
	}
	if len(versions) != 2 {
		t.Errorf("expected 2 versions, got %d", len(versions))
	}
}
