package lockfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParsePnpmLock_SimplePackage(test *testing.T) {
	temp_dir := test.TempDir()
	lockfile_path := filepath.Join(temp_dir, "pnpm-lock.yaml")

	content := `
lockfileVersion: '9.0'

packages:
  svelte@5.48.5:
    resolution: {integrity: sha512-xxx}
    engines: {node: '>=18'}
`

	os.WriteFile(lockfile_path, []byte(content), 0644)

	lock, error := ParsePnpmLock(lockfile_path)
	if error != nil {
		test.Fatalf("expected no error, got %v", error)
	}

	version, error := lock.GetVersion("svelte")
	if error != nil {
		test.Fatalf("expected no error, got %v", error)
	}

	if version != "5.48.5" {
		test.Errorf("expected version 5.48.5, got %s", version)
	}
}

func TestParsePnpmLock_ScopedPackage(test *testing.T) {
	temp_dir := test.TempDir()
	lockfile_path := filepath.Join(temp_dir, "pnpm-lock.yaml")

	content := `
lockfileVersion: '9.0'

packages:
  '@sveltejs/kit@2.15.0':
    resolution: {integrity: sha512-xxx}
`

	os.WriteFile(lockfile_path, []byte(content), 0644)

	lock, error := ParsePnpmLock(lockfile_path)
	if error != nil {
		test.Fatalf("expected no error, got %v", error)
	}

	version, error := lock.GetVersion("@sveltejs/kit")
	if error != nil {
		test.Fatalf("expected no error, got %v", error)
	}

	if version != "2.15.0" {
		test.Errorf("expected version 2.15.0, got %s", version)
	}
}

func TestParsePnpmLock_MultiplePackages(test *testing.T) {
	temp_dir := test.TempDir()
	lockfile_path := filepath.Join(temp_dir, "pnpm-lock.yaml")

	content := `
lockfileVersion: '9.0'

packages:
  svelte@5.48.5:
    resolution: {integrity: sha512-xxx}
  '@sveltejs/kit@2.15.0':
    resolution: {integrity: sha512-yyy}
  vite@6.0.0:
    resolution: {integrity: sha512-zzz}
`

	os.WriteFile(lockfile_path, []byte(content), 0644)

	lock, error := ParsePnpmLock(lockfile_path)
	if error != nil {
		test.Fatalf("expected no error, got %v", error)
	}

	svelte_version, _ := lock.GetVersion("svelte")
	if svelte_version != "5.48.5" {
		test.Errorf("expected svelte 5.48.5, got %s", svelte_version)
	}

	kit_version, _ := lock.GetVersion("@sveltejs/kit")
	if kit_version != "2.15.0" {
		test.Errorf("expected @sveltejs/kit 2.15.0, got %s", kit_version)
	}

	vite_version, _ := lock.GetVersion("vite")
	if vite_version != "6.0.0" {
		test.Errorf("expected vite 6.0.0, got %s", vite_version)
	}
}

func TestParsePnpmLock_PackageNotFound(test *testing.T) {
	temp_dir := test.TempDir()
	lockfile_path := filepath.Join(temp_dir, "pnpm-lock.yaml")

	content := `
lockfileVersion: '9.0'

packages:
  svelte@5.48.5:
    resolution: {integrity: sha512-xxx}
`

	os.WriteFile(lockfile_path, []byte(content), 0644)

	lock, error := ParsePnpmLock(lockfile_path)
	if error != nil {
		test.Fatalf("expected no error, got %v", error)
	}

	_, error = lock.GetVersion("nonexistent")
	if error != ERROR_PACKAGE_NOT_IN_LOCK {
		test.Errorf("expected ERROR_PACKAGE_NOT_IN_LOCK, got %v", error)
	}
}

func TestParsePnpmLock_FileNotFound(test *testing.T) {
	_, error := ParsePnpmLock("/nonexistent/pnpm-lock.yaml")
	if error != ERROR_LOCKFILE_NOT_FOUND {
		test.Errorf("expected ERROR_LOCKFILE_NOT_FOUND, got %v", error)
	}
}

func TestParsePnpmLock_InvalidYAML(test *testing.T) {
	temp_dir := test.TempDir()
	lockfile_path := filepath.Join(temp_dir, "pnpm-lock.yaml")

	content := `invalid: yaml: content: [`

	os.WriteFile(lockfile_path, []byte(content), 0644)

	_, error := ParsePnpmLock(lockfile_path)
	if error != ERROR_INVALID_YAML {
		test.Errorf("expected ERROR_INVALID_YAML, got %v", error)
	}
}

func TestSplitPackageKey_Simple(test *testing.T) {
	name, version := split_package_key("svelte@5.48.5")
	if name != "svelte" {
		test.Errorf("expected name svelte, got %s", name)
	}
	if version != "5.48.5" {
		test.Errorf("expected version 5.48.5, got %s", version)
	}
}

func TestSplitPackageKey_Scoped(test *testing.T) {
	name, version := split_package_key("@sveltejs/kit@2.15.0")
	if name != "@sveltejs/kit" {
		test.Errorf("expected name @sveltejs/kit, got %s", name)
	}
	if version != "2.15.0" {
		test.Errorf("expected version 2.15.0, got %s", version)
	}
}
