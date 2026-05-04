# Docudocu - Linear Issues Summary

## Overview

**Total Issues**: 31

| Step | Issues | Description |
|------|--------|-------------|
| 0 | DOCU-001 to DOCU-004 | Licensing system |
| 1 | DOCU-005 to DOCU-009 | Update command |
| 2 | DOCU-010 to DOCU-017 | Index command |
| 3 | DOCU-018 to DOCU-021 | Query command |
| 4 | DOCU-022 | Status command |
| 5 | DOCU-023 to DOCU-025 | MCP server |
| 6 | DOCU-026 to DOCU-027 | Backend & payment |
| 7 | DOCU-028 to DOCU-030 | Sync command |
| 8 | DOCU-031 | Search quality 100% |

---

## Step 0: Licensing System

| ID | Title | Estimate |
|----|-------|----------|
| [DOCU-001](00-licensing/DOCU-001-license-verification-core.md) | License Verification Core Logic | 2-3h |
| [DOCU-002](00-licensing/DOCU-002-cli-activate-command.md) | CLI: `docudocu activate` Command | 1-2h |
| [DOCU-003](00-licensing/DOCU-003-cli-license-command.md) | CLI: `docudocu license` Command | 1h |
| [DOCU-004](00-licensing/DOCU-004-protected-command-wrapper.md) | CLI: Protected Command Wrapper | 1-2h |

**Step Total**: 5-8 hours

---

## Step 1: Update Command

| ID | Title | Estimate |
|----|-------|----------|
| [DOCU-005](01-update/DOCU-005-data-directory-structure.md) | Data Directory Structure | 1-2h |
| [DOCU-006](01-update/DOCU-006-source-configuration.md) | Source Configuration | 1h |
| [DOCU-007](01-update/DOCU-007-http-fetcher.md) | HTTP Fetcher | 2h |
| [DOCU-008](01-update/DOCU-008-snapshot-storage.md) | Snapshot Storage | 2-3h |
| [DOCU-009](01-update/DOCU-009-cli-update-command.md) | CLI: `docudocu <source> update` Command | 2h |

**Step Total**: 8-10 hours

---

## Step 2: Index Command

| ID | Title | Estimate |
|----|-------|----------|
| [DOCU-010](02-index/DOCU-010-text-normalization.md) | Indexer: Text Normalization | 1-2h |
| [DOCU-011](02-index/DOCU-011-structure-parsing.md) | Indexer: Structure Parsing | 3-4h |
| [DOCU-012](02-index/DOCU-012-chunking-logic.md) | Indexer: Chunking Logic | 4-5h |
| [DOCU-013](02-index/DOCU-013-sqlite-schema.md) | Indexer: SQLite Database Schema | 3-4h |
| [DOCU-014](02-index/DOCU-014-ollama-client.md) | Indexer: Ollama Embedding Client | 2-3h |
| [DOCU-015](02-index/DOCU-015-vector-index.md) | Indexer: Vector Index (chromem-go) | 3-4h |
| [DOCU-016](02-index/DOCU-016-bm25-index.md) | Indexer: BM25 Lexical Index | 4-5h |
| [DOCU-017](02-index/DOCU-017-cli-index-command.md) | CLI: `docudocu <source> index` Command | 3-4h |

**Step Total**: 23-31 hours

---

## Step 3: Query Command

| ID | Title | Estimate |
|----|-------|----------|
| [DOCU-018](03-query/DOCU-018-hybrid-search.md) | Search: Hybrid Retrieval Engine | 3-4h |
| [DOCU-019](03-query/DOCU-019-result-deduplication.md) | Search: Result Deduplication | 2h |
| [DOCU-020](03-query/DOCU-020-context-formatter.md) | Search: Context Formatter | 2h |
| [DOCU-021](03-query/DOCU-021-cli-query-command.md) | CLI: `docudocu <source> query` Command | 2-3h |

**Step Total**: 9-11 hours

---

## Step 4: Status Command

| ID | Title | Estimate |
|----|-------|----------|
| [DOCU-022](04-status/DOCU-022-cli-status-command.md) | CLI: `docudocu <source> status` Command | 2h |

**Step Total**: 2 hours

---

## Step 5: MCP Server

| ID | Title | Estimate |
|----|-------|----------|
| [DOCU-023](05-mcp/DOCU-023-mcp-protocol-handler.md) | MCP: Protocol Handler | 3-4h |
| [DOCU-024](05-mcp/DOCU-024-mcp-tool-definitions.md) | MCP: Tool Definitions | 2-3h |
| [DOCU-025](05-mcp/DOCU-025-cli-serve-command.md) | CLI: `docudocu serve` Command | 2h |

**Step Total**: 7-9 hours

---

## Step 6: Backend & Payment

| ID | Title | Estimate |
|----|-------|----------|
| [DOCU-026](06-backend/DOCU-026-license-generation-backend.md) | Backend: License Generation | 4-5h |
| [DOCU-027](06-backend/DOCU-027-payment-platform-setup.md) | Backend: Payment Platform Setup | 3-4h |

**Step Total**: 7-9 hours

---

## Step 7: Sync Command

| ID | Title | Estimate |
|----|-------|----------|
| [DOCU-028](07-sync/DOCU-028-package-json-parser.md) | Package.json Parser | 1-2h |
| [DOCU-029](07-sync/DOCU-029-pnpm-lockfile-parser.md) | PNPM Lockfile Parser | 2-3h |
| [DOCU-030](07-sync/DOCU-030-cli-sync-command.md) | CLI: `docudocu sync` Command | 3-4h |

**Step Total**: 6-9 hours

---

## Step 8: Search Quality

| ID | Title | Estimate |
|----|-------|----------|
| [DOCU-031](08-search-quality/DOCU-031-search-quality-100-percent.md) | Search Quality: 90% → 100% | 6-8h |

**Step Total**: 6-8 hours

---

## Grand Total

**Estimated Total**: 73-97 hours (~2-3 weeks full-time)

---

## Dependency Graph

```
DOCU-001 (License Core)
    ├── DOCU-002 (Activate Cmd)
    ├── DOCU-003 (License Cmd)
    └── DOCU-004 (Protected Wrapper)
            │
            ├── DOCU-009 (Update Cmd)
            │       └── DOCU-005, 006, 007, 008
            │
            ├── DOCU-017 (Index Cmd)
            │       └── DOCU-010, 011, 012, 013, 014, 015, 016
            │
            ├── DOCU-021 (Query Cmd)
            │       └── DOCU-018, 019, 020
            │
            ├── DOCU-022 (Status Cmd)
            │
            ├── DOCU-025 (Serve Cmd)
            │       └── DOCU-023, 024
            │
            └── DOCU-030 (Sync Cmd)
                    └── DOCU-028, 029

DOCU-026 (Backend)
    └── DOCU-027 (Payment)

DOCU-018 (Hybrid Search)
    └── DOCU-031 (Search Quality 100%)
```

---

## Critical Path

The minimum viable product (MVP) requires completing these issues in order:

1. **DOCU-001** → License verification
2. **DOCU-002** → Activate command
3. **DOCU-004** → Protected wrapper
4. **DOCU-005, 006, 007, 008** → Data infrastructure
5. **DOCU-009** → Update command ✓ *Can fetch docs*
6. **DOCU-010, 011, 012** → Parsing and chunking
7. **DOCU-013, 014, 015, 016** → Storage and indexes
8. **DOCU-017** → Index command ✓ *Can index docs*
9. **DOCU-018, 020** → Search engine
10. **DOCU-021** → Query command ✓ *Can search docs*
11. **DOCU-023, 024, 025** → MCP server ✓ *Claude Code integration*

Backend (DOCU-026, 027) can be done in parallel.
