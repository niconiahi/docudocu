package search

import (
	"encoding/gob"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/niconiahi/docudocu/internal/search/wordforms"
)

// BM25 parameters (standard values)
const (
	BM25_K1 = 1.2  // Term frequency saturation
	BM25_B  = 0.75 // Length normalization
)

// Fuzzy matching parameters
const (
	FUZZY_MAX_EDIT_DISTANCE = 2   // Maximum Levenshtein distance for fuzzy matches
	FUZZY_MIN_TOKEN_LENGTH  = 4   // Only fuzzy match tokens with >= 4 chars
	FUZZY_MAX_CANDIDATES    = 3   // Maximum fuzzy variants per token
)

type BM25Index struct {
	// Document frequency: token -> number of documents containing it
	doc_freq map[string]int

	// Term frequency: chunk_id -> token -> count
	term_freq map[string]map[string]int

	// Document lengths: chunk_id -> token count
	doc_lengths map[string]int

	// Average document length
	avg_doc_length float64

	// Total number of documents
	doc_count int

	// Word form expander for linguistic expansion (optional)
	expander *wordforms.Expander
}

type BM25Result struct {
	ChunkID string
	Score   float64
}

func NewBM25Index() *BM25Index {
	// Try to initialize the word form expander
	expander, _ := wordforms.New()

	return &BM25Index{
		doc_freq:    make(map[string]int),
		term_freq:   make(map[string]map[string]int),
		doc_lengths: make(map[string]int),
		expander:    expander,
	}
}

// Close releases resources used by the BM25Index.
func (index *BM25Index) Close() {
	if index.expander != nil {
		index.expander.Close()
		index.expander = nil
	}
}

func (index *BM25Index) Add(chunk_id string, content string) {
	tokens := Tokenize(content)

	if len(tokens) == 0 {
		return
	}

	// Count term frequencies for this document
	tf := make(map[string]int)
	for _, token := range tokens {
		tf[token]++
	}

	// Update document frequency (only count each token once per doc)
	for token := range tf {
		index.doc_freq[token]++
	}

	// Store term frequencies
	index.term_freq[chunk_id] = tf

	// Store document length
	index.doc_lengths[chunk_id] = len(tokens)
	index.doc_count++

	// Recalculate average document length
	index.recalculate_avg_length()
}

func (index *BM25Index) AddBatch(items []BM25Item) {
	for _, item := range items {
		index.Add(item.ChunkID, item.Content)
	}
}

type BM25Item struct {
	ChunkID string
	Content string
}

func (index *BM25Index) Delete(chunk_id string) {
	tf, exists := index.term_freq[chunk_id]
	if !exists {
		return
	}

	// Update document frequencies
	for token := range tf {
		index.doc_freq[token]--
		if index.doc_freq[token] <= 0 {
			delete(index.doc_freq, token)
		}
	}

	delete(index.term_freq, chunk_id)
	delete(index.doc_lengths, chunk_id)
	index.doc_count--

	index.recalculate_avg_length()
}

func (index *BM25Index) Search(query string, top_k int) []BM25Result {
	if index.doc_count == 0 {
		return nil
	}

	query_tokens := Tokenize(query)
	if len(query_tokens) == 0 {
		return nil
	}

	scores := make(map[string]float64)

	for _, token := range query_tokens {
		df, exists := index.doc_freq[token]
		if !exists {
			continue
		}

		// IDF component
		idf := math.Log((float64(index.doc_count)-float64(df)+0.5)/(float64(df)+0.5) + 1)

		// Score each document containing this token
		for chunk_id, tf := range index.term_freq {
			term_count, has_term := tf[token]
			if !has_term {
				continue
			}

			doc_length := float64(index.doc_lengths[chunk_id])
			tf_component := float64(term_count) * (BM25_K1 + 1)
			length_norm := BM25_K1 * (1 - BM25_B + BM25_B*(doc_length/index.avg_doc_length))
			tf_score := tf_component / (float64(term_count) + length_norm)

			scores[chunk_id] += idf * tf_score
		}
	}

	// Convert to sorted results
	var results []BM25Result
	for chunk_id, score := range scores {
		results = append(results, BM25Result{
			ChunkID: chunk_id,
			Score:   score,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if top_k > len(results) {
		top_k = len(results)
	}

	return results[:top_k]
}

func (index *BM25Index) Count() int {
	return index.doc_count
}

func (index *BM25Index) Has(chunk_id string) bool {
	_, exists := index.term_freq[chunk_id]
	return exists
}

// CheckTerms returns which query terms exist in the BM25 vocabulary.
// This is used to detect when query terms don't exist in the indexed content.
func (index *BM25Index) CheckTerms(terms []string) map[string]bool {
	coverage := make(map[string]bool)
	for _, term := range terms {
		_, exists := index.doc_freq[strings.ToLower(term)]
		coverage[term] = exists
	}
	return coverage
}

// HasTerm checks if a single term exists in the indexed vocabulary.
// This is used during query preprocessing to avoid spell-correcting valid terms.
func (index *BM25Index) HasTerm(term string) bool {
	_, exists := index.doc_freq[strings.ToLower(term)]
	return exists
}

// GetVocabulary returns all terms in the indexed vocabulary.
// This is used for finding similar terms during query expansion.
func (index *BM25Index) GetVocabulary() []string {
	terms := make([]string, 0, len(index.doc_freq))
	for term := range index.doc_freq {
		terms = append(terms, term)
	}
	return terms
}

// FindSimilarTerms finds vocabulary terms that share a significant substring with the query term.
// This is used for query expansion when searching for "alternatives" or "equivalents".
// For example: "useEffect" → finds "$effect" because both contain "effect".
// Results are sorted by: LCS length (descending), then term length (ascending) to prefer
// simpler, more canonical terms like "$effect" over "$effect.pre".
func (index *BM25Index) FindSimilarTerms(query_term string, min_shared_length int) []string {
	query_lower := strings.ToLower(query_term)

	type scored_term struct {
		term       string
		lcs_length int
	}
	var similar []scored_term

	for vocab_term := range index.doc_freq {
		if vocab_term == query_lower {
			continue // Skip exact match
		}

		// Find longest common substring
		shared := longest_common_substring(query_lower, vocab_term)
		if len(shared) >= min_shared_length {
			similar = append(similar, scored_term{vocab_term, len(shared)})
		}
	}

	// Sort by: 1) LCS length descending, 2) term length ascending (prefer shorter/simpler)
	// 3) alphabetical for determinism ($ comes before letters)
	sort.Slice(similar, func(i, j int) bool {
		if similar[i].lcs_length != similar[j].lcs_length {
			return similar[i].lcs_length > similar[j].lcs_length
		}
		if len(similar[i].term) != len(similar[j].term) {
			return len(similar[i].term) < len(similar[j].term)
		}
		return similar[i].term < similar[j].term
	})

	// Extract just the terms
	result := make([]string, len(similar))
	for i, s := range similar {
		result[i] = s.term
	}
	return result
}

// longest_common_substring finds the longest common substring between two strings.
func longest_common_substring(a, b string) string {
	if len(a) == 0 || len(b) == 0 {
		return ""
	}

	// Build suffix matrix
	matrix := make([][]int, len(a)+1)
	for i := range matrix {
		matrix[i] = make([]int, len(b)+1)
	}

	longest := 0
	end_index := 0

	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				matrix[i][j] = matrix[i-1][j-1] + 1
				if matrix[i][j] > longest {
					longest = matrix[i][j]
					end_index = i
				}
			}
		}
	}

	if longest == 0 {
		return ""
	}

	return a[end_index-longest : end_index]
}

func (index *BM25Index) Clear() {
	index.doc_freq = make(map[string]int)
	index.term_freq = make(map[string]map[string]int)
	index.doc_lengths = make(map[string]int)
	index.avg_doc_length = 0
	index.doc_count = 0
}

func (index *BM25Index) recalculate_avg_length() {
	if index.doc_count == 0 {
		index.avg_doc_length = 0
		return
	}

	total := 0
	for _, length := range index.doc_lengths {
		total += length
	}
	index.avg_doc_length = float64(total) / float64(index.doc_count)
}

// Persistence

type bm25_index_data struct {
	DocFreq      map[string]int
	TermFreq     map[string]map[string]int
	DocLengths   map[string]int
	AvgDocLength float64
	DocCount     int
}

func (index *BM25Index) Save(path string) error {
	if error := os.MkdirAll(filepath.Dir(path), 0755); error != nil {
		return error
	}

	file, error := os.Create(path)
	if error != nil {
		return error
	}
	defer file.Close()

	data := bm25_index_data{
		DocFreq:      index.doc_freq,
		TermFreq:     index.term_freq,
		DocLengths:   index.doc_lengths,
		AvgDocLength: index.avg_doc_length,
		DocCount:     index.doc_count,
	}

	encoder := gob.NewEncoder(file)
	return encoder.Encode(data)
}

func (index *BM25Index) Load(path string) error {
	file, error := os.Open(path)
	if error != nil {
		if os.IsNotExist(error) {
			// No existing index, start fresh
			index.doc_freq = make(map[string]int)
			index.term_freq = make(map[string]map[string]int)
			index.doc_lengths = make(map[string]int)
			index.avg_doc_length = 0
			index.doc_count = 0
			return nil
		}
		return error
	}
	defer file.Close()

	var data bm25_index_data
	decoder := gob.NewDecoder(file)
	if error := decoder.Decode(&data); error != nil {
		return error
	}

	index.doc_freq = data.DocFreq
	index.term_freq = data.TermFreq
	index.doc_lengths = data.DocLengths
	index.avg_doc_length = data.AvgDocLength
	index.doc_count = data.DocCount

	return nil
}

// Fuzzy matching

// LevenshteinDistance computes the edit distance between two strings
func LevenshteinDistance(a, b string) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}

	// Use a single row to reduce memory usage
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}

	for i := 1; i <= len(a); i++ {
		prev := row[0]
		row[0] = i

		for j := 1; j <= len(b); j++ {
			old := row[j]
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}

			// Minimum of insert, delete, or substitute
			row[j] = min(
				row[j]+1,      // deletion
				row[j-1]+1,    // insertion
				prev+cost,     // substitution
			)
			prev = old
		}
	}

	return row[len(b)]
}

// FuzzyMatch represents a fuzzy-matched token with its distance
type FuzzyMatch struct {
	Token    string
	Distance int
}

// FindFuzzyMatches finds tokens in the index vocabulary similar to the query token
func (index *BM25Index) FindFuzzyMatches(token string) []FuzzyMatch {
	// Only fuzzy match longer tokens (short ones have too many false positives)
	if len(token) < FUZZY_MIN_TOKEN_LENGTH {
		return nil
	}

	var matches []FuzzyMatch

	// Search through vocabulary for similar tokens
	for vocab_token := range index.doc_freq {
		// Quick length check to avoid unnecessary distance calculations
		length_diff := len(vocab_token) - len(token)
		if length_diff < -FUZZY_MAX_EDIT_DISTANCE || length_diff > FUZZY_MAX_EDIT_DISTANCE {
			continue
		}

		// Skip exact matches (handled separately)
		if vocab_token == token {
			continue
		}

		distance := LevenshteinDistance(token, vocab_token)
		if distance <= FUZZY_MAX_EDIT_DISTANCE {
			matches = append(matches, FuzzyMatch{
				Token:    vocab_token,
				Distance: distance,
			})
		}
	}

	// Sort by distance (closer matches first), then by document frequency (prefer common terms)
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Distance != matches[j].Distance {
			return matches[i].Distance < matches[j].Distance
		}
		return index.doc_freq[matches[i].Token] > index.doc_freq[matches[j].Token]
	})

	// Limit to top candidates
	if len(matches) > FUZZY_MAX_CANDIDATES {
		matches = matches[:FUZZY_MAX_CANDIDATES]
	}

	return matches
}

// expand_token returns a token along with its linguistic word forms and weights.
// Uses the wordforms expander for lemmatization, Hunspell analysis, and stemming.
func (index *BM25Index) expand_token(token string) []wordforms.ExpandedToken {
	if index.expander == nil {
		// Fallback: return just the token with full weight
		return []wordforms.ExpandedToken{{Token: token, Weight: wordforms.EXACT_WEIGHT}}
	}

	return index.expander.Expand(token)
}

// SearchWithFuzzy performs BM25 search with linguistic word form expansion and fuzzy matching.
// The expansion pipeline uses lemmatization, Hunspell analysis, and stemming fallback.
func (index *BM25Index) SearchWithFuzzy(query string, top_k int) []BM25Result {
	if index.doc_count == 0 {
		return nil
	}

	query_tokens := Tokenize(query)
	if len(query_tokens) == 0 {
		return nil
	}

	scores := make(map[string]float64)
	scored_tokens := make(map[string]bool) // Track tokens already scored to avoid double-counting

	for _, token := range query_tokens {
		// Expand token using linguistic pipeline (lemmatization, Hunspell, stemmer)
		expanded := index.expand_token(token)

		any_match := false
		for _, expansion := range expanded {
			if scored_tokens[expansion.Token] {
				continue // Skip already-scored tokens
			}

			df, has_match := index.doc_freq[expansion.Token]
			if has_match {
				idf := math.Log((float64(index.doc_count)-float64(df)+0.5)/(float64(df)+0.5) + 1)
				index.score_token(expansion.Token, idf, expansion.Weight, scores)
				scored_tokens[expansion.Token] = true
				any_match = true
			}
		}

		// Try fuzzy matching only if no linguistic expansion matched
		if !any_match {
			fuzzy_matches := index.FindFuzzyMatches(token)
			for _, match := range fuzzy_matches {
				if scored_tokens[match.Token] {
					continue // Skip already scored tokens
				}

				df := index.doc_freq[match.Token]
				idf := math.Log((float64(index.doc_count)-float64(df)+0.5)/(float64(df)+0.5) + 1)

				// Weight inversely proportional to edit distance
				weight := wordforms.STEMMER_WEIGHT / float64(match.Distance)
				index.score_token(match.Token, idf, weight, scores)
				scored_tokens[match.Token] = true
			}
		}
	}

	// Convert to sorted results
	var results []BM25Result
	for chunk_id, score := range scores {
		results = append(results, BM25Result{
			ChunkID: chunk_id,
			Score:   score,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if top_k > len(results) {
		top_k = len(results)
	}

	return results[:top_k]
}

// score_token applies BM25 scoring for a token with a weight multiplier
func (index *BM25Index) score_token(token string, idf float64, weight float64, scores map[string]float64) {
	for chunk_id, tf := range index.term_freq {
		term_count, has_term := tf[token]
		if !has_term {
			continue
		}

		doc_length := float64(index.doc_lengths[chunk_id])
		tf_component := float64(term_count) * (BM25_K1 + 1)
		length_norm := BM25_K1 * (1 - BM25_B + BM25_B*(doc_length/index.avg_doc_length))
		tf_score := tf_component / (float64(term_count) + length_norm)

		scores[chunk_id] += idf * tf_score * weight
	}
}

// Tokenizer - handles dev-specific tokens

// Patterns for dev tokens that should be preserved
var dev_token_patterns = []*regexp.Regexp{
	// Svelte runes: $state, $derived, $effect, $props, $bindable, $inspect
	regexp.MustCompile(`\$[a-zA-Z_][a-zA-Z0-9_]*`),

	// Svelte special files: +page.svelte, +layout.svelte, +server.ts, +page.server.ts
	regexp.MustCompile(`\+[a-zA-Z][a-zA-Z0-9_.]*`),

	// Package names: @sveltejs/kit, @types/node
	regexp.MustCompile(`@[a-zA-Z0-9_-]+/[a-zA-Z0-9_-]+`),

	// Event handlers: on:click, on:submit, bind:value
	regexp.MustCompile(`(on|bind|use|transition|in|out|animate):[a-zA-Z_][a-zA-Z0-9_]*`),

	// CSS variables: --theme-color, --spacing-unit
	regexp.MustCompile(`--[a-zA-Z][a-zA-Z0-9_-]*`),

	// Method calls / dot notation: cookies.set, console.log, request.get, $state.snapshot
	regexp.MustCompile(`[a-zA-Z_$][a-zA-Z0-9_]*\.[a-zA-Z_][a-zA-Z0-9_]*`),

	// File paths with extensions: src/routes/+page.svelte
	regexp.MustCompile(`[a-zA-Z0-9_/.-]+\.(svelte|ts|js|css|html|md|json)`),

	// HTML-like tags for component names: <Button>, <Modal>
	regexp.MustCompile(`</?[A-Z][a-zA-Z0-9_]*/?>`),

	// Snippets: {#snippet name}, {#each}, {#if}, {@render}, {@html}
	regexp.MustCompile(`\{[#@/][a-zA-Z][a-zA-Z0-9_]*`),

	// Generic type parameters: T, U, TData
	regexp.MustCompile(`\b[A-Z][A-Z]?[a-z]*\b`),
}

func Tokenize(text string) []string {
	var tokens []string
	seen := make(map[string]bool)

	// First, extract special dev tokens
	remaining := text
	for _, pattern := range dev_token_patterns {
		matches := pattern.FindAllString(remaining, -1)
		for _, match := range matches {
			token := normalize_token(match)
			if token != "" && !seen[token] {
				tokens = append(tokens, token)
				seen[token] = true
			}
		}
	}

	// Then extract regular words
	words := extract_words(text)
	for _, word := range words {
		token := normalize_token(word)
		if token != "" && len(token) > 1 && !seen[token] {
			tokens = append(tokens, token)
			seen[token] = true
		}
	}

	return tokens
}

func extract_words(text string) []string {
	var words []string
	var current strings.Builder

	for _, char := range text {
		if unicode.IsLetter(char) || unicode.IsDigit(char) || char == '_' || char == '-' {
			current.WriteRune(char)
		} else if current.Len() > 0 {
			words = append(words, current.String())
			current.Reset()
		}
	}

	if current.Len() > 0 {
		words = append(words, current.String())
	}

	return words
}

func normalize_token(token string) string {
	// Lowercase for case-insensitive matching
	token = strings.ToLower(token)

	// Don't strip braces from snippet syntax like {#each, {@render
	if !strings.HasPrefix(token, "{#") && !strings.HasPrefix(token, "{@") && !strings.HasPrefix(token, "{/") {
		// Remove surrounding punctuation but preserve internal structure
		token = strings.Trim(token, ".,;:!?\"'`()[]{}|\\/<>")
	} else {
		// For snippet syntax, only trim trailing punctuation
		token = strings.TrimRight(token, ".,;:!?\"'`()|\\/<>")
	}

	// Skip very short or very long tokens
	if len(token) < 1 || len(token) > 100 {
		return ""
	}

	return token
}
