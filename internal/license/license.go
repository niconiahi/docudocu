package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrorNoLicense        = errors.New("No valid license found")
	ErrorInvalidFormat    = errors.New("The format of the key is invalid")
	ErrorInvalidPayload   = errors.New("The key's payload is invalid")
	ErrorInvalidSignature = errors.New("The key's signature is invalid")
)

var PUBLIC_KEY = ed25519.PublicKey{36, 179, 205, 26, 153, 213, 242, 45, 155, 142, 2, 64, 172, 210, 243, 193, 246, 104, 239, 237, 54, 242, 190, 232, 244, 188, 215, 131, 42, 232, 20, 49}

const LICENSE_KEY_BASE = "license.key"

type License struct {
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func get_key_path() (string, error) {
	home, error := os.UserHomeDir()
	if error != nil {
		return "", error
	}
	return filepath.Join(home, ".docudocu", LICENSE_KEY_BASE), nil
}

func GetActiveLicense() (*License, error) {
	key, error := LoadKey()
	if error != nil {
		return nil, error
	}
	return DecodeLicense(key)
}

func RequireKey() error {
	_, error := GetActiveLicense()
	if error != nil {
		return ErrorNoLicense
	}
	return nil
}

func LoadKey() (string, error) {
	path, error := get_key_path()
	if error != nil {
		return "", error
	}
	content, error := os.ReadFile(path)
	if error != nil {
		return "", error
	}
	return strings.TrimSpace(string(content)), nil
}

func DecodeLicense(key string) (*License, error) {
	parts := strings.Split(key, ".")
	if len(parts) != 2 {
		return nil, ErrorInvalidFormat
	}
	payload, error := base64.StdEncoding.DecodeString(parts[0])
	if error != nil {
		return nil, ErrorInvalidFormat
	}
	signature, error := base64.StdEncoding.DecodeString(parts[1])
	if error != nil {
		return nil, ErrorInvalidFormat
	}
	if !ed25519.Verify(PUBLIC_KEY, payload, signature) {
		return nil, ErrorInvalidSignature
	}
	var license License
	if error := json.Unmarshal(payload, &license); error != nil {
		return nil, ErrorInvalidPayload
	}
	return &license, nil
}

func SaveKey(key string) error {
	path, error := get_key_path()
	if error != nil {
		return error
	}
	dir := filepath.Dir(path)
	if error := os.Mkdir(dir, 0755); error != nil {
		return error
	}
	return os.WriteFile(path, []byte(key), 0600)
}
