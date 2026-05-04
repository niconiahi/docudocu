package registry

import (
	"errors"
	"strings"
)

var (
	ERROR_UNKNOWN_LIBRARY = errors.New("unknown library")
	ERROR_INVALID_FORMAT  = errors.New("invalid format: expected target@version")
	ERROR_MISSING_VERSION = errors.New("missing version: expected target@version")
)

func ParseSpecifier(spe string) (string, string, error) {
	parts := strings.SplitN(spe, "@", 2)
	if len(parts) != 2 {
		return "", "", ERROR_INVALID_FORMAT
	}

	version := parts[1]
	if version == "" {
		return "", "", ERROR_MISSING_VERSION
	}

	library := parts[0]
	if library == "" {
		return "", "", ERROR_UNKNOWN_LIBRARY
	}

	return library, version, nil
}
