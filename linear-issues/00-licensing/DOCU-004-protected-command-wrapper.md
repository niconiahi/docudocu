# [DOCU-004] CLI: Protected Command Wrapper

## Summary

Implement a middleware/wrapper that enforces license verification on protected commands.

## Context

Most commands require a valid license. Rather than duplicating verification logic, we need a reusable wrapper that:
1. Checks license before command execution
2. Shows purchase prompt if invalid
3. Passes license info to command context if valid

## Acceptance Criteria

- [ ] `require_license()` wrapper function for CLI commands
- [ ] Automatically verifies license before protected commands run
- [ ] On valid license: proceeds with command, license available in context
- [ ] On invalid/missing license: shows purchase prompt, exits with code 1
- [ ] Purchase prompt includes:
  - Clear error message
  - Purchase URL
  - Activation instructions
  ```
  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
    License required
  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

    Error: license not found

    Purchase a license at:
    https://docudocu.dev/buy

    Then activate with:
    docudocu activate <your-license-key>

  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  ```

## Technical Notes

### Usage Pattern

```go
// Unprotected
app.Commands = []*cli.Command{
    activate_cmd,
    license_cmd,
}

// Protected
app.Commands = append(app.Commands,
    require_license(svelte_cmd),
    require_license(svelte_kit_cmd),
    require_license(serve_cmd),
)
```

### Context Injection

```go
func require_license(cmd *cli.Command) *cli.Command {
    original := cmd.Action
    cmd.Action = func(c *cli.Context) error {
        lic, err := license.verify(license_path())
        if err != nil {
            return show_purchase_prompt(err)
        }
        c.Context = context.WithValue(c.Context, license_key, lic)
        return original(c)
    }
    return cmd
}
```

### Dependencies

- DOCU-001 (license verification core)

## Sub-tasks

- [ ] Implement `require_license()` wrapper
- [ ] Implement `show_purchase_prompt()` formatter
- [ ] Add context key for license injection
- [ ] Add helper to retrieve license from context
- [ ] Test with mock protected command

## Labels

`licensing`, `cli`, `middleware`

## Estimate

1-2 hours
