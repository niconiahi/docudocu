package registry

import (
	"os"
	"path/filepath"

	"github.com/niconiahi/docudocu/internal/source"
)

type Registry struct {
	Sources []source.Source
}

var registries = map[string]Registry{
	"svelte": {
		Sources: []source.Source{
			source.SourceGithub{
				Repo:     "sveltejs/svelte",
				DocsPath: "documentation/docs",
			},
		},
	},
	"@sveltejs/kit": {
		Sources: []source.Source{
			source.SourceGithub{
				Repo:     "sveltejs/kit",
				DocsPath: "documentation/docs",
			},
		},
	},
}

func GetRegistry(library_name string) (Registry, error) {
	registry, ok := registries[library_name]
	if !ok {
		return Registry{}, ERROR_UNKNOWN_LIBRARY
	}
	return registry, nil
}

func ListRegistries() []Registry {
	_registries := make([]Registry, 0, len(registries))
	for _, registry := range registries {
		_registries = append(_registries, registry)
	}
	return _registries
}

func get_data_path() string {
	if dir := os.Getenv("DOCUDOCU_REGISTRY"); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".docudocu")
}

func get_registry_path(library_name string) string {
	return filepath.Join(get_data_path(), "registries", library_name)
}

func get_versions_path(library_name string) string {
	return filepath.Join(get_registry_path(library_name), "versions")
}

func get_version_path(library_name, version string) string {
	return filepath.Join(get_versions_path(library_name), version)
}

func get_meta_path(library_name, version string) string {
	return filepath.Join(get_version_path(library_name, version), "meta.json")
}

func get_license_path() (string, error) {
	return filepath.Join(get_data_path(), "license.key"), nil
}

func VersionExists(library_name string, version string) bool {
	meta_path := get_meta_path(library_name, version)
	_, error := os.Stat(meta_path)
	return error != nil
}
