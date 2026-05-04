package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidFormat    = errors.New("invalid license format")
	ErrInvalidSignature = errors.New("invalid license signature")
	ErrInvalidPayload   = errors.New("invalid license payload")
)

type License struct {
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func Parse(key string) (*License, error) {
	parts := strings.Split(key, ".")
	if len(parts) != 2 {
		return nil, ErrInvalidFormat
	}

	payloadBytes, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidFormat
	}

	signature, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidFormat
	}

	if !Verify(payloadBytes, signature) {
		return nil, ErrInvalidSignature
	}

	var license License
	if err := json.Unmarshal(payloadBytes, &license); err != nil {
		return nil, ErrInvalidPayload
	}

	return &license, nil
}

func Verify(payload, signature []byte) bool {
	return ed25519.Verify(PublicKey, payload, signature)
}
