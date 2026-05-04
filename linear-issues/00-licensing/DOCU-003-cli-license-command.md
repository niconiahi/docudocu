# [DOCU-003] CLI: `docudocu license` Command

## Summary

Implement the `license` command that displays current license status and details.

## Context

Users need a way to check if their license is valid and see its details (email, license ID, when issued).

## Acceptance Criteria

- [ ] Command: `docudocu license`
- [ ] Reads and verifies license from default location
- [ ] Displays license details when valid:
  ```
  License Status: Valid ✓

    Email:      user@example.com
    License ID: lic_abc123
    Issued:     2026-01-27
    Stored at:  ~/.docudocu/license.key
  ```
- [ ] Displays helpful message when no license:
  ```
  License Status: Not Found

    No license key found at ~/.docudocu/license.key

    Purchase a license at:
    https://docudocu.dev/buy

    Then activate with:
    docudocu activate <your-license-key>
  ```
- [ ] Displays error details when license is invalid/corrupted

## Technical Notes

### Dependencies

- DOCU-001 (license verification core)
- DOCU-002 (data directory resolution)

## Sub-tasks

- [ ] Implement `license` command handler
- [ ] Format valid license output
- [ ] Format missing license output
- [ ] Format invalid license output
- [ ] Add test cases

## Labels

`licensing`, `cli`

## Estimate

1 hour
