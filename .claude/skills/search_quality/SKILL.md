# Search Quality Skill

## Rule

**NEVER write library-specific hardcoded patterns.**

All search quality improvements must be:
1. **Algorithmic** - Use data science techniques, not pattern matching
2. **Generic** - Work for ANY documentation, not just Svelte/SvelteKit
3. **Learned from data** - Patterns should emerge from indexed content, not be hardcoded

## Anti-Patterns (HARD NO)

```go
// NEVER DO THIS:
migration_patterns := []string{
    "svelte 5", "sveltekit 2",  // Library-specific
    "$state", "$derived",        // Svelte-specific syntax
    "on:click", "onclick",       // Framework-specific
}

// NEVER DO THIS:
if strings.Contains(query, "svelte") {
    // Library-specific logic
}
```

## Correct Approaches

### 1. Use Document Metadata
Extract patterns from the indexed content itself:
- File paths (e.g., `*-migration-guide.md` → migration content)
- Section headings (e.g., "Breaking changes", "Upgrade guide")
- Content structure (before/after code blocks)

### 2. Statistical Methods
- TF-IDF weighting
- Co-occurrence analysis
- Topic modeling
- Cluster analysis of document embeddings

### 3. Query-Document Relationship
- Term overlap scoring
- Semantic similarity (embeddings)
- BM25 with proper tokenization

### 4. Structural Signals
Detect patterns in HOW content is organized:
- Comparison sections have "vs", "or", side-by-side patterns
- Migration docs have old→new transformations
- Reference docs have function signatures, parameter lists

## Example: Migration Query Detection (GENERIC)

Instead of hardcoding "svelte 5", detect migration intent algorithmically:

```go
// GOOD: Detect version numbers generically
func has_version_pattern(query string) bool {
    // Matches: "5.0", "v5", "version 5", "@5.16.0"
    version_regex := regexp.MustCompile(`(?i)(v\d+|\d+\.\d+|version\s+\d+|@\d+\.\d+)`)
    return version_regex.MatchString(query)
}

// GOOD: Detect migration docs from file path patterns
func is_migration_doc(filepath string) bool {
    path_lower := strings.ToLower(filepath)
    return strings.Contains(path_lower, "migration") ||
           strings.Contains(path_lower, "upgrade") ||
           strings.Contains(path_lower, "breaking")
}

// GOOD: Detect transformation patterns in content
func has_transformation_pattern(content string) bool {
    // Detects: "→", "->", "before/after", "old/new"
    return strings.Contains(content, "→") ||
           strings.Contains(content, "->") ||
           (strings.Contains(content, "before") && strings.Contains(content, "after"))
}
```

## Questions to Ask Yourself

Before implementing a search quality fix:

1. **Would this work for React docs? Python docs? Any docs?**
   - If no → find a generic approach

2. **Am I hardcoding domain knowledge?**
   - If yes → extract that knowledge from the indexed data instead

3. **Can this pattern be detected structurally?**
   - Version numbers follow patterns (v5, 5.0, @5.16.0)
   - Migration docs have specific file naming conventions
   - Comparisons have structural markers

## Summary

- Generic patterns: OK (version numbers, file paths, structural markers)
- Library patterns: NEVER (svelte, $state, on:click)
- Hardcoded lists: AVOID (use regex, structural analysis, or learn from data)
