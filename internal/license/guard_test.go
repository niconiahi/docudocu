package license

import (
	"os"
	"testing"
)

func TestRequireLicense_Valid(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	error := Save(VALID_LICENSE_KEY)
	if error != nil {
		t.Fatalf("Save failed: %v", error)
	}

	error = RequireLicense()
	if error != nil {
		t.Errorf("expected no error, got %v", error)
	}
}

func TestRequireLicense_NoLicense(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	error := RequireLicense()
	if error != ErrorNoLicense {
		t.Errorf("expected ErrorNoLicense, got %v", error)
	}
}

func TestRequireLicense_InvalidLicense(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	error := Save("invalid.license")
	if error != nil {
		t.Fatalf("Save failed: %v", error)
	}

	error = RequireLicense()
	if error != ErrorNoLicense {
		t.Errorf("expected ErrorNoLicense, got %v", error)
	}
}
