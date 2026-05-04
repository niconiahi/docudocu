package lockfile

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParsePackageJSON_BothDeps(test *testing.T) {
	temp_dir := test.TempDir()
	package_path := filepath.Join(temp_dir, "package.json")

	content := `{
		"dependencies": {
			"svelte": "^5.0.0"
		},
		"devDependencies": {
			"@sveltejs/kit": "^2.0.0",
			"vite": "^6.0.0"
		}
	}`

	os.WriteFile(package_path, []byte(content), 0644)

	packages, error := ParsePackageJSON(package_path)
	if error != nil {
		test.Fatalf("expected no error, got %v", error)
	}

	if len(packages) != 3 {
		test.Errorf("expected 3 packages, got %d", len(packages))
	}

	if !slices.Contains(packages, "svelte") {
		test.Error("expected packages to contain svelte")
	}
	if !slices.Contains(packages, "@sveltejs/kit") {
		test.Error("expected packages to contain @sveltejs/kit")
	}
	if !slices.Contains(packages, "vite") {
		test.Error("expected packages to contain vite")
	}
}

func TestParsePackageJSON_OnlyDeps(test *testing.T) {
	temp_dir := test.TempDir()
	package_path := filepath.Join(temp_dir, "package.json")

	content := `{
		"dependencies": {
			"svelte": "^5.0.0"
		}
	}`

	os.WriteFile(package_path, []byte(content), 0644)

	packages, error := ParsePackageJSON(package_path)
	if error != nil {
		test.Fatalf("expected no error, got %v", error)
	}

	if len(packages) != 1 {
		test.Errorf("expected 1 package, got %d", len(packages))
	}

	if !slices.Contains(packages, "svelte") {
		test.Error("expected packages to contain svelte")
	}
}

func TestParsePackageJSON_OnlyDevDeps(test *testing.T) {
	temp_dir := test.TempDir()
	package_path := filepath.Join(temp_dir, "package.json")

	content := `{
		"devDependencies": {
			"@sveltejs/kit": "^2.0.0"
		}
	}`

	os.WriteFile(package_path, []byte(content), 0644)

	packages, error := ParsePackageJSON(package_path)
	if error != nil {
		test.Fatalf("expected no error, got %v", error)
	}

	if len(packages) != 1 {
		test.Errorf("expected 1 package, got %d", len(packages))
	}

	if !slices.Contains(packages, "@sveltejs/kit") {
		test.Error("expected packages to contain @sveltejs/kit")
	}
}

func TestParsePackageJSON_NoDeps(test *testing.T) {
	temp_dir := test.TempDir()
	package_path := filepath.Join(temp_dir, "package.json")

	content := `{
		"name": "my-project"
	}`

	os.WriteFile(package_path, []byte(content), 0644)

	packages, error := ParsePackageJSON(package_path)
	if error != nil {
		test.Fatalf("expected no error, got %v", error)
	}

	if len(packages) != 0 {
		test.Errorf("expected 0 packages, got %d", len(packages))
	}
}

func TestParsePackageJSON_InvalidJSON(test *testing.T) {
	temp_dir := test.TempDir()
	package_path := filepath.Join(temp_dir, "package.json")

	content := `{ invalid json }`

	os.WriteFile(package_path, []byte(content), 0644)

	_, error := ParsePackageJSON(package_path)
	if error != ERROR_INVALID_JSON {
		test.Errorf("expected ERROR_INVALID_JSON, got %v", error)
	}
}

func TestParsePackageJSON_NotFound(test *testing.T) {
	_, error := ParsePackageJSON("/nonexistent/package.json")
	if error != ERROR_PACKAGE_NOT_FOUND {
		test.Errorf("expected ERROR_PACKAGE_NOT_FOUND, got %v", error)
	}
}
