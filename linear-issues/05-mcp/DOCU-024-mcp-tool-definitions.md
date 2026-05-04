# [DOCU-024] MCP: Tool Definitions

## Summary

Define and implement MCP tools for search and context retrieval.

## Context

MCP tools are what Claude Code calls. Each tool maps to internal API functions.

## Tools

### docudocu_search

```json
{
  "name": "docudocu_search",
  "description": "Search Svelte or SvelteKit documentation for relevant content",
  "inputSchema": {
    "type": "object",
    "properties": {
      "source": {
        "type": "string",
        "enum": ["svelte", "svelte-kit"],
        "description": "Documentation source to search"
      },
      "query": {
        "type": "string",
        "description": "Natural language search query"
      },
      "top_k": {
        "type": "integer",
        "default": 5,
        "description": "Number of results to return"
      }
    },
    "required": ["source", "query"]
  }
}
```

### docudocu_get_context

```json
{
  "name": "docudocu_get_context",
  "description": "Get LLM-ready documentation context for a query",
  "inputSchema": {
    "type": "object",
    "properties": {
      "source": {
        "type": "string",
        "enum": ["svelte", "svelte-kit"]
      },
      "query": {
        "type": "string"
      },
      "max_tokens": {
        "type": "integer",
        "default": 2000
      }
    },
    "required": ["source", "query"]
  }
}
```

### docudocu_list_sources

```json
{
  "name": "docudocu_list_sources",
  "description": "List available documentation sources and their status",
  "inputSchema": {
    "type": "object",
    "properties": {}
  }
}
```

### docudocu_status

```json
{
  "name": "docudocu_status",
  "description": "Get status of a documentation source",
  "inputSchema": {
    "type": "object",
    "properties": {
      "source": {
        "type": "string",
        "enum": ["svelte", "svelte-kit"]
      }
    },
    "required": ["source"]
  }
}
```

## Acceptance Criteria

- [ ] All four tools defined with proper schemas
- [ ] Tools call internal API (SearchEngine, etc.)
- [ ] Proper error handling
- [ ] Response formatted as MCP content blocks

## Technical Notes

```go
type ToolDefinition struct {
    Name        string          `json:"name"`
    Description string          `json:"description"`
    InputSchema json.RawMessage `json:"inputSchema"`
}

func get_tool_definitions() []ToolDefinition

func handle_tool_call(name string, args json.RawMessage) ([]ContentBlock, error)

type ContentBlock struct {
    Type string `json:"type"` // "text"
    Text string `json:"text"`
}
```

### Tool Handlers

```go
func handle_docudocu_search(args SearchArgs) ([]ContentBlock, error) {
    results, err := engine.search(ctx, SearchRequest{
        Query:    args.Query,
        SourceID: args.Source,
        TopK:     args.TopK,
    })
    
    formatted := format_for_mcp(results)
    
    return []ContentBlock{
        {Type: "text", Text: formatted},
    }, nil
}
```

## Sub-tasks

- [ ] Define tool schemas
- [ ] Implement `docudocu_search` handler
- [ ] Implement `docudocu_get_context` handler
- [ ] Implement `docudocu_list_sources` handler
- [ ] Implement `docudocu_status` handler
- [ ] Add error handling
- [ ] Add unit tests

## Dependencies

- DOCU-018 (hybrid search engine)
- DOCU-020 (context formatter)

## Labels

`mcp`, `tools`

## Estimate

2-3 hours
