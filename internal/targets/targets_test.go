package targets

import (
	"strings"
	"testing"
)

func TestGet_ValidTarget(t *testing.T) {
	target, error := Get("svelte")
	if error != nil {
		t.Fatalf("expected no error, got %v", error)
	}
	if target.ID != "svelte" {
		t.Errorf("expected ID svelte, got %s", target.ID)
	}
	if target.GitHubOwner != "sveltejs" {
		t.Errorf("expected GitHubOwner sveltejs, got %s", target.GitHubOwner)
	}
}

func TestGet_InvalidTarget(t *testing.T) {
	_, error := Get("invalid")
	if error != ERROR_UNKNOWN_TARGET {
		t.Errorf("expected ERROR_UNKNOWN_TARGET, got %v", error)
	}
}

func TestList(t *testing.T) {
	targets := List()
	if len(targets) < 2 {
		t.Errorf("expected at least 2 targets, got %d", len(targets))
	}
}

func TestIsValid(t *testing.T) {
	if !IsValid("svelte") {
		t.Error("expected svelte to be valid")
	}
	if !IsValid("svelte-kit") {
		t.Error("expected svelte-kit to be valid")
	}
	if IsValid("invalid") {
		t.Error("expected invalid to be invalid")
	}
}

func TestParseTargetVersion_Valid(t *testing.T) {
	target, version, error := ParseTargetVersion("svelte@5.48.5")
	if error != nil {
		t.Fatalf("expected no error, got %v", error)
	}
	if target != "svelte" {
		t.Errorf("expected target svelte, got %s", target)
	}
	if version != "5.48.5" {
		t.Errorf("expected version 5.48.5, got %s", version)
	}
}

func TestParseTargetVersion_InvalidFormat(t *testing.T) {
	_, _, error := ParseTargetVersion("svelte")
	if error != ERROR_INVALID_FORMAT {
		t.Errorf("expected ERROR_INVALID_FORMAT, got %v", error)
	}
}

func TestParseTargetVersion_MissingVersion(t *testing.T) {
	_, _, error := ParseTargetVersion("svelte@")
	if error != ERROR_MISSING_VERSION {
		t.Errorf("expected ERROR_MISSING_VERSION, got %v", error)
	}
}

func TestParseTargetVersion_UnknownTarget(t *testing.T) {
	_, _, error := ParseTargetVersion("invalid@1.0.0")
	if error != ERROR_UNKNOWN_TARGET {
		t.Errorf("expected ERROR_UNKNOWN_TARGET, got %v", error)
	}
}

func TestGetReleaseURL(t *testing.T) {
	target, _ := Get("svelte")
	url := GetReleaseURL(target, "5.48.5")

	if !strings.Contains(url, "sveltejs/svelte") {
		t.Errorf("expected URL to contain sveltejs/svelte, got %s", url)
	}
	if !strings.Contains(url, "svelte@5.48.5") {
		t.Errorf("expected URL to contain svelte@5.48.5, got %s", url)
	}
}

func TestGetExtractedDirName(t *testing.T) {
	target, _ := Get("svelte")
	dir_name := GetExtractedDirName(target, "5.48.5")

	if !strings.Contains(dir_name, "svelte") {
		t.Errorf("expected dir name to contain svelte, got %s", dir_name)
	}
	if !strings.Contains(dir_name, "5.48.5") {
		t.Errorf("expected dir name to contain 5.48.5, got %s", dir_name)
	}
}

func TestGetByPackageName_Svelte(test *testing.T) {
	target, found := GetByPackageName("svelte")
	if !found {
		test.Fatal("expected to find svelte by package name")
	}
	if target.ID != "svelte" {
		test.Errorf("expected ID svelte, got %s", target.ID)
	}
}

func TestGetByPackageName_SvelteKit(test *testing.T) {
	target, found := GetByPackageName("@sveltejs/kit")
	if !found {
		test.Fatal("expected to find @sveltejs/kit by package name")
	}
	if target.ID != "svelte-kit" {
		test.Errorf("expected ID svelte-kit, got %s", target.ID)
	}
}

func TestGetByPackageName_NotFound(test *testing.T) {
	_, found := GetByPackageName("@sveltejs/adapter-auto")
	if found {
		test.Error("expected not to find unsupported package")
	}
}
