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

	err := SaveKey(VALID_KEY)
	if err != nil {
		t.Fatalf("save failed: %v", err)
	}

	err = RequireKey()
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestLicense_NoLicense(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	err := RequireKey()
	if err != ErrorNoLicense {
		t.Errorf("Expected ErrorNoLicense, got: %v", err)
	}
}

func TestLicense_InvalidLicense(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	err := SaveKey(INVALID_KEY)
	if err != nil {
		t.Fatalf("save failed: %v", err)
	}

	err = RequireKey()
	if err != ErrorNoLicense {
		t.Fatalf("expected ErrorNoLicense, got: %v", err)
	}
}

func TestLicense_ValidKey(t *testing.T) {
	license, err := DecodeLicense(VALID_KEY)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if license.Email != "test@example.com" {
		t.Errorf("expected email test@example.com, got %s", license.Email)
	}
	if license.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set ")
	}
}

func TestLicense_InvalidFormat_NoDot(t *testing.T) {
	_, err := DecodeLicense("nodothere")
	if err != ErrorInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", err)
	}
}

func TestLicense_InvalidFormat_TooManyDots(t *testing.T) {
	_, err := DecodeLicense("a.b.c")
	if err != ErrorInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", err)
	}
}

func TestLicense_InvalidFormat_BadPayload(t *testing.T) {
	_, err := DecodeLicense("not-valid-base64!.dGVzdA==")
	if err != ErrorInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", err)
	}
}

func TestLicense_InvalidFormat_BadSignature(t *testing.T) {
	_, err := DecodeLicense("dGVzdA==.not-valid-base64!")
	if err != ErrorInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", err)
	}
}

func TestLicense_InvalidSignature(t *testing.T) {
	_, err := DecodeLicense("eyJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20ifQ==.dGVzdHNpZ25hdHVyZQ==")
	if err != ErrorInvalidSignature {
		t.Errorf("expected ErrorInvalidSignature, got %v", err)
	}
}

func TestLicense_SaveAndLoad(t *testing.T) {
	temp_dir := t.TempDir()
	original_home := os.Getenv("HOME")
	os.Setenv("HOME", temp_dir)
	defer os.Setenv("HOME", original_home)

	err := SaveKey(INVALID_KEY)
	if err != nil {
		t.Fatalf("saved failed: %v", err)
	}

	key, err := LoadKey()
	if err != nil {
		t.Fatalf("load failed: %v", err)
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

	_, err := LoadKey()
	if !os.IsNotExist(err) {
		t.Errorf("expected not to exist error, got %v", err)
	}
}

func TestLicense_KeyPath(t *testing.T) {
	path, err := get_key_path()
	if err != nil {
		t.Fatalf("key path failed: %v", err)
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

	err := SaveKey(VALID_KEY)
	if err != nil {
		t.Fatalf("save failed: %v", err)
	}

	license, err := GetActiveLicense()
	if err != nil {
		t.Fatalf("expected to get active license: %v", err)
	}

	if license.Email != LICENSE_EMAIL {
		t.Errorf("expected %s, got %s", LICENSE_EMAIL, license.Email)
	}
}
