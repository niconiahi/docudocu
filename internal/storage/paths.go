package storage

import (
	"os"
	"path/filepath"
)

func DataDir() string {
	if dir := os.Getenv("DOCUDOCU_DATA_DIR"); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".docudocu")
}

func TargetDir(target string) string {
	return filepath.Join(DataDir(), "targets", target)
}

func VersionsDir(target string) string {
	return filepath.Join(TargetDir(target), "versions")
}

func VersionDir(target, version string) string {
	return filepath.Join(VersionsDir(target), version)
}

func CurrentVersionDir(target string) string {
	return filepath.Join(TargetDir(target), "current")
}

func VersionDocsDir(target, version string) string {
	return filepath.Join(VersionDir(target, version), "documentation")
}

func VersionMetaPath(target, version string) string {
	return filepath.Join(VersionDir(target, version), "meta.json")
}

func IndexDir(target string) string {
	return filepath.Join(DataDir(), "indexes", target)
}

func DBPath() string {
	return filepath.Join(DataDir(), "db", "docudocu.sqlite")
}

func EnsureDataDirs(target string) error {
	dirs := []string{
		VersionsDir(target),
		IndexDir(target),
		filepath.Dir(DBPath()),
	}

	for _, dir := range dirs {
		if error := os.MkdirAll(dir, 0755); error != nil {
			return error
		}
	}
	return nil
}
