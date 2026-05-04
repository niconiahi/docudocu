package license

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	test_key := "test.key"

	error := Save(test_key)
	if error != nil {
		t.Fatalf("Save failed: %v", error)
	}

	loaded_key, error := Load()
	if error != nil {
		t.Fatalf("Load failed: %v", error)
	}

	if loaded_key != test_key {
		t.Errorf("expected %q, got %q", test_key, loaded_key)
	}
}

func TestLoad_NoFile(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	_, error := Load()
	if !os.IsNotExist(error) {
		t.Errorf("expected not exist error, got %v", error)
	}
}

func TestStoragePath(t *testing.T) {
	path, error := StoragePath()
	if error != nil {
		t.Fatalf("StoragePath failed: %v", error)
	}

	if filepath.Base(path) != "license.key" {
		t.Errorf("expected license.key, got %s", filepath.Base(path))
	}
}

func TestGetActiveLicense_Valid(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	error := Save(VALID_LICENSE_KEY)
	if error != nil {
		t.Fatalf("Save failed: %v", error)
	}

	license, error := GetActiveLicense()
	if error != nil {
		t.Fatalf("GetActiveLicense failed: %v", error)
	}

	if license.Email != "test@example.com" {
		t.Errorf("expected test@example.com, got %s", license.Email)
	}
}
