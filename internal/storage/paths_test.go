package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDataDir_Default(t *testing.T) {
	os.Unsetenv("DOCUDOCU_DATA_DIR")

	data_dir := DataDir()
	if !strings.HasSuffix(data_dir, ".docudocu") {
		t.Errorf("expected path ending in .docudocu, got %s", data_dir)
	}
}

func TestDataDir_EnvOverride(t *testing.T) {
	custom_dir := "/custom/path"
	os.Setenv("DOCUDOCU_DATA_DIR", custom_dir)
	defer os.Unsetenv("DOCUDOCU_DATA_DIR")

	data_dir := DataDir()
	if data_dir != custom_dir {
		t.Errorf("expected %s, got %s", custom_dir, data_dir)
	}
}

func TestTargetDir(t *testing.T) {
	os.Unsetenv("DOCUDOCU_DATA_DIR")

	target_dir := TargetDir("svelte")
	if !strings.Contains(target_dir, "targets") {
		t.Errorf("expected path containing targets, got %s", target_dir)
	}
	if !strings.HasSuffix(target_dir, "svelte") {
		t.Errorf("expected path ending in svelte, got %s", target_dir)
	}
}

func TestVersionsDir(t *testing.T) {
	os.Unsetenv("DOCUDOCU_DATA_DIR")

	versions_dir := VersionsDir("svelte")
	if !strings.HasSuffix(versions_dir, "versions") {
		t.Errorf("expected path ending in versions, got %s", versions_dir)
	}
}

func TestVersionDir(t *testing.T) {
	os.Unsetenv("DOCUDOCU_DATA_DIR")

	version_dir := VersionDir("svelte", "5.48.5")
	if !strings.HasSuffix(version_dir, "5.48.5") {
		t.Errorf("expected path ending in 5.48.5, got %s", version_dir)
	}
}

func TestCurrentVersionDir(t *testing.T) {
	os.Unsetenv("DOCUDOCU_DATA_DIR")

	current_dir := CurrentVersionDir("svelte")
	if !strings.HasSuffix(current_dir, "current") {
		t.Errorf("expected path ending in current, got %s", current_dir)
	}
}

func TestVersionDocsDir(t *testing.T) {
	os.Unsetenv("DOCUDOCU_DATA_DIR")

	docs_dir := VersionDocsDir("svelte", "5.48.5")
	if !strings.HasSuffix(docs_dir, "documentation") {
		t.Errorf("expected path ending in documentation, got %s", docs_dir)
	}
}

func TestVersionMetaPath(t *testing.T) {
	os.Unsetenv("DOCUDOCU_DATA_DIR")

	meta_path := VersionMetaPath("svelte", "5.48.5")
	if !strings.HasSuffix(meta_path, "meta.json") {
		t.Errorf("expected path ending in meta.json, got %s", meta_path)
	}
}

func TestIndexDir(t *testing.T) {
	os.Unsetenv("DOCUDOCU_DATA_DIR")

	index_dir := IndexDir("svelte")
	if !strings.Contains(index_dir, "indexes") {
		t.Errorf("expected path containing indexes, got %s", index_dir)
	}
}

func TestDBPath(t *testing.T) {
	os.Unsetenv("DOCUDOCU_DATA_DIR")

	db_path := DBPath()
	if filepath.Base(db_path) != "docudocu.sqlite" {
		t.Errorf("expected docudocu.sqlite, got %s", filepath.Base(db_path))
	}
}

func TestEnsureDataDirs(t *testing.T) {
	temp_dir := t.TempDir()
	os.Setenv("DOCUDOCU_DATA_DIR", temp_dir)
	defer os.Unsetenv("DOCUDOCU_DATA_DIR")

	error := EnsureDataDirs("svelte")
	if error != nil {
		t.Fatalf("EnsureDataDirs failed: %v", error)
	}

	versions_dir := VersionsDir("svelte")
	if _, error := os.Stat(versions_dir); os.IsNotExist(error) {
		t.Errorf("versions dir not created: %s", versions_dir)
	}

	index_dir := IndexDir("svelte")
	if _, error := os.Stat(index_dir); os.IsNotExist(error) {
		t.Errorf("index dir not created: %s", index_dir)
	}

	db_dir := filepath.Dir(DBPath())
	if _, error := os.Stat(db_dir); os.IsNotExist(error) {
		t.Errorf("db dir not created: %s", db_dir)
	}
}
