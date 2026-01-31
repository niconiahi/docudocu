package license

import (
	"os"
	"path/filepath"
	"testing"
)

const VALID_KEY = "eyJjcmVhdGVkX2F0IjoiMjAyNi0wMS0yOFQwMDowOToyOFoiLCJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20ifQ==.lGcQzLOqzDCr3DNvBRxp3T18hyotGsVWYjnkPGULnL5dwHl9BOJDrxCzAQ9QeJkmBaI9at3956CXcWOt/xo1Cg=="
const LICENSE_EMAIL = "test@example.com"
const INVALID_KEY = "invalid.invalid"

func TestLicense_Valid(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	error := SaveKey(VALID_KEY)
	if error != nil {
		t.Fatalf("save failed: %v", error)
	}

	error = RequireKey()
	if error != nil {
		t.Errorf("expected no error, got %v", error)
	}
}

func TestLicense_NoLicense(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	error := RequireKey()
	if error != ErrorNoLicense {
		t.Errorf("Expected ErrorNoLicense, got: %v", error)
	}
}

func TestLicense_InvalidLicense(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	error := SaveKey(INVALID_KEY)
	if error != nil {
		t.Fatalf("save failed: %v", error)
	}

	error = RequireKey()
	if error != ErrorNoLicense {
		t.Fatalf("expected ErrorNoLicense, got: %v", error)
	}
}

func TestLicense_ValidKey(t *testing.T) {
	license, error := DecodeLicense(VALID_KEY)
	if error != nil {
		t.Fatalf("expected no error, got %v", error)
	}
	if license.Email != "test@example.com" {
		t.Errorf("expected email test@example.com, got %s", license.Email)
	}
	if license.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set ")
	}
}

func TestLicense_InvalidFormat_NoDot(t *testing.T) {
	_, error := DecodeLicense("nodothere")
	if error != ErrorInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", error)
	}
}

func TestLicense_InvalidFormat_TooManyDots(t *testing.T) {
	_, error := DecodeLicense("a.b.c")
	if error != ErrorInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", error)
	}
}

func TestLicense_InvalidFormat_BadPayload(t *testing.T) {
	_, error := DecodeLicense("not-valid-base64!.dGVzdA==")
	if error != ErrorInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", error)
	}
}

func TestLicense_InvalidFormat_BadSignature(t *testing.T) {
	_, error := DecodeLicense("dGVzdA==.not-valid-base64!")
	if error != ErrorInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", error)
	}
}

func TestLicense_InvalidSignature(t *testing.T) {
	_, error := DecodeLicense("eyJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20ifQ==.dGVzdHNpZ25hdHVyZQ==")
	if error != ErrorInvalidSignature {
		t.Errorf("expected ErrorInvalidSignature, got %v", error)
	}
}

func TestLicense_SaveAndLoad(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	error := SaveKey(INVALID_KEY)
	if error != nil {
		t.Fatalf("saved failed: %v", error)
	}

	key, error := LoadKey()
	if error != nil {
		t.Fatalf("load failed: %v", error)
	}

	if key != INVALID_KEY {
		t.Errorf("expected %q, got %q", INVALID_KEY, key)
	}
}

func TestLicense_NoFile(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	_, error := LoadKey()
	if !os.IsNotExist(error) {
		t.Errorf("expected not to exist error, got %v", error)
	}
}

func TestLicense_KeyPath(t *testing.T) {
	path, error := get_key_path()
	if error != nil {
		t.Fatalf("key path failed: %v", error)
	}

	base := filepath.Base(path)
	if base != LICENSE_KEY_BASE {
		t.Errorf("expected license.key, got %s", base)
	}
}

func TestLicense_GetActiveLicense(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	error := SaveKey(VALID_KEY)
	if error != nil {
		t.Fatalf("save failed: %v", error)
	}

	license, error := GetActiveLicense()
	if error != nil {
		t.Fatalf("expected to get active license: %v", error)
	}

	if license.Email != LICENSE_EMAIL {
		t.Errorf("expected %s, got %s", LICENSE_EMAIL, license.Email)
	}
}
