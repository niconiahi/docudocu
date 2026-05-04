# [DOCU-025] CLI: `docudocu serve` Command

## Summary

Implement `docudocu serve` command that starts the MCP server.

## Context

The MCP server runs as a subprocess launched by Claude Code. It communicates via stdio.

## Acceptance Criteria

- [ ] Command: `docudocu serve`
- [ ] Protected by license gate
- [ ] Starts MCP server on stdio
- [ ] Logs to stderr (not stdout, which is for MCP)
- [ ] Graceful shutdown on SIGTERM/SIGINT
- [ ] Validates indexes exist on startup

## CLI UX

```
$ docudocu serve
# (no output to stdout - that's for MCP)
# stderr: 2026-01-27 14:30:00 INFO MCP server started
# stderr: 2026-01-27 14:30:01 INFO Received initialize
# ...
```

### Error: No Indexes

```
$ docudocu serve
# stderr: 2026-01-27 14:30:00 WARN No indexes found
# stderr: 2026-01-27 14:30:00 WARN Run 'docudocu <source> update && docudocu <source> index' first
# (server still starts, but tools will return errors)
```

## Claude Code Integration

`~/.config/claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "docudocu": {
      "command": "docudocu",
      "args": ["serve"]
    }
  }
}
```

## Technical Notes

```go
func serve_action() cli.ActionFunc {
    return func(c *cli.Context) error {
        // Initialize components
        engine := init_search_engine()
        
        // Check for indexes (warn if missing)
        check_indexes()
        
        // Start MCP server
        server := mcp.NewServer(engine)
        
        // Handle signals
        ctx, cancel := signal.NotifyContext(context.Background(), 
            syscall.SIGTERM, syscall.SIGINT)
        defer cancel()
        
        return server.run(ctx)
    }
}
```

### Logging

All logs go to stderr to avoid interfering with MCP protocol:

```go
log.SetOutput(os.Stderr)
```

## Sub-tasks

- [ ] Implement `serve_action()`
- [ ] Wire up search engine initialization
- [ ] Implement index presence check
- [ ] Implement signal handling
- [ ] Configure stderr logging
- [ ] Add integration test
- [ ] Document Claude Code setup

## Dependencies

- DOCU-004 (protected command wrapper)
- DOCU-023 (MCP protocol handler)
- DOCU-024 (MCP tool definitions)

## Labels

`cli`, `mcp`

## Estimate

2 hours
