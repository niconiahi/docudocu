# [DOCU-001] License Verification Core Logic

## Summary

Implement the core Ed25519 license verification logic that validates signed license keys without any network calls.

## Context

Docudocu uses a signed license key system for monetization ($50 one-time). The verification must be fully offline — the public key is embedded in the binary, and signature verification happens locally.

## Acceptance Criteria

- [ ] Ed25519 public key is embedded at compile time
- [ ] Can parse license key format: `<base64url(payload)>.<base64url(signature)>`
- [ ] Verifies signature against embedded public key
- [ ] Validates payload fields (product = "docudocu")
- [ ] Returns structured `License` object on success
- [ ] Returns typed errors on failure:
  - `ErrLicenseNotFound`
  - `ErrInvalidFormat`
  - `ErrInvalidSignature`
  - `ErrWrongProduct`
- [ ] Zero network calls during verification

## Technical Notes

### License Key Format

```
<base64url(payload)>.<base64url(signature)>
```

### Payload Structure

```json
{
  "email": "user@example.com",
  "license_id": "lic_abc123def456",
  "product": "docudocu",
  "issued_at": "2026-01-27T12:00:00Z"
}
```

### Data Types

```go
type License struct {
    Email     string    `json:"email"`
    LicenseID string    `json:"license_id"`
    Product   string    `json:"product"`
    IssuedAt  time.Time `json:"issued_at"`
}
```

### Key Functions

```go
func verify_key(key string) (*License, error)
func verify(key_path string) (*License, error)
```

### Package Structure

```
internal/license/
├── license.go
├── verify.go
└── verify_test.go
```

## Dependencies

- `crypto/ed25519` (stdlib)
- `encoding/base64` (stdlib)
- `encoding/json` (stdlib)

## Sub-tasks

- [ ] Create `internal/license/` package
- [ ] Define `License` struct and error types
- [ ] Implement `verify_key()` function
- [ ] Implement `verify()` file-based wrapper
- [ ] Add unit tests with valid/invalid test keys
- [ ] Document public key embedding process for build

## Out of Scope

- Key generation (backend task)
- CLI commands (separate issue)
- Storage location logic (separate issue)

## Labels

`licensing`, `core`, `security`

## Estimate

2-3 hours
