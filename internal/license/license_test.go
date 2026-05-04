package license

import (
	"testing"
)

const VALID_LICENSE_KEY = "eyJjcmVhdGVkX2F0IjoiMjAyNi0wMS0yOFQwMDowOToyOFoiLCJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20ifQ==.lGcQzLOqzDCr3DNvBRxp3T18hyotGsVWYjnkPGULnL5dwHl9BOJDrxCzAQ9QeJkmBaI9at3956CXcWOt/xo1Cg=="

func TestParse_ValidKey(t *testing.T) {
	license, err := Parse(VALID_LICENSE_KEY)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if license.Email != "test@example.com" {
		t.Errorf("expected email test@example.com, got %s", license.Email)
	}
	if license.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestParse_InvalidFormat_NoDot(t *testing.T) {
	_, err := Parse("nodothere")
	if err != ErrInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", err)
	}
}

func TestParse_InvalidFormat_TooManyDots(t *testing.T) {
	_, err := Parse("a.b.c")
	if err != ErrInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", err)
	}
}

func TestParse_InvalidFormat_BadBase64Payload(t *testing.T) {
	_, err := Parse("not-valid-base64!.dGVzdA==")
	if err != ErrInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", err)
	}
}

func TestParse_InvalidFormat_BadBase64Signature(t *testing.T) {
	_, err := Parse("dGVzdA==.not-valid-base64!")
	if err != ErrInvalidFormat {
		t.Errorf("expected ErrorInvalidFormat, got %v", err)
	}
}

func TestParse_InvalidSignature(t *testing.T) {
	_, err := Parse("eyJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20ifQ==.dGVzdHNpZ25hdHVyZQ==")
	if err != ErrInvalidSignature {
		t.Errorf("expected ErrorInvalidSignature, got %v", err)
	}
}
