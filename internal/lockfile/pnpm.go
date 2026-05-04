package lockfile

import (
	"errors"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	ERROR_LOCKFILE_NOT_FOUND   = errors.New("pnpm-lock.yaml not found")
	ERROR_INVALID_YAML         = errors.New("invalid YAML in pnpm-lock.yaml")
	ERROR_PACKAGE_NOT_IN_LOCK  = errors.New("package not found in lockfile")
)

type PnpmLock struct {
	Packages map[string]any `yaml:"packages"`
}

func ParsePnpmLock(path string) (*PnpmLock, error) {
	data, error := os.ReadFile(path)
	if error != nil {
		if os.IsNotExist(error) {
			return nil, ERROR_LOCKFILE_NOT_FOUND
		}
		return nil, error
	}

	var lock PnpmLock
	if error := yaml.Unmarshal(data, &lock); error != nil {
		return nil, ERROR_INVALID_YAML
	}

	return &lock, nil
}

func (lock *PnpmLock) GetVersion(package_name string) (string, error) {
	for key := range lock.Packages {
		// Keys are like "svelte@5.48.5" or "@sveltejs/kit@2.15.0"
		// Split on last @ to get package name and version
		name, version := split_package_key(key)
		if name == package_name {
			return version, nil
		}
	}

	return "", ERROR_PACKAGE_NOT_IN_LOCK
}

func split_package_key(key string) (string, string) {
	// Find the last @ that separates package name from version
	// For "@sveltejs/kit@2.15.0", we want "@sveltejs/kit" and "2.15.0"
	// For "svelte@5.48.5", we want "svelte" and "5.48.5"

	last_at := strings.LastIndex(key, "@")
	if last_at == -1 || last_at == 0 {
		// No @ found, or @ is at start (scoped package without version)
		return key, ""
	}

	// Check if this @ is part of a scoped package name
	// If there's a / after this @, it's a scoped package prefix, not version separator
	if last_at > 0 && strings.Contains(key[last_at:], "/") {
		return key, ""
	}

	return key[:last_at], key[last_at+1:]
}
