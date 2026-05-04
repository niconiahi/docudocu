package registry

import (
	"path/filepath"
	"testing"
)

func TestRegistry_LicensePath(t *testing.T) {
	path, error := get_license_path()
	if error != nil {
		t.Fatalf("license path failed: %v", error)
	}

	if filepath.Base(path) != "license.key" {
		t.Errorf("expected license.key, got %s", filepath.Base(path))
	}
}
