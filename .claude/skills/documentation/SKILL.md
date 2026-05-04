# Documentation Skill

## When to Use

After completing a **parent issue** (e.g., "Step 2: Index Command"):
1. Update `CHANGELOG.md` with all notable additions
2. Create integration tests for the parent issue's full pipeline

## What to Document

For each completed parent issue, document:

- **Packages**: New packages created
- **Functions**: Public and notable private functions
- **Methods**: Struct methods
- **Constants**: Important constants with their values
- **Types**: Structs, interfaces, type aliases
- **Errors**: Exported error variables

## Format

```markdown
## Step N: Parent Issue Title

Brief description of what this step adds to the system.

### [DOCU-XXX] Sub-Issue Title

**Package**: `internal/package_name`

**Types**:
- `TypeName` - brief description

**Constants**:
- `CONSTANT_NAME = value` - what it's for

**Functions**:
- `FunctionName(params) returns` - what it does

**Methods**:
- `(receiver) MethodName(params) returns` - what it does

**Errors**:
- `ERROR_NAME` - when it occurs
```

## Example

```markdown
## Step 2: Index Command

Full indexing pipeline: normalize → parse → chunk → embed → index.

### [DOCU-010] Indexer: Text Normalization

**Package**: `internal/indexer`

**Types**:
- `NormalizedContent` - contains normalized text and SHA256 hash

**Functions**:
- `Normalize(raw []byte) NormalizedContent` - normalizes markdown content
```

## Integration Tests

Parent issues should have integration tests in `/integration` with **task-oriented naming**.

**Location**: `integration/<task_description>_test.go`

**Naming**: Describe the user task, not the feature:
- `index_documentation_from_files_test.go` (not `index_test.go`)
- `get_documentation_from_github_test.go` (not `update_test.go`)
- `search_documentation_test.go` (not `search_test.go`)

**What to test**:
- Full pipeline from input to output
- All components wired together correctly
- Persistence (save/load roundtrip)
- Edge cases specific to the task

**Example**: `integration/index_documentation_from_files_test.go`
- `TestIndexDocumentation_FullPipeline` - full normalize → parse → chunk → embed → index flow
- `TestIndexDocumentation_DevTokensSearchable` - Svelte tokens searchable in BM25
- `TestIndexDocumentation_ChunkMetadataComplete` - metadata correctly populated
- `TestIndexDocumentation_IncrementalByContentHash` - content_hash skips re-embedding

## Rules

1. Update CHANGELOG.md immediately after parent issue completion
2. Create integration tests for the parent issue's pipeline
3. Include ALL sub-issues, even if small
4. Use code formatting for types, functions, constants
5. Keep descriptions brief (one line)
6. Group by category (Types, Constants, Functions, etc.)
7. Include file paths when helpful: `internal/indexer/normalize.go:15`
