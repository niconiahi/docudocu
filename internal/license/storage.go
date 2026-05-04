package license

import (
	"os"
	"path/filepath"
	"strings"
)

func StoragePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".docudocu", "license.key"), nil
}

func Save(key string) error {
	path, err := StoragePath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(path, []byte(key), 0600)
}

func Load() (string, error) {
	path, err := StoragePath()
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}

func GetActiveLicense() (*License, error) {
	key, err := Load()
	if err != nil {
		return nil, err
	}
	return Parse(key)
}
