package version

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/niconiahi/docudocu/internal/source"
	"github.com/niconiahi/docudocu/internal/storage"
)

type Version struct {
	Target      string    `json:"target"`
	Version     string    `json:"version"`
	FetchedAt   time.Time `json:"fetched_at"`
	ContentHash string    `json:"content_hash"`
	ReleaseURL  string    `json:"release_url"`
	SizeBytes   int64     `json:"size_bytes"`
}

func Create(target string, version_number string, result *source.Result) (*Version, error) {
	if error := storage.EnsureDataDirs(target); error != nil {
		return nil, error
	}

	v := &Version{
		Target:      target,
		Version:     version_number,
		FetchedAt:   result.FetchedAt,
		ContentHash: result.ContentHash,
		ReleaseURL:  result.URL,
		SizeBytes:   result.SizeBytes,
	}

	meta_path := storage.VersionMetaPath(target, version_number)
	meta_data, error := json.MarshalIndent(v, "", "  ")
	if error != nil {
		return nil, error
	}

	if error := os.MkdirAll(filepath.Dir(meta_path), 0755); error != nil {
		return nil, error
	}

	if error := os.WriteFile(meta_path, meta_data, 0644); error != nil {
		return nil, error
	}

	return v, nil
}

func SetCurrent(target string, version_number string) error {
	current_link := storage.CurrentVersionDir(target)
	version_dir := storage.VersionDir(target, version_number)

	os.Remove(current_link)
	return os.Symlink(version_dir, current_link)
}

func GetCurrent(target string) (*Version, error) {
	current_link := storage.CurrentVersionDir(target)
	meta_path := filepath.Join(current_link, "meta.json")

	data, error := os.ReadFile(meta_path)
	if error != nil {
		if os.IsNotExist(error) {
			return nil, nil
		}
		return nil, error
	}

	var v Version
	if error := json.Unmarshal(data, &v); error != nil {
		return nil, error
	}

	return &v, nil
}

func Get(target string, version_number string) (*Version, error) {
	meta_path := storage.VersionMetaPath(target, version_number)

	data, error := os.ReadFile(meta_path)
	if error != nil {
		if os.IsNotExist(error) {
			return nil, nil
		}
		return nil, error
	}

	var v Version
	if error := json.Unmarshal(data, &v); error != nil {
		return nil, error
	}

	return &v, nil
}

func Exists(target string, version_number string) bool {
	meta_path := storage.VersionMetaPath(target, version_number)
	_, error := os.Stat(meta_path)
	return error == nil
}

func List(target string) ([]Version, error) {
	versions_dir := storage.VersionsDir(target)
	entries, error := os.ReadDir(versions_dir)
	if error != nil {
		if os.IsNotExist(error) {
			return nil, nil
		}
		return nil, error
	}

	var versions []Version
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		meta_path := filepath.Join(versions_dir, entry.Name(), "meta.json")
		data, error := os.ReadFile(meta_path)
		if error != nil {
			continue
		}

		var v Version
		if error := json.Unmarshal(data, &v); error != nil {
			continue
		}
		versions = append(versions, v)
	}

	return versions, nil
}
