package lockfile

import (
	"encoding/json"
	"errors"
	"os"
)

var (
	ERROR_PACKAGE_NOT_FOUND = errors.New("package.json not found")
	ERROR_INVALID_JSON      = errors.New("invalid JSON in package.json")
)

type PackageJSON struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

func ParsePackageJSON(path string) ([]string, error) {
	data, error := os.ReadFile(path)
	if error != nil {
		if os.IsNotExist(error) {
			return nil, ERROR_PACKAGE_NOT_FOUND
		}
		return nil, error
	}

	var package_json PackageJSON
	if error := json.Unmarshal(data, &package_json); error != nil {
		return nil, ERROR_INVALID_JSON
	}

	var packages []string

	for name := range package_json.Dependencies {
		packages = append(packages, name)
	}

	for name := range package_json.DevDependencies {
		packages = append(packages, name)
	}

	return packages, nil
}
