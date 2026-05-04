# [DOCU-002] CLI: `docudocu activate` Command

## Summary

Implement the `activate` command that validates and stores a license key locally.

## Context

After purchasing, users receive a license key string. They need a simple way to activate it. This command validates the key and stores it in the data directory.

## Acceptance Criteria

- [ ] Command: `docudocu activate <license-key>`
- [ ] Validates key using core verification logic (DOCU-001)
- [ ] Stores valid key at `~/.docudocu/license.key`
- [ ] Creates data directory if it doesn't exist
- [ ] Sets file permissions to `0600` (user read/write only)
- [ ] Displays success message with license details:
  ```
  ✓ License activated successfully

    Email:      user@example.com
    License ID: lic_123
    Issued:     2026-01-27
  ```
- [ ] Displays clear error message on invalid key
- [ ] Overwrites existing license if re-activating

## Technical Notes

### Data Directory

```
~/.docudocu/           # macOS/Linux
%USERPROFILE%\.docudocu\   # Windows
```

Use `os.UserHomeDir()` + path join.

### Error Messages

```
Invalid key:
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Activation failed
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

  Error: invalid license signature

  Please check your license key and try again.
  If the problem persists, contact support@docudocu.dev

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

### Dependencies

- DOCU-001 (license verification core)
- CLI framework (recommend `urfave/cli/v2` or `cobra`)

## Sub-tasks

- [ ] Set up CLI framework and main entrypoint
- [ ] Implement `activate` command handler
- [ ] Implement data directory resolution (cross-platform)
- [ ] Add success/error output formatting
- [ ] Add integration test

## Out of Scope

- License status display (separate issue)
- Protected command wrapper (separate issue)

## Labels

`licensing`, `cli`

## Estimate

1-2 hours
