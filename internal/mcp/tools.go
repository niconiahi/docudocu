package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/search"
	"github.com/niconiahi/docudocu/internal/storage"
	"github.com/niconiahi/docudocu/internal/targets"
	"github.com/niconiahi/docudocu/internal/version"
)

// ToolDefinition defines an MCP tool
type ToolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

// TargetIndex holds indexes for a single target with lazy loading
type TargetIndex struct {
	target_id    string
	version      string
	vector_index *search.VectorIndex
	bm25_index   *search.BM25Index
	searcher     *search.HybridSearcher
	loaded       bool
	mutex        sync.Mutex
}

// ToolHandler manages tool definitions and execution
type ToolHandler struct {
	database *db.Database
	ollama   *embedding.OllamaClient
	indexes  map[string]*TargetIndex // target_id -> index
}

func NewToolHandler(database *db.Database, ollama *embedding.OllamaClient) *ToolHandler {
	handler := &ToolHandler{
		database: database,
		ollama:   ollama,
		indexes:  make(map[string]*TargetIndex),
	}

	// Discover all indexed targets
	for _, target := range targets.List() {
		current, error := version.GetCurrent(target.ID)
		if error != nil || current == nil {
			continue
		}

		// Check if index exists
		index_dir := storage.IndexDir(target.ID)
		vector_path := filepath.Join(index_dir, "vectors.gob")
		if !file_exists(vector_path) {
			continue
		}

		// Register for lazy loading
		handler.indexes[target.ID] = &TargetIndex{
			target_id: target.ID,
			version:   current.Version,
			loaded:    false,
		}
	}

	return handler
}

// IndexedTargetCount returns the number of indexed targets available
func (handler *ToolHandler) IndexedTargetCount() int {
	return len(handler.indexes)
}

// load_index lazily loads the index for a target
func (handler *ToolHandler) load_index(target_id string) (*TargetIndex, error) {
	target_index, exists := handler.indexes[target_id]
	if !exists {
		return nil, fmt.Errorf("no index for target: %s", target_id)
	}

	target_index.mutex.Lock()
	defer target_index.mutex.Unlock()

	if target_index.loaded {
		return target_index, nil
	}

	// Load indexes
	index_dir := storage.IndexDir(target_id)
	vector_path := filepath.Join(index_dir, "vectors.gob")
	bm25_path := filepath.Join(index_dir, "bm25.gob")

	target_index.vector_index = search.NewVectorIndex()
	if error := target_index.vector_index.Load(vector_path); error != nil {
		return nil, fmt.Errorf("failed to load vector index for %s: %w", target_id, error)
	}

	target_index.bm25_index = search.NewBM25Index()
	if error := target_index.bm25_index.Load(bm25_path); error != nil {
		return nil, fmt.Errorf("failed to load BM25 index for %s: %w", target_id, error)
	}

	target_index.searcher = search.NewHybridSearcherWithEmbedder(target_index.bm25_index, target_index.vector_index, handler.database, handler.ollama)
	target_index.loaded = true

	return target_index, nil
}

func (handler *ToolHandler) GetDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "docudocu_search",
			Description: "Search all indexed documentation libraries. Returns chunk fragments with file_path and anchor. For complete section content, call docudocu_get_section with the file_path and anchor from these results.",
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"query": {
						"type": "string",
						"description": "Natural language search query"
					},
					"top_k": {
						"type": "integer",
						"description": "Number of results (default: 5, max: 20)",
						"default": 5
					}
				},
				"required": ["query"]
			}`),
		},
		{
			Name:        "docudocu_get_section",
			Description: "Retrieve complete documentation section. Call this after docudocu_search to get the full section content (from heading to next same-level heading) instead of just the fragment. Pass file_path and anchor from search results.",
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"target": {
						"type": "string",
						"description": "Documentation target from search results (e.g., 'svelte', 'react')"
					},
					"file_path": {
						"type": "string",
						"description": "File path from search results"
					},
					"anchor": {
						"type": "string",
						"description": "Section anchor from search results"
					}
				},
				"required": ["target", "file_path", "anchor"]
			}`),
		},
		{
			Name:        "docudocu_get_context",
			Description: "Get formatted documentation context for LLM prompts. Searches and returns markdown with citations, optimized for context windows.",
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"query": {
						"type": "string",
						"description": "Query to get context for"
					},
					"max_tokens": {
						"type": "integer",
						"description": "Maximum tokens (default: 2000)",
						"default": 2000
					}
				},
				"required": ["query"]
			}`),
		},
		{
			Name:        "docudocu_list_sources",
			Description: "List all available documentation sources and their index status.",
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {},
				"required": []
			}`),
		},
		{
			Name:        "docudocu_status",
			Description: "Get detailed status of a documentation source (version, chunk count, index health).",
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"target": {
						"type": "string",
						"description": "Target ID (use docudocu_list_sources to see available targets)"
					}
				},
				"required": ["target"]
			}`),
		},
	}
}

func (handler *ToolHandler) Call(name string, arguments json.RawMessage) ([]ContentBlock, error) {
	switch name {
	case "docudocu_search":
		return handler.handle_search(arguments)
	case "docudocu_get_context":
		return handler.handle_get_context(arguments)
	case "docudocu_list_sources":
		return handler.handle_list_sources(arguments)
	case "docudocu_status":
		return handler.handle_status(arguments)
	case "docudocu_get_section":
		return handler.handle_get_section(arguments)
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

type search_args struct {
	Query string `json:"query"`
	TopK  int    `json:"top_k"`
}

func (handler *ToolHandler) handle_search(arguments json.RawMessage) ([]ContentBlock, error) {
	var args search_args
	if error := json.Unmarshal(arguments, &args); error != nil {
		return nil, fmt.Errorf("invalid arguments: %w", error)
	}

	if args.Query == "" {
		return nil, fmt.Errorf("query is required")
	}

	top_k := args.TopK
	if top_k <= 0 {
		top_k = 5
	}
	if top_k > 20 {
		top_k = 20
	}

	// Search all indexed targets (preprocessing and embedding handled internally)
	ctx := context.Background()
	results, metadata, error := handler.search_all_targets(ctx, args.Query, top_k)
	if error != nil {
		return nil, fmt.Errorf("search failed: %w", error)
	}

	// Build output with warnings if needed
	var output string

	// Add warning for missing terms
	if len(metadata.MissingTerms) > 0 {
		output += fmt.Sprintf("Note: No documentation found for: %s\n", strings.Join(metadata.MissingTerms, ", "))
		if len(metadata.FoundTerms) > 0 {
			output += fmt.Sprintf("Showing results for: %s\n", strings.Join(metadata.FoundTerms, ", "))
		}
		output += "\n"
	}

	// If no results OR all individual results have low confidence, return nothing
	// (noise is worse than nothing)
	if len(results) == 0 || search.HasLowConfidence(results) {
		if output == "" {
			output = fmt.Sprintf("No results found for query: %s", args.Query)
		} else {
			output += fmt.Sprintf("No results found for query: %s", args.Query)
		}
		return []ContentBlock{{Type: "text", Text: output}}, nil
	}

	// Format results
	output += search.FormatForCLI(results, true)
	return []ContentBlock{{Type: "text", Text: output}}, nil
}

// search_all_targets searches across all indexed targets and merges results.
// It handles query preprocessing and embedding internally.
// Returns results, aggregated metadata, and error.
func (handler *ToolHandler) search_all_targets(ctx context.Context, query string, top_k int) ([]search.SearchResult, search.SearchMetadata, error) {
	// Preprocess query to correct typos (done once for all targets)
	corrected_query := search.PreprocessQuery(query)

	// Generate embedding for corrected query (done once for all targets)
	query_embedding, error := handler.ollama.Embed(ctx, corrected_query)
	if error != nil {
		return nil, search.SearchMetadata{}, fmt.Errorf("failed to embed query: %w", error)
	}

	type scored_result struct {
		result   search.SearchResult
		target   string
		original float64
	}

	var all_results []scored_result
	aggregated_metadata := search.SearchMetadata{
		OriginalQuery:  query,
		CorrectedQuery: corrected_query,
	}

	// Track missing/found terms across all targets
	missing_terms_map := make(map[string]bool)
	found_terms_map := make(map[string]bool)

	// Search each target with corrected query
	for target_id := range handler.indexes {
		target_index, error := handler.load_index(target_id)
		if error != nil {
			// Log but continue with other targets
			continue
		}

		// Check vocabulary coverage for this target
		query_terms := search.Tokenize(corrected_query)
		coverage := target_index.bm25_index.CheckTerms(query_terms)
		for term, found := range coverage {
			if found {
				found_terms_map[term] = true
			} else {
				// Only mark as missing if not found in ANY target
				if !found_terms_map[term] {
					missing_terms_map[term] = true
				}
			}
		}

		// Get more candidates per target for better merging
		// Use corrected query for BM25, embedding for vector search
		results, error := target_index.searcher.Search(corrected_query, query_embedding, top_k*2, 0.4)
		if error != nil {
			continue
		}

		for _, result := range results {
			all_results = append(all_results, scored_result{
				result:   result,
				target:   target_id,
				original: result.Score,
			})
		}
	}

	// Build final missing terms list (missing from ALL targets)
	for term := range missing_terms_map {
		if !found_terms_map[term] {
			aggregated_metadata.MissingTerms = append(aggregated_metadata.MissingTerms, term)
		}
	}
	for term := range found_terms_map {
		aggregated_metadata.FoundTerms = append(aggregated_metadata.FoundTerms, term)
	}

	// Query expansion for "equivalent/alternative" queries
	// If query contains alternative intent words and has missing terms, expand and re-search
	if search.HasAlternativeIntent(query) && len(aggregated_metadata.MissingTerms) > 0 && len(handler.indexes) > 0 {
		// Get BM25 index from first target for vocabulary expansion
		for target_id := range handler.indexes {
			target_index, error := handler.load_index(target_id)
			if error != nil {
				continue
			}
			expanded_query := search.ExpandWithSimilarTerms(corrected_query, aggregated_metadata.MissingTerms, target_index.bm25_index)
			if expanded_query != corrected_query {
				// Re-embed with expanded query
				expanded_embedding, error := handler.ollama.Embed(ctx, expanded_query)
				if error == nil {
					// Re-search all targets with expanded query
					all_results = nil // Reset results
					for target_id := range handler.indexes {
						target_index, error := handler.load_index(target_id)
						if error != nil {
							continue
						}
						results, error := target_index.searcher.Search(expanded_query, expanded_embedding, top_k*2, 0.4)
						if error != nil {
							continue
						}
						for _, result := range results {
							all_results = append(all_results, scored_result{
								result:   result,
								target:   target_id,
								original: result.Score,
							})
						}
					}
				}
			}
			break // Only need one BM25 index for vocabulary
		}
	}

	if len(all_results) == 0 {
		aggregated_metadata.Confidence = "none"
		return nil, aggregated_metadata, nil
	}

	// Normalize scores across all results using min-max
	min_score := all_results[0].original
	max_score := all_results[0].original
	for _, r := range all_results {
		if r.original < min_score {
			min_score = r.original
		}
		if r.original > max_score {
			max_score = r.original
		}
	}

	score_range := max_score - min_score
	for i := range all_results {
		if score_range > 0 {
			all_results[i].result.Score = (all_results[i].original - min_score) / score_range
		} else {
			all_results[i].result.Score = 0.5
		}
	}

	// Sort by normalized score
	sort.Slice(all_results, func(i, j int) bool {
		return all_results[i].result.Score > all_results[j].result.Score
	})

	// Apply quality filtering to remove noise
	filtered := make([]scored_result, 0, len(all_results))
	for i, r := range all_results {
		// Skip if below minimum score threshold
		if r.result.Score < search.MIN_RESULT_SCORE {
			continue
		}

		// Detect score gap (cliff detection)
		if len(filtered) > 0 {
			previous_score := filtered[len(filtered)-1].result.Score
			if r.result.Score < previous_score*search.SCORE_GAP_THRESHOLD {
				break
			}
		}

		filtered = append(filtered, r)

		// Stop if we have enough
		if len(filtered) >= top_k {
			break
		}

		_ = i // silence unused variable warning
	}
	all_results = filtered

	// Extract results
	final_results := make([]search.SearchResult, len(all_results))
	for i, r := range all_results {
		final_results[i] = r.result
	}

	// Calculate confidence
	if len(final_results) == 0 {
		aggregated_metadata.Confidence = "none"
	} else if len(aggregated_metadata.MissingTerms) > 0 {
		// Has missing terms - check if results are still good
		max_confidence := search.GetMaxConfidence(final_results)
		if max_confidence >= search.CONFIDENCE_HIGH_THRESHOLD {
			aggregated_metadata.Confidence = "medium"
		} else {
			aggregated_metadata.Confidence = "low"
		}
	} else {
		max_confidence := search.GetMaxConfidence(final_results)
		if max_confidence >= search.CONFIDENCE_HIGH_THRESHOLD {
			aggregated_metadata.Confidence = "high"
		} else if max_confidence >= search.CONFIDENCE_LOW_THRESHOLD {
			aggregated_metadata.Confidence = "medium"
		} else {
			aggregated_metadata.Confidence = "low"
		}
	}

	return final_results, aggregated_metadata, nil
}

type get_context_args struct {
	Query     string `json:"query"`
	MaxTokens int    `json:"max_tokens"`
}

func (handler *ToolHandler) handle_get_context(arguments json.RawMessage) ([]ContentBlock, error) {
	var args get_context_args
	if error := json.Unmarshal(arguments, &args); error != nil {
		return nil, fmt.Errorf("invalid arguments: %w", error)
	}

	if args.Query == "" {
		return nil, fmt.Errorf("query is required")
	}

	max_tokens := args.MaxTokens
	if max_tokens <= 0 {
		max_tokens = 2000
	}

	// Search all targets (preprocessing and embedding handled internally)
	ctx := context.Background()
	results, metadata, error := handler.search_all_targets(ctx, args.Query, 10)
	if error != nil {
		return nil, fmt.Errorf("search failed: %w", error)
	}

	// Build output with warnings if needed
	var prefix string

	// Add warning for missing terms
	if len(metadata.MissingTerms) > 0 {
		prefix += fmt.Sprintf("Note: No documentation found for: %s\n", strings.Join(metadata.MissingTerms, ", "))
		if len(metadata.FoundTerms) > 0 {
			prefix += fmt.Sprintf("Showing results for: %s\n", strings.Join(metadata.FoundTerms, ", "))
		}
		prefix += "\n"
	}

	// If no results OR all individual results have low confidence, return nothing
	// (noise is worse than nothing)
	if len(results) == 0 || search.HasLowConfidence(results) {
		message := fmt.Sprintf("No documentation found for: %s", args.Query)
		if prefix != "" {
			message = prefix + message
		}
		return []ContentBlock{{Type: "text", Text: message}}, nil
	}

	// Format as LLM context (use "all" to indicate multi-target)
	config := search.FormatConfig{
		MaxTokens:       max_tokens,
		IncludeCitation: true,
		IncludeScores:   false,
	}
	formatted := search.FormatContext(results, args.Query, "all", config)

	// Prepend warnings if any
	output := prefix + formatted.Context

	return []ContentBlock{{Type: "text", Text: output}}, nil
}

func (handler *ToolHandler) handle_list_sources(arguments json.RawMessage) ([]ContentBlock, error) {
	all_targets := targets.List()

	var output string
	output += "Available documentation sources:\n\n"

	for _, target := range all_targets {
		current, _ := version.GetCurrent(target.ID)

		status := "Not downloaded"
		if current != nil {
			// Check if indexed
			index_dir := storage.IndexDir(target.ID)
			vector_path := filepath.Join(index_dir, "vectors.gob")
			if file_exists(vector_path) {
				status = fmt.Sprintf("v%s (indexed)", current.Version)
			} else {
				status = fmt.Sprintf("v%s (not indexed)", current.Version)
			}
		}

		output += fmt.Sprintf("- %s (%s): %s\n", target.Name, target.ID, status)
	}

	return []ContentBlock{{Type: "text", Text: output}}, nil
}

type status_args struct {
	Target string `json:"target"`
}

func (handler *ToolHandler) handle_status(arguments json.RawMessage) ([]ContentBlock, error) {
	var args status_args
	if error := json.Unmarshal(arguments, &args); error != nil {
		return nil, fmt.Errorf("invalid arguments: %w", error)
	}

	if args.Target == "" {
		return nil, fmt.Errorf("target is required")
	}

	target, error := targets.Get(args.Target)
	if error != nil {
		return nil, fmt.Errorf("unknown target: %s", args.Target)
	}

	var output string
	output += fmt.Sprintf("%s Documentation Status\n", target.Name)
	output += "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n"

	// Version info
	current, _ := version.GetCurrent(target.ID)
	if current == nil {
		output += "Version: Not downloaded\n"
		output += fmt.Sprintf("Action: Run 'docudocu update %s@<version>' to download\n", target.ID)
	} else {
		output += fmt.Sprintf("Version: %s\n", current.Version)
		output += fmt.Sprintf("Fetched: %s\n", current.FetchedAt.Format("2006-01-02 15:04:05"))
		output += fmt.Sprintf("Size: %d bytes\n", current.SizeBytes)
	}

	output += "\n"

	// Index info
	if current != nil {
		database, error := db.Open()
		if error == nil {
			defer database.Close()
			index_state, _ := database.GetIndexState(target.ID, current.Version)
			if index_state != nil {
				output += fmt.Sprintf("Index: Ready (%d chunks)\n", index_state.ChunkCount)
				output += fmt.Sprintf("Indexed: %s\n", index_state.IndexedAt.Format("2006-01-02 15:04:05"))
			} else {
				output += "Index: Not indexed\n"
				output += fmt.Sprintf("Action: Run 'docudocu index %s' to build index\n", target.ID)
			}
		}
	}

	return []ContentBlock{{Type: "text", Text: output}}, nil
}

type get_section_args struct {
	Target   string `json:"target"`
	FilePath string `json:"file_path"`
	Anchor   string `json:"anchor"`
}

func (handler *ToolHandler) handle_get_section(arguments json.RawMessage) ([]ContentBlock, error) {
	var args get_section_args
	if error := json.Unmarshal(arguments, &args); error != nil {
		return nil, fmt.Errorf("invalid arguments: %w", error)
	}

	if args.Target == "" {
		return nil, fmt.Errorf("target is required")
	}
	if args.FilePath == "" {
		return nil, fmt.Errorf("file_path is required")
	}
	if args.Anchor == "" {
		return nil, fmt.Errorf("anchor is required")
	}

	// Get the current version for this target
	target_index, exists := handler.indexes[args.Target]
	if !exists {
		return nil, fmt.Errorf("target not indexed: %s", args.Target)
	}

	// Extract the section
	section, error := search.ExtractSection(args.Target, target_index.version, args.FilePath, args.Anchor)
	if error != nil {
		return nil, fmt.Errorf("failed to read section: %w", error)
	}

	if section == nil {
		return []ContentBlock{{
			Type: "text",
			Text: fmt.Sprintf("Section not found: %s#%s in %s", args.FilePath, args.Anchor, args.Target),
		}}, nil
	}

	// Format output
	var output string
	output += fmt.Sprintf("## %s\n", section.Title)
	output += fmt.Sprintf("Source: %s#%s\n\n", args.FilePath, args.Anchor)
	output += section.Content

	return []ContentBlock{{Type: "text", Text: output}}, nil
}

func file_exists(path string) bool {
	_, error := os.Stat(path)
	return error == nil
}
