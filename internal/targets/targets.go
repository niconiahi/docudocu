package targets

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ERROR_UNKNOWN_TARGET  = errors.New("unknown target")
	ERROR_INVALID_FORMAT  = errors.New("invalid format: expected target@version")
	ERROR_MISSING_VERSION = errors.New("missing version: expected target@version")
)

type Target struct {
	ID          string
	Name        string
	PackageName string
	GitHubOwner string
	GitHubRepo  string
	DocsPath    string
	TagPrefix   string
}

var registry = map[string]Target{
	"svelte": {
		ID:          "svelte",
		Name:        "Svelte",
		PackageName: "svelte",
		GitHubOwner: "sveltejs",
		GitHubRepo:  "svelte",
		DocsPath:    "documentation/docs",
		TagPrefix:   "svelte@",
	},
	"svelte-kit": {
		ID:          "svelte-kit",
		Name:        "SvelteKit",
		PackageName: "@sveltejs/kit",
		GitHubOwner: "sveltejs",
		GitHubRepo:  "kit",
		DocsPath:    "documentation/docs",
		TagPrefix:   "@sveltejs/kit@",
	},
}

func Get(id string) (Target, error) {
	target, ok := registry[id]
	if !ok {
		return Target{}, ERROR_UNKNOWN_TARGET
	}
	return target, nil
}

func List() []Target {
	result := make([]Target, 0, len(registry))
	for _, target := range registry {
		result = append(result, target)
	}
	return result
}

func IsValid(id string) bool {
	_, ok := registry[id]
	return ok
}

func GetByPackageName(package_name string) (Target, bool) {
	for _, target := range registry {
		if target.PackageName == package_name {
			return target, true
		}
	}
	return Target{}, false
}

func ParseTargetVersion(input string) (string, string, error) {
	parts := strings.SplitN(input, "@", 2)
	if len(parts) != 2 {
		return "", "", ERROR_INVALID_FORMAT
	}

	target := parts[0]
	version := parts[1]

	if version == "" {
		return "", "", ERROR_MISSING_VERSION
	}

	if !IsValid(target) {
		return "", "", ERROR_UNKNOWN_TARGET
	}

	return target, version, nil
}

func GetReleaseURL(target Target, version string) string {
	tag := target.TagPrefix + version
	return fmt.Sprintf(
		"https://github.com/%s/%s/archive/refs/tags/%s.tar.gz",
		target.GitHubOwner,
		target.GitHubRepo,
		tag,
	)
}

func GetExtractedDirName(target Target, version string) string {
	tag := target.TagPrefix + version
	tag = strings.ReplaceAll(tag, "@", "-")
	tag = strings.ReplaceAll(tag, "/", "-")
	return fmt.Sprintf("%s-%s", target.GitHubRepo, tag)
}
