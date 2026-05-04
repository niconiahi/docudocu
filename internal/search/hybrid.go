package search

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/niconiahi/docudocu/internal/db"
)

// Embedder interface for generating embeddings
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

// Scoring constants - generic for any documentation
const (
	// File name matching (generic - works for any library)
	FILENAME_EXACT_MATCH_BOOST = 0.35 // Query term matches filename exactly
	FILENAME_CONTAINS_BOOST    = 0.15 // Query term appears in filename

	// Content matching (generic)
	HEADING_MATCH_BOOST       = 0.25 // Query matches heading/anchor
	EXACT_CONTENT_MATCH_BOOST = 0.10 // Query appears verbatim in content
	TERM_DENSITY_MULTIPLIER   = 0.20 // Multiplied by term density ratio

	// Topic relevance scoring (Solution 3)
	// These create a larger gap between docs ABOUT a topic vs docs that MENTION it
	TOPIC_MATCH_MULTIPLIER   = 0.50 // Additional boost when query is the topic (in heading)
	TOPIC_DENSITY_MULTIPLIER = 0.30 // Boost based on keyword frequency (occurrences/100 chars)
	TOPIC_MISMATCH_PENALTY   = 0.20 // Penalty when single-term query doesn't match heading

	// Query term coverage penalty - penalize results that only match a fraction of query terms
	LOW_TERM_COVERAGE_PENALTY = -1.50 // Very strong penalty when only 1 of 2 terms match
	MIN_TERM_COVERAGE         = 0.51  // Minimum term coverage threshold (>50%)

	// Term co-occurrence boost - boost when multiple query terms appear in same heading
	TERM_COOCCURRENCE_BOOST = 0.80 // Strong boost per additional term in heading (beyond first)

	// Exact special token boost - boost when content contains exact special tokens from query
	EXACT_SPECIAL_TOKEN_BOOST = 1.00 // Very strong boost for each special token (on:click, $state, etc.) found

	// Broad query handling - boost overview/intro sections
	OVERVIEW_SECTION_BOOST = 0.30 // Boost for intro/overview sections on broad queries
	BROAD_QUERY_MAX_TERMS  = 2    // Queries with <= this many terms are "broad"

	// Multi-term query balancing
	MULTI_TERM_MIN_TERMS = 3 // Queries with >= this many terms get balanced results
	MIN_RESULTS_PER_TERM = 2 // Minimum results to include per query term before filling by score

	// Skip auto-generated content (common pattern across libraries)
	SKIP_GENERATED_PATHS = true // Skip .generated/, generated/, _generated/

	// Content quality filtering
	MIN_CONTENT_CHARS = 50  // Minimum characters for a result to be included (filters index pages)
	MAX_LINK_RATIO    = 0.7 // If > 70% of content is markdown links, likely TOC

	// Link list section penalty (Further reading, See also, etc.)
	LINK_LIST_PENALTY = -0.25 // Negative boost for link-heavy sections

	// Title/heading boost
	TITLE_BOOST_FACTOR = 1.3 // Multiplier for results with query terms in title/heading

	// Query intent detection boosts
	COMPARISON_SECTION_BOOST = 0.30  // Boost for comparison sections on comparison queries
	CODE_ONLY_PENALTY        = -0.15 // Penalty for code-only chunks on comparison queries

	// Glossary/definition document boost (generic pattern across any documentation)
	// Files in glossary/definitions/terminology paths provide authoritative definitions
	GLOSSARY_DOC_BOOST = 0.35 // Boost for glossary/definition docs
)

// QueryIntent represents the detected intent of a search query
type QueryIntent int

const (
	INTENT_GENERAL QueryIntent = iota
	INTENT_COMPARISON
	INTENT_HOWTO
	INTENT_DEFINITION
	INTENT_MIGRATION
)

// Migration intent boost
const (
	MIGRATION_DOC_BOOST = 0.40 // Boost for migration/upgrade docs on migration queries
)

// SearchResult contains a chunk with its search score and metadata
type SearchResult struct {
	ChunkID     string
	Score       float64
	Confidence  float64 // 0.0-1.0 confidence score based on match quality
	FilePath    string
	HeadingPath []string
	Anchor      string
	Content     string
	HasCode     bool
	TokenCount  int
}

// SearchMetadata contains information about the search quality and coverage
type SearchMetadata struct {
	MissingTerms   []string // Query terms not found in the vocabulary
	FoundTerms     []string // Query terms that were found
	Confidence     string   // "high", "medium", "low", or "none"
	OriginalQuery  string   // Original query before preprocessing
	CorrectedQuery string   // Query after typo correction
}

// ConfidenceLevel returns a human-readable confidence level
func (metadata *SearchMetadata) ConfidenceLevel() string {
	return metadata.Confidence
}

// HasMissingTerms returns true if any query terms were not found in the vocabulary
func (metadata *SearchMetadata) HasMissingTerms() bool {
	return len(metadata.MissingTerms) > 0
}

// Confidence thresholds
const (
	CONFIDENCE_HIGH_THRESHOLD = 0.7 // Scores above this are high confidence
	CONFIDENCE_LOW_THRESHOLD  = 0.3 // Scores below this trigger "no strong match" warning
)

// HybridSearcher combines BM25 and vector search
type HybridSearcher struct {
	bm25     *BM25Index
	vector   *VectorIndex
	database *db.Database
	embedder Embedder // Optional embedder for SearchQuery method
}

func NewHybridSearcher(bm25 *BM25Index, vector *VectorIndex, database *db.Database) *HybridSearcher {
	return &HybridSearcher{
		bm25:     bm25,
		vector:   vector,
		database: database,
	}
}

// NewHybridSearcherWithEmbedder creates a searcher with an embedder for the SearchQuery method
func NewHybridSearcherWithEmbedder(bm25 *BM25Index, vector *VectorIndex, database *db.Database, embedder Embedder) *HybridSearcher {
	return &HybridSearcher{
		bm25:     bm25,
		vector:   vector,
		database: database,
		embedder: embedder,
	}
}

// SearchQuery performs hybrid search with automatic query preprocessing and embedding.
// This is the recommended entry point - it handles typo correction internally.
func (searcher *HybridSearcher) SearchQuery(ctx context.Context, query string, top_k int, alpha float64) ([]SearchResult, error) {
	results, _, error := searcher.SearchQueryWithMetadata(ctx, query, top_k, alpha)
	return results, error
}

// SearchQueryWithMetadata performs hybrid search and returns metadata about the search.
// This includes information about missing terms, confidence, and query corrections.
func (searcher *HybridSearcher) SearchQueryWithMetadata(ctx context.Context, query string, top_k int, alpha float64) ([]SearchResult, SearchMetadata, error) {
	metadata := SearchMetadata{
		OriginalQuery: query,
	}

	if searcher.embedder == nil {
		return nil, metadata, fmt.Errorf("SearchQuery requires an embedder - use NewHybridSearcherWithEmbedder or call Search directly")
	}

	// Preprocess query to correct typos
	// Pass BM25 vocabulary to avoid correcting valid indexed terms
	corrected_query := PreprocessQueryWithVocab(query, searcher.bm25)
	metadata.CorrectedQuery = corrected_query

	// Check vocabulary coverage for corrected query terms
	query_terms := extract_query_terms(strings.ToLower(corrected_query))
	coverage := searcher.bm25.CheckTerms(query_terms)

	for term, found := range coverage {
		if found {
			metadata.FoundTerms = append(metadata.FoundTerms, term)
		} else {
			metadata.MissingTerms = append(metadata.MissingTerms, term)
		}
	}

	// Query expansion for "equivalent/alternative" queries
	// If query contains these intent words and has missing terms, find similar vocab terms
	expanded_query := corrected_query
	if HasAlternativeIntent(corrected_query) && len(metadata.MissingTerms) > 0 {
		expanded_query = ExpandWithSimilarTerms(corrected_query, metadata.MissingTerms, searcher.bm25)
	}

	// Generate embedding for expanded query
	query_embedding, error := searcher.embedder.Embed(ctx, expanded_query)
	if error != nil {
		return nil, metadata, fmt.Errorf("failed to embed query: %w", error)
	}

	// Run hybrid search with expanded query
	results, error := searcher.Search(expanded_query, query_embedding, top_k, alpha)
	if error != nil {
		return nil, metadata, error
	}

	// Apply quality filtering to remove noise
	results = FilterByQuality(results)

	// Calculate confidence based on results
	metadata.Confidence = calculate_search_confidence(results, metadata.MissingTerms)

	return results, metadata, nil
}

// calculate_search_confidence determines overall confidence level for search results
func calculate_search_confidence(results []SearchResult, missing_terms []string) string {
	if len(results) == 0 {
		return "none"
	}

	// If all query terms are missing, confidence is low
	if len(missing_terms) > 0 && len(results) > 0 {
		// Check if any result actually has high relevance despite missing terms
		max_confidence := GetMaxConfidence(results)
		if max_confidence < CONFIDENCE_LOW_THRESHOLD {
			return "low"
		}
	}

	// Check top result's confidence
	top_score := results[0].Score
	max_confidence := GetMaxConfidence(results)

	if max_confidence >= CONFIDENCE_HIGH_THRESHOLD && top_score >= 0.5 {
		return "high"
	} else if max_confidence >= CONFIDENCE_LOW_THRESHOLD {
		return "medium"
	}

	return "low"
}

// Search performs hybrid search combining BM25 and vector results
// alpha controls the weighting: 0 = BM25 only, 1 = vector only, 0.5 = equal weight
func (searcher *HybridSearcher) Search(query string, query_embedding []float32, top_k int, alpha float64) ([]SearchResult, error) {
	// Clamp alpha to valid range
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}

	// Get more candidates than top_k to account for deduplication
	candidate_k := top_k * 3
	if candidate_k < 20 {
		candidate_k = 20
	}

	// Get BM25 results with fuzzy matching for typo tolerance
	bm25_results := searcher.bm25.SearchWithFuzzy(query, candidate_k)

	// Get vector results
	vector_results := searcher.vector.Search(query_embedding, candidate_k)

	// Normalize and combine scores
	combined := combine_results(bm25_results, vector_results, alpha)

	// NOTE: We intentionally do NOT limit to top_k here.
	// We need to process more candidates so that multi-term balancing
	// can ensure term coverage. The limit is applied AFTER balancing.

	// Fetch chunk metadata and apply generic scoring
	query_lower := strings.ToLower(query)
	query_terms := extract_query_terms(query_lower)

	results := make([]SearchResult, 0, len(combined))
	for _, scored := range combined {
		chunk, error := searcher.database.GetChunk(scored.chunk_id)
		if error != nil {
			return nil, error
		}
		if chunk == nil {
			continue
		}

		// Skip auto-generated content (common pattern)
		if SKIP_GENERATED_PATHS && is_generated_path(chunk.FilePath) {
			continue
		}

		// Skip minimal content (likely index/navigation pages)
		if len(chunk.Content) < MIN_CONTENT_CHARS {
			continue
		}

		// Skip TOC-only pages (mostly links)
		if is_toc_only(chunk.Content) {
			continue
		}

		// Apply generic relevance scoring
		final_score := scored.score + compute_relevance_boost(chunk, query_lower, query_terms)

		// Compute confidence score
		confidence := compute_confidence(chunk, query_lower, query_terms, final_score)

		results = append(results, SearchResult{
			ChunkID:     chunk.ID,
			Score:       final_score,
			Confidence:  confidence,
			FilePath:    chunk.FilePath,
			HeadingPath: chunk.HeadingPath,
			Anchor:      chunk.Anchor,
			Content:     chunk.Content,
			HasCode:     chunk.HasCode,
			TokenCount:  chunk.TokenCount,
		})
	}

	// Re-sort after applying boosts
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// Deduplicate by content similarity (same file+anchor or similar content)
	results = deduplicate_results(results)

	// Apply title boost to prioritize results with query terms in title/heading
	results = ApplyTitleBoost(results, query_terms)

	// Balance multi-term queries to ensure term coverage
	if is_multi_term_query(query_terms) {
		results = balance_multi_term_results(results, query_terms, top_k)
	}

	// Apply final top_k limit (balancing already handles this, but non-balanced results need it)
	if len(results) > top_k {
		results = results[:top_k]
	}

	return results, nil
}

// compute_relevance_boost calculates generic relevance boosts for a chunk
func compute_relevance_boost(chunk *db.StoredChunk, query_lower string, query_terms []string) float64 {
	var boost float64

	content_lower := strings.ToLower(chunk.Content)
	filename := strings.ToLower(filepath.Base(chunk.FilePath))
	filename_no_ext := strings.TrimSuffix(filename, filepath.Ext(filename))
	// Remove numeric prefix (e.g., "02-$state" → "$state")
	filename_no_ext = strip_numeric_prefix(filename_no_ext)

	// 1. File name matching (generic)
	boost += compute_filename_boost(filename_no_ext, query_terms)

	// 2. Heading/anchor matching (generic)
	boost += compute_heading_boost(chunk.HeadingPath, chunk.Anchor, query_terms)

	// 3. Exact content match (generic)
	if strings.Contains(content_lower, query_lower) {
		boost += EXACT_CONTENT_MATCH_BOOST
	}

	// 4. Term density scoring (generic)
	boost += compute_term_density_boost(content_lower, query_terms)

	// 5. Broad query boost - prefer overview/intro sections
	if is_broad_query(query_terms) && is_overview_section(chunk) {
		boost += OVERVIEW_SECTION_BOOST
	}

	// 6. Link list section penalty
	if is_link_list_section(chunk) {
		boost += LINK_LIST_PENALTY
	}

	// 7. Query intent-based boosts
	intent := detect_query_intent(query_lower)
	boost += compute_intent_boost(chunk, intent)

	// 8. Topic relevance scoring - creates gap between "about X" and "mentions X" docs
	boost += compute_topic_relevance_boost(chunk, query_terms)

	// 9. Query term coverage penalty - penalize results that only match few query terms
	boost += compute_term_coverage_penalty(content_lower, query_terms)

	// 10. Term co-occurrence boost - boost when multiple query terms appear in same heading
	boost += compute_cooccurrence_boost(chunk, query_terms)

	// 11. Exact special token boost - boost when content contains special tokens from query
	boost += compute_exact_special_token_boost(chunk.Content, query_lower)

	// 12. Glossary/definition document boost - glossary docs are authoritative definitions
	if is_glossary_doc(chunk.FilePath) {
		boost += GLOSSARY_DOC_BOOST
	}

	return boost
}

// detect_query_intent analyzes the query to determine user intent
func detect_query_intent(query_lower string) QueryIntent {
	// Migration patterns - GENERIC version detection (no library names!)
	// Detects: "word 5", "v5", "@5.16.0", "version 5", "migrate", "upgrade"
	if has_version_pattern(query_lower) || has_migration_keywords(query_lower) {
		return INTENT_MIGRATION
	}

	// Comparison patterns
	comparison_patterns := []string{
		"difference", " vs ", "versus", "compare", "comparing",
		"differ", "distinction", " or ",
	}
	for _, pattern := range comparison_patterns {
		if strings.Contains(query_lower, pattern) {
			return INTENT_COMPARISON
		}
	}

	// How-to patterns
	howto_patterns := []string{
		"how to", "how do i", "how can i", "how should",
		"steps to", "guide to", "tutorial",
	}
	for _, pattern := range howto_patterns {
		if strings.Contains(query_lower, pattern) {
			return INTENT_HOWTO
		}
	}

	// Definition patterns
	definition_patterns := []string{
		"what is", "what are", "what does", "explain",
		"meaning of", "definition of",
	}
	for _, pattern := range definition_patterns {
		if strings.Contains(query_lower, pattern) {
			return INTENT_DEFINITION
		}
	}

	return INTENT_GENERAL
}

// Version pattern regex - matches generic version indicators (no library names!)
// Patterns: "word 5", "v5", "v5.0", "@5.16.0", "version 5"
var version_pattern = regexp.MustCompile(`(?i)(\b\w+\s+\d+\b|v\d+(\.\d+)?|@\d+\.\d+|version\s+\d+)`)

// has_version_pattern detects version numbers in queries (generic, not library-specific)
func has_version_pattern(query string) bool {
	return version_pattern.MatchString(query)
}

// has_migration_keywords detects generic migration/upgrade keywords
func has_migration_keywords(query string) bool {
	keywords := []string{"migrate", "migration", "upgrade", "upgrading", "breaking"}
	for _, keyword := range keywords {
		if strings.Contains(query, keyword) {
			return true
		}
	}
	return false
}

// is_migration_doc detects migration docs from file path patterns (generic)
func is_migration_doc(filepath string) bool {
	path_lower := strings.ToLower(filepath)
	return strings.Contains(path_lower, "migration") ||
		strings.Contains(path_lower, "upgrade") ||
		strings.Contains(path_lower, "breaking") ||
		strings.Contains(path_lower, "changelog")
}

// is_glossary_doc detects glossary/definition docs from file path patterns (generic)
// These provide authoritative definitions and should rank highly for concept queries.
func is_glossary_doc(filepath string) bool {
	path_lower := strings.ToLower(filepath)
	return strings.Contains(path_lower, "glossary") ||
		strings.Contains(path_lower, "definitions") ||
		strings.Contains(path_lower, "terminology") ||
		strings.Contains(path_lower, "concepts")
}

// compute_intent_boost applies intent-specific boosts to a chunk
func compute_intent_boost(chunk *db.StoredChunk, intent QueryIntent) float64 {
	var boost float64

	switch intent {
	case INTENT_MIGRATION:
		// Boost migration/upgrade docs detected by file path patterns
		if is_migration_doc(chunk.FilePath) {
			boost += MIGRATION_DOC_BOOST
		}

	case INTENT_COMPARISON:
		// Boost comparison sections
		if is_comparison_section(chunk) {
			boost += COMPARISON_SECTION_BOOST
		}
		// Penalize code-only chunks (likely incidental mentions)
		if chunk.HasCode && is_code_heavy(chunk.Content) {
			boost += CODE_ONLY_PENALTY
		}

	case INTENT_HOWTO:
		// Boost sections with procedural content indicators
		if has_procedural_content(chunk.Content) {
			boost += 0.15
		}

	case INTENT_DEFINITION:
		// Boost overview/intro sections for definitions
		if is_overview_section(chunk) {
			boost += 0.20
		}
	}

	return boost
}

// is_comparison_section checks if a chunk is a comparison or "vs" section
func is_comparison_section(chunk *db.StoredChunk) bool {
	comparison_indicators := []string{
		"vs", "versus", "comparison", "difference", "comparing",
		"or", "alternatively",
	}

	// Check heading path
	for _, heading := range chunk.HeadingPath {
		heading_lower := strings.ToLower(heading)
		for _, indicator := range comparison_indicators {
			if strings.Contains(heading_lower, indicator) {
				return true
			}
		}
	}

	// Check anchor
	anchor_lower := strings.ToLower(chunk.Anchor)
	for _, indicator := range comparison_indicators {
		if strings.Contains(anchor_lower, indicator) {
			return true
		}
	}

	return false
}

// is_code_heavy checks if content is primarily code blocks
func is_code_heavy(content string) bool {
	code_fence_count := strings.Count(content, "```")
	total_length := len(content)

	if total_length == 0 {
		return false
	}

	// Find total code block length
	code_length := 0
	in_code := false
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			in_code = !in_code
			continue
		}
		if in_code {
			code_length += len(line) + 1
		}
	}

	// More than 70% code is "code heavy"
	return code_fence_count >= 2 && float64(code_length)/float64(total_length) > 0.7
}

// has_procedural_content checks if content has step-by-step or tutorial elements
func has_procedural_content(content string) bool {
	procedural_indicators := []string{
		"step 1", "step 2", "first,", "then,", "finally,",
		"1.", "2.", "3.", "next,", "now ",
	}

	content_lower := strings.ToLower(content)
	for _, indicator := range procedural_indicators {
		if strings.Contains(content_lower, indicator) {
			return true
		}
	}

	return false
}

// is_broad_query detects single-keyword or two-keyword queries that benefit from overview docs
func is_broad_query(query_terms []string) bool {
	return len(query_terms) <= BROAD_QUERY_MAX_TERMS
}

// is_multi_term_query detects queries with multiple significant terms that need balancing
func is_multi_term_query(query_terms []string) bool {
	return len(query_terms) >= MULTI_TERM_MIN_TERMS
}

// balance_multi_term_results ensures results cover all major query terms.
// It uses two phases:
// 1. Ensure each term gets at least MIN_RESULTS_PER_TERM results (if available)
// 2. Fill remaining slots with highest-scoring results
func balance_multi_term_results(results []SearchResult, query_terms []string, top_k int) []SearchResult {
	if len(results) == 0 || len(query_terms) < MULTI_TERM_MIN_TERMS {
		return results
	}

	// Group results by ALL terms they match (not just primary)
	term_results := make(map[string][]SearchResult)
	for _, result := range results {
		matching_terms := find_all_matching_terms(result, query_terms)
		for _, term := range matching_terms {
			term_results[term] = append(term_results[term], result)
		}
	}

	// Track which terms have any results
	active_terms := make([]string, 0, len(query_terms))
	for _, term := range query_terms {
		if len(term_results[term]) > 0 {
			active_terms = append(active_terms, term)
		}
	}

	// If only one or no terms have results, return original order
	if len(active_terms) <= 1 {
		return results
	}

	var balanced []SearchResult
	seen := make(map[string]bool)
	term_counts := make(map[string]int)

	// Phase 1: Ensure minimum coverage per term (round-robin until each has MIN_RESULTS_PER_TERM)
	term_indexes := make(map[string]int)
	for {
		added_this_round := false
		all_terms_satisfied := true

		for _, term := range active_terms {
			// Check if this term needs more results
			if term_counts[term] >= MIN_RESULTS_PER_TERM {
				continue
			}
			all_terms_satisfied = false

			// Try to add a result for this term
			idx := term_indexes[term]
			for idx < len(term_results[term]) {
				result := term_results[term][idx]
				term_indexes[term] = idx + 1
				idx++

				if seen[result.ChunkID] {
					continue
				}

				balanced = append(balanced, result)
				seen[result.ChunkID] = true
				term_counts[term]++
				added_this_round = true
				break
			}

			if len(balanced) >= top_k {
				break
			}
		}

		if len(balanced) >= top_k || all_terms_satisfied || !added_this_round {
			break
		}
	}

	// Phase 2: Fill remaining slots with highest-scoring results (by original order)
	for _, result := range results {
		if len(balanced) >= top_k {
			break
		}
		if !seen[result.ChunkID] {
			balanced = append(balanced, result)
			seen[result.ChunkID] = true
		}
	}

	// Re-sort balanced results by score to maintain quality ranking
	sort.Slice(balanced, func(i, j int) bool {
		return balanced[i].Score > balanced[j].Score
	})

	return balanced
}

// find_all_matching_terms returns all query terms that a result contains
func find_all_matching_terms(result SearchResult, query_terms []string) []string {
	content_lower := strings.ToLower(result.Content)
	anchor_lower := strings.ToLower(result.Anchor)
	filename_lower := strings.ToLower(result.FilePath)

	heading_lower := ""
	for _, h := range result.HeadingPath {
		heading_lower += " " + strings.ToLower(h)
	}

	var matching []string
	for _, term := range query_terms {
		if len(term) < 2 {
			continue
		}

		// Check if term appears anywhere in the result
		if strings.Contains(content_lower, term) ||
			strings.Contains(anchor_lower, term) ||
			strings.Contains(heading_lower, term) ||
			strings.Contains(filename_lower, term) {
			matching = append(matching, term)
		}
	}

	return matching
}

// is_link_list_section checks if a chunk is a "Further reading", "See also", or similar link list
func is_link_list_section(chunk *db.StoredChunk) bool {
	// Check heading indicators
	link_list_headings := []string{
		"further reading", "see also", "related", "resources", "links",
		"references", "external links", "additional resources",
	}

	// Check the last heading (most specific)
	if len(chunk.HeadingPath) > 0 {
		last_heading := strings.ToLower(chunk.HeadingPath[len(chunk.HeadingPath)-1])
		for _, indicator := range link_list_headings {
			if strings.Contains(last_heading, indicator) {
				return true
			}
		}
	}

	// Check anchor
	anchor_lower := strings.ToLower(chunk.Anchor)
	for _, indicator := range link_list_headings {
		if strings.Contains(anchor_lower, strings.ReplaceAll(indicator, " ", "-")) {
			return true
		}
	}

	// Check content: high link density relative to word count
	link_count := strings.Count(chunk.Content, "](")
	word_count := len(strings.Fields(chunk.Content))

	if link_count > 3 && word_count > 0 {
		link_ratio := float64(link_count) / float64(word_count)
		if link_ratio > 0.15 { // More than 15% of "words" are links
			return true
		}
	}

	return false
}

// is_overview_section checks if a chunk is an introduction or overview section
func is_overview_section(chunk *db.StoredChunk) bool {
	// Overview indicators in headings
	overview_keywords := []string{
		"introduction", "intro", "overview", "getting started",
		"what is", "basics", "fundamentals", "quick start",
	}

	// Check anchor
	anchor_lower := strings.ToLower(chunk.Anchor)
	for _, keyword := range overview_keywords {
		if strings.Contains(anchor_lower, strings.ReplaceAll(keyword, " ", "-")) {
			return true
		}
	}

	// Check heading path
	for _, heading := range chunk.HeadingPath {
		heading_lower := strings.ToLower(heading)
		for _, keyword := range overview_keywords {
			if strings.Contains(heading_lower, keyword) {
				return true
			}
		}
	}

	// Check if this is the first section in a file (often the overview)
	// First sections typically have short or empty anchors
	if chunk.Anchor == "" || anchor_lower == strings.ToLower(chunk.HeadingPath[0]) {
		// Additional check: heading path has only 1 level = top-level section
		if len(chunk.HeadingPath) == 1 {
			return true
		}
	}

	return false
}

// is_generated_path checks if path contains common auto-generated patterns
func is_generated_path(filepath string) bool {
	filepath_lower := strings.ToLower(filepath)
	return strings.Contains(filepath_lower, ".generated/") ||
		strings.Contains(filepath_lower, "/generated/") ||
		strings.Contains(filepath_lower, "/_generated/")
}

// is_toc_only checks if content is primarily a table of contents (mostly links)
func is_toc_only(content string) bool {
	if len(content) == 0 {
		return true
	}

	// Count markdown link characters: [text](url)
	link_chars := 0
	in_link := false
	bracket_depth := 0

	for _, char := range content {
		if char == '[' {
			bracket_depth++
			in_link = true
		} else if char == ']' {
			bracket_depth--
			if bracket_depth == 0 {
				in_link = false
			}
		} else if char == '(' && in_link {
			// Start of URL
		} else if char == ')' && in_link {
			// End of URL
		}

		if in_link || bracket_depth > 0 {
			link_chars++
		}
	}

	// Also count raw URLs
	raw_url_chars := strings.Count(content, "http://") * 7
	raw_url_chars += strings.Count(content, "https://") * 8

	// Estimate: if links + URLs make up more than MAX_LINK_RATIO of content
	total_link_chars := link_chars + raw_url_chars
	link_ratio := float64(total_link_chars) / float64(len(content))

	return link_ratio > MAX_LINK_RATIO
}

// strip_numeric_prefix removes leading numbers like "02-" from filenames
func strip_numeric_prefix(filename string) string {
	// Match patterns like "01-", "02-", "10-", etc.
	for i, r := range filename {
		if r == '-' && i > 0 {
			// Check if everything before dash is numeric
			all_digits := true
			for _, c := range filename[:i] {
				if c < '0' || c > '9' {
					all_digits = false
					break
				}
			}
			if all_digits {
				return filename[i+1:]
			}
		}
		// Stop checking after first few chars
		if i > 3 {
			break
		}
	}
	return filename
}

// compute_filename_boost returns boost when query terms match filename
func compute_filename_boost(filename_no_ext string, query_terms []string) float64 {
	var boost float64

	for _, term := range query_terms {
		if len(term) < 2 {
			continue
		}

		// Exact filename match (e.g., "routing" → "routing.md")
		if filename_no_ext == term {
			boost += FILENAME_EXACT_MATCH_BOOST
			break
		}

		// Filename contains term
		if strings.Contains(filename_no_ext, term) {
			boost += FILENAME_CONTAINS_BOOST
		}
	}

	return boost
}

// compute_heading_boost returns boost when query matches headings
func compute_heading_boost(heading_path []string, anchor string, query_terms []string) float64 {
	var boost float64

	// Check anchor
	anchor_lower := strings.ToLower(anchor)
	for _, term := range query_terms {
		if len(term) < 2 {
			continue
		}
		if strings.Contains(anchor_lower, term) {
			boost += HEADING_MATCH_BOOST
			break
		}
	}

	// Check heading path
	for _, heading := range heading_path {
		heading_lower := strings.ToLower(heading)
		for _, term := range query_terms {
			if len(term) < 2 {
				continue
			}
			if strings.Contains(heading_lower, term) {
				boost += HEADING_MATCH_BOOST / 2
				break
			}
		}
	}

	return boost
}

// compute_term_density_boost returns boost based on query term concentration
func compute_term_density_boost(content_lower string, query_terms []string) float64 {
	if len(query_terms) == 0 || len(content_lower) == 0 {
		return 0
	}

	// Count how many query terms appear in content
	matches := 0
	for _, term := range query_terms {
		if len(term) >= 2 && strings.Contains(content_lower, term) {
			matches++
		}
	}

	// Density = proportion of query terms found
	density := float64(matches) / float64(len(query_terms))
	return density * TERM_DENSITY_MULTIPLIER
}

// compute_topic_relevance_boost returns boost based on whether the query is the TOPIC
// of the document (appears in heading) vs merely MENTIONED in the body.
// This creates a larger gap between "about X" docs and "mentions X" docs.
func compute_topic_relevance_boost(chunk *db.StoredChunk, query_terms []string) float64 {
	if len(query_terms) == 0 {
		return 0
	}

	var boost float64
	content_lower := strings.ToLower(chunk.Content)
	anchor_lower := strings.ToLower(chunk.Anchor)

	// Build combined heading text for matching
	heading_text := anchor_lower
	for _, h := range chunk.HeadingPath {
		heading_text += " " + strings.ToLower(h)
	}

	// Check if query terms appear in heading (topic match)
	topic_match_count := 0
	for _, term := range query_terms {
		if len(term) < 2 {
			continue
		}
		if strings.Contains(heading_text, term) {
			topic_match_count++
		}
	}

	// Topic match boost: docs ABOUT the query get significant boost
	if topic_match_count > 0 {
		topic_ratio := float64(topic_match_count) / float64(len(query_terms))
		boost += topic_ratio * TOPIC_MATCH_MULTIPLIER
	}

	// Keyword density boost: count actual occurrences, not just presence
	total_occurrences := 0
	for _, term := range query_terms {
		if len(term) < 2 {
			continue
		}
		total_occurrences += strings.Count(content_lower, term)
	}

	// Normalize by content length (occurrences per 100 chars)
	if len(content_lower) > 0 {
		density := float64(total_occurrences) / (float64(len(content_lower)) / 100.0)
		// Cap density boost at reasonable level
		if density > 5.0 {
			density = 5.0
		}
		boost += density * TOPIC_DENSITY_MULTIPLIER / 5.0 // Normalize to 0-0.3 range
	}

	// Topic mismatch penalty: for single-term queries, penalize docs where
	// the term doesn't appear in the heading (doc mentions but isn't about the topic)
	if len(query_terms) == 1 && topic_match_count == 0 {
		// Only apply penalty if the term IS in the content (it's mentioned)
		if strings.Contains(content_lower, query_terms[0]) {
			boost -= TOPIC_MISMATCH_PENALTY
		}
	}

	return boost
}

// compute_exact_special_token_boost returns a boost when content contains exact special tokens from the query.
// This helps queries with specific syntax like "on:click" or "$state" rank documents containing them higher.
// For example: "on:click onclick svelte 5" - docs containing "on:click" get boosted.
func compute_exact_special_token_boost(content string, query string) float64 {
	boost := 0.0
	content_lower := strings.ToLower(content)

	// Extract special tokens from query using the same patterns as tokenizer
	for _, pattern := range dev_token_patterns {
		matches := pattern.FindAllString(query, -1)
		for _, match := range matches {
			// Check if this exact special token appears in content
			match_lower := strings.ToLower(match)
			if strings.Contains(content_lower, match_lower) {
				boost += EXACT_SPECIAL_TOKEN_BOOST
			}
		}
	}
	return boost
}

// compute_cooccurrence_boost returns a boost when multiple query terms appear together.
// This helps with disambiguation when different concepts share terms.
// For example: "snapshot restore form state" - docs with all 4 terms in content
// are more likely to be about SvelteKit snapshots than $state.snapshot.
func compute_cooccurrence_boost(chunk *db.StoredChunk, query_terms []string) float64 {
	if len(query_terms) < 2 {
		return 0 // Need at least 2 terms for co-occurrence
	}

	var boost float64
	content_lower := strings.ToLower(chunk.Content)

	// Build combined heading text for matching
	heading_text := strings.ToLower(chunk.Anchor)
	for _, h := range chunk.HeadingPath {
		heading_text += " " + strings.ToLower(h)
	}

	// Count how many query terms appear in heading
	terms_in_heading := 0
	for _, term := range query_terms {
		if len(term) >= 2 && strings.Contains(heading_text, term) {
			terms_in_heading++
		}
	}

	// Heading boost: 2+ terms in heading
	if terms_in_heading >= 2 {
		boost += TERM_COOCCURRENCE_BOOST * float64(terms_in_heading-1)
	}

	// Content co-occurrence: count how many query terms appear in content
	terms_in_content := 0
	for _, term := range query_terms {
		if len(term) >= 2 && strings.Contains(content_lower, term) {
			terms_in_content++
		}
	}

	// Content boost: significant boost when 3+ terms all appear in content
	if terms_in_content >= 3 {
		boost += 0.50 * float64(terms_in_content-2) // 0.50 per term beyond 2
	}

	// Missing term penalty: for 4+ term queries, penalize docs missing terms
	// (3-term queries like "SSR CSR hydration" need flexibility)
	if len(query_terms) >= 4 {
		missing_terms := len(query_terms) - terms_in_content
		if missing_terms > 0 {
			boost -= 0.50 * float64(missing_terms) // -0.50 per missing term
		}
	}

	return boost
}

// compute_term_coverage_penalty returns a penalty when only a small fraction of query terms match.
// This helps filter out noise when some query terms don't exist in the indexed content.
// For example: "graphql integration" where only "integration" is found should be penalized.
func compute_term_coverage_penalty(content_lower string, query_terms []string) float64 {
	// Only apply to 2-term queries (most affected by partial match noise)
	// For 3+ terms, multi-term balancing handles coverage
	if len(query_terms) != 2 {
		return 0
	}

	matched := 0
	for _, term := range query_terms {
		if len(term) >= 2 && strings.Contains(content_lower, term) {
			matched++
		}
	}

	// For 2-term queries: penalize if only 1 term matches (50%)
	if matched == 1 {
		return LOW_TERM_COVERAGE_PENALTY
	}
	return 0
}

// extract_query_terms splits query into searchable terms
func extract_query_terms(query_lower string) []string {
	terms := strings.Fields(query_lower)
	// Filter out very short terms and common words
	filtered := make([]string, 0, len(terms))
	stop_words := map[string]bool{
		"the": true, "a": true, "an": true, "in": true, "on": true,
		"for": true, "to": true, "of": true, "and": true, "or": true,
		"how": true, "what": true, "is": true, "are": true, "do": true,
		"does": true, "with": true, "use": true, "using": true,
	}

	for _, term := range terms {
		if len(term) >= 2 && !stop_words[term] {
			filtered = append(filtered, term)
		}
	}
	return filtered
}

// Alternative/equivalent intent detection constants
const (
	MIN_SHARED_SUBSTRING_LENGTH = 4 // Minimum shared substring to consider terms similar
)

// HasAlternativeIntent detects if a query is looking for equivalents/alternatives.
// This triggers query expansion for cross-framework or synonym lookups.
// Examples: "useEffect equivalent", "react alternative", "similar to useState"
func HasAlternativeIntent(query string) bool {
	query_lower := strings.ToLower(query)
	intent_words := []string{
		"equivalent", "alternative", "similar", "like",
		"instead of", "replacement", "same as", "analog",
	}

	for _, word := range intent_words {
		if strings.Contains(query_lower, word) {
			return true
		}
	}
	return false
}

// ExpandWithSimilarTerms expands the query by finding vocabulary terms
// that share significant substrings with missing query terms.
// For example: "useEffect equivalent" → "useEffect $effect equivalent"
// because "useEffect" and "$effect" both contain "effect".
func ExpandWithSimilarTerms(query string, missing_terms []string, bm25 *BM25Index) string {
	expanded_terms := []string{}

	for _, missing := range missing_terms {
		// Find vocabulary terms similar to this missing term
		similar := bm25.FindSimilarTerms(missing, MIN_SHARED_SUBSTRING_LENGTH)

		// Add up to 2 most relevant similar terms
		for i, term := range similar {
			if i >= 2 {
				break
			}
			expanded_terms = append(expanded_terms, term)
		}
	}

	if len(expanded_terms) == 0 {
		return query
	}

	// Append similar terms to the query
	return query + " " + strings.Join(expanded_terms, " ")
}

// compute_confidence calculates a confidence score for a search result
// Confidence is based on: term coverage, exact phrase match, and absolute score
func compute_confidence(chunk *db.StoredChunk, query_lower string, query_terms []string, score float64) float64 {
	if len(query_terms) == 0 {
		return 0.0
	}

	content_lower := strings.ToLower(chunk.Content)
	var confidence float64

	// 1. Term coverage: what proportion of query terms appear in content
	matched_terms := 0
	for _, term := range query_terms {
		if len(term) >= 2 && strings.Contains(content_lower, term) {
			matched_terms++
		}
	}
	term_coverage := float64(matched_terms) / float64(len(query_terms))
	confidence += term_coverage * 0.4 // 40% weight

	// 2. Exact phrase match: does the full query appear verbatim?
	if strings.Contains(content_lower, query_lower) {
		confidence += 0.3 // 30% weight for exact phrase
	}

	// 3. Score-based confidence: higher absolute scores = higher confidence
	// Normalize score to 0-1 range (typical hybrid scores range 0-3)
	score_confidence := score / 3.0
	if score_confidence > 1.0 {
		score_confidence = 1.0
	}
	confidence += score_confidence * 0.3 // 30% weight

	// Clamp to 0-1 range
	if confidence > 1.0 {
		confidence = 1.0
	}
	if confidence < 0.0 {
		confidence = 0.0
	}

	return confidence
}

// HasLowConfidence checks if the search results indicate weak matches
func HasLowConfidence(results []SearchResult) bool {
	if len(results) == 0 {
		return true
	}

	// Check if the best result has low confidence
	max_confidence := 0.0
	for _, result := range results {
		if result.Confidence > max_confidence {
			max_confidence = result.Confidence
		}
	}

	return max_confidence < CONFIDENCE_LOW_THRESHOLD
}

// GetMaxConfidence returns the highest confidence score from results
func GetMaxConfidence(results []SearchResult) float64 {
	max_confidence := 0.0
	for _, result := range results {
		if result.Confidence > max_confidence {
			max_confidence = result.Confidence
		}
	}
	return max_confidence
}

// SearchBM25Only performs BM25-only search with fuzzy matching (no embeddings needed)
func (searcher *HybridSearcher) SearchBM25Only(query string, top_k int) ([]SearchResult, error) {
	bm25_results := searcher.bm25.SearchWithFuzzy(query, top_k)

	results := make([]SearchResult, 0, len(bm25_results))
	for _, result := range bm25_results {
		chunk, error := searcher.database.GetChunk(result.ChunkID)
		if error != nil {
			return nil, error
		}
		if chunk == nil {
			continue
		}

		results = append(results, SearchResult{
			ChunkID:     chunk.ID,
			Score:       result.Score,
			FilePath:    chunk.FilePath,
			HeadingPath: chunk.HeadingPath,
			Anchor:      chunk.Anchor,
			Content:     chunk.Content,
			HasCode:     chunk.HasCode,
			TokenCount:  chunk.TokenCount,
		})
	}

	return results, nil
}

// SearchVectorOnly performs vector-only search
func (searcher *HybridSearcher) SearchVectorOnly(query_embedding []float32, top_k int) ([]SearchResult, error) {
	vector_results := searcher.vector.Search(query_embedding, top_k)

	results := make([]SearchResult, 0, len(vector_results))
	for _, result := range vector_results {
		chunk, error := searcher.database.GetChunk(result.ChunkID)
		if error != nil {
			return nil, error
		}
		if chunk == nil {
			continue
		}

		results = append(results, SearchResult{
			ChunkID:     chunk.ID,
			Score:       float64(result.Score),
			FilePath:    chunk.FilePath,
			HeadingPath: chunk.HeadingPath,
			Anchor:      chunk.Anchor,
			Content:     chunk.Content,
			HasCode:     chunk.HasCode,
			TokenCount:  chunk.TokenCount,
		})
	}

	return results, nil
}

// Deduplication threshold - content with similarity above this is considered duplicate
const DEDUP_SIMILARITY_THRESHOLD = 0.65

// Quality filtering thresholds
const (
	MIN_RESULT_SCORE    = 0.15 // Absolute minimum score to include a result
	SCORE_GAP_THRESHOLD = 0.50 // Cut results if score drops >50% from previous
)

// deduplicate_results removes duplicate content from search results.
// Two results are considered duplicates if they have:
// 1. Same FilePath + Anchor combination, OR
// 2. Similar content (>65% Jaccard similarity in first 200 chars), OR
// 3. Similar headings/titles (>70% similarity)
func deduplicate_results(results []SearchResult) []SearchResult {
	if len(results) <= 1 {
		return results
	}

	var deduped []SearchResult
	seen_keys := make(map[string]bool)
	seen_content := make([]string, 0)
	seen_headings := make([]string, 0)

	for _, result := range results {
		// Key 1: FilePath + Anchor
		key := result.FilePath + "#" + result.Anchor
		if seen_keys[key] {
			continue
		}

		// Key 2: Content similarity check
		content_preview := get_content_preview(result.Content, 200)
		is_content_similar := false
		for _, seen := range seen_content {
			if content_similarity(content_preview, seen) > DEDUP_SIMILARITY_THRESHOLD {
				is_content_similar = true
				break
			}
		}
		if is_content_similar {
			continue
		}

		// Key 3: Heading/title similarity check
		heading := get_heading_key(result.HeadingPath)
		is_heading_similar := false
		for _, seen := range seen_headings {
			if content_similarity(heading, seen) > 0.7 {
				is_heading_similar = true
				break
			}
		}
		if is_heading_similar && len(heading) > 5 {
			// Only skip if headings are similar AND heading is meaningful (>5 chars)
			continue
		}

		// Not a duplicate - add it
		deduped = append(deduped, result)
		seen_keys[key] = true
		seen_content = append(seen_content, content_preview)
		if len(heading) > 0 {
			seen_headings = append(seen_headings, heading)
		}
	}

	return deduped
}

// get_heading_key returns a normalized string from heading path for comparison
func get_heading_key(heading_path []string) string {
	if len(heading_path) == 0 {
		return ""
	}
	// Use last heading (most specific) normalized
	last := heading_path[len(heading_path)-1]
	return strings.ToLower(strings.Join(strings.Fields(last), " "))
}

// get_content_preview returns first n characters of content, normalized
func get_content_preview(content string, n int) string {
	// Normalize whitespace and lowercase
	normalized := strings.ToLower(strings.Join(strings.Fields(content), " "))
	if len(normalized) > n {
		return normalized[:n]
	}
	return normalized
}

// content_similarity calculates Jaccard similarity between two strings
func content_similarity(a, b string) float64 {
	if a == b {
		return 1.0
	}
	if len(a) == 0 || len(b) == 0 {
		return 0.0
	}

	// Split into words and compute Jaccard similarity
	words_a := make(map[string]bool)
	words_b := make(map[string]bool)

	for _, word := range strings.Fields(a) {
		words_a[word] = true
	}
	for _, word := range strings.Fields(b) {
		words_b[word] = true
	}

	// Count intersection
	intersection := 0
	for word := range words_a {
		if words_b[word] {
			intersection++
		}
	}

	// Union = |A| + |B| - intersection
	union := len(words_a) + len(words_b) - intersection
	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

// ApplyTitleBoost increases score for results where query terms appear in the title/heading.
// This helps prioritize results that are specifically about the query topic.
func ApplyTitleBoost(results []SearchResult, query_terms []string) []SearchResult {
	if len(results) == 0 || len(query_terms) == 0 {
		return results
	}

	for i := range results {
		// Check if any query term appears in the title (last heading) or anchor
		title := ""
		if len(results[i].HeadingPath) > 0 {
			title = strings.ToLower(results[i].HeadingPath[len(results[i].HeadingPath)-1])
		}
		anchor := strings.ToLower(results[i].Anchor)

		for _, term := range query_terms {
			if len(term) < 2 {
				continue
			}
			term_lower := strings.ToLower(term)

			// Check if term appears in title or anchor
			if strings.Contains(title, term_lower) || strings.Contains(anchor, term_lower) {
				results[i].Score *= TITLE_BOOST_FACTOR
				break // Only boost once per result
			}
		}
	}

	// Re-sort by boosted scores
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}

// FilterByQuality removes low-quality results using score threshold and gap detection.
// It filters out results below MIN_RESULT_SCORE and cuts off at score cliffs
// where the score drops more than SCORE_GAP_THRESHOLD from the previous result.
func FilterByQuality(results []SearchResult) []SearchResult {
	if len(results) == 0 {
		return results
	}

	filtered := make([]SearchResult, 0, len(results))

	for i, result := range results {
		// Skip if below absolute minimum score
		if result.Score < MIN_RESULT_SCORE {
			continue
		}

		// Detect score gap (cliff detection) - only after first result
		if len(filtered) > 0 {
			previous_score := filtered[len(filtered)-1].Score
			// If score dropped more than threshold, stop here
			if result.Score < previous_score*SCORE_GAP_THRESHOLD {
				break
			}
		}

		filtered = append(filtered, result)

		// Also check for sudden drops in raw iteration order
		if i > 0 && i < len(results)-1 {
			next_result := results[i+1]
			// If next result is a massive drop, we might want to cut early
			if next_result.Score < result.Score*0.3 {
				// Allow one more result then break on next iteration
				continue
			}
		}
	}

	return filtered
}

// Internal types for score combination

type scored_chunk struct {
	chunk_id string
	score    float64
}

func combine_results(bm25_results []BM25Result, vector_results []VectorResult, alpha float64) []scored_chunk {
	// Normalize BM25 scores to 0-1 range using min-max normalization
	bm25_normalized := normalize_bm25_scores(bm25_results)

	// Create score map for deduplication and combination
	scores := make(map[string]float64)

	// Add BM25 contributions (weighted by 1-alpha)
	for chunk_id, normalized_score := range bm25_normalized {
		scores[chunk_id] = (1 - alpha) * normalized_score
	}

	// Add vector contributions (weighted by alpha)
	for _, result := range vector_results {
		vector_score := float64(result.Score)
		existing := scores[result.ChunkID]
		scores[result.ChunkID] = existing + alpha*vector_score
	}

	// Convert to sorted slice
	var combined []scored_chunk
	for chunk_id, score := range scores {
		combined = append(combined, scored_chunk{
			chunk_id: chunk_id,
			score:    score,
		})
	}

	// Sort by score descending
	sort.Slice(combined, func(i, j int) bool {
		return combined[i].score > combined[j].score
	})

	return combined
}

func normalize_bm25_scores(results []BM25Result) map[string]float64 {
	normalized := make(map[string]float64)

	if len(results) == 0 {
		return normalized
	}

	// Find min and max scores
	min_score := results[0].Score
	max_score := results[0].Score

	for _, result := range results {
		if result.Score < min_score {
			min_score = result.Score
		}
		if result.Score > max_score {
			max_score = result.Score
		}
	}

	// Normalize to 0-1 range
	score_range := max_score - min_score

	for _, result := range results {
		if score_range == 0 {
			// All scores are the same, assign 0.5
			normalized[result.ChunkID] = 0.5
		} else {
			normalized[result.ChunkID] = (result.Score - min_score) / score_range
		}
	}

	return normalized
}
