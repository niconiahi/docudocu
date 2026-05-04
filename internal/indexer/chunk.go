package indexer

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

const (
	MAX_CHUNK_TOKENS = 400  // ~1600 chars
	MIN_CHUNK_TOKENS = 50   // ~200 chars
	MAX_CHUNK_CHARS  = 1600
	MIN_CHUNK_CHARS  = 200
)

type Chunk struct {
	ID          string
	TargetID    string
	Version     string
	FilePath    string
	HeadingPath []string
	Anchor      string
	Content     string
	ContentHash string
	HasCode     bool
	TokenCount  int
}

func GenerateChunks(doc *Document, target_id string, version string) []Chunk {
	sections := split_into_sections(doc)
	var chunks []Chunk

	for _, section := range sections {
		section_chunks := chunk_section(section, doc.FilePath, target_id, version)
		chunks = append(chunks, section_chunks...)
	}

	// Merge tiny chunks
	chunks = merge_tiny_chunks(chunks)

	return chunks
}

type section struct {
	heading_path []string
	anchor       string
	blocks       []Block
}

func split_into_sections(doc *Document) []section {
	var sections []section
	var current_section *section

	for _, block := range doc.Blocks {
		if heading, ok := block.(HeadingBlock); ok {
			// H1 or H2 starts a new section
			if heading.Level <= 2 {
				if current_section != nil && len(current_section.blocks) > 0 {
					sections = append(sections, *current_section)
				}
				current_section = &section{
					heading_path: heading.Path,
					anchor:       heading.Anchor,
					blocks:       []Block{block},
				}
			} else {
				// H3+ stays in current section
				if current_section == nil {
					current_section = &section{
						heading_path: heading.Path,
						anchor:       heading.Anchor,
						blocks:       []Block{},
					}
				}
				current_section.blocks = append(current_section.blocks, block)
			}
		} else {
			// Non-heading block
			if current_section == nil {
				// Content before any heading
				current_section = &section{
					heading_path: []string{},
					anchor:       "",
					blocks:       []Block{},
				}
			}
			current_section.blocks = append(current_section.blocks, block)
		}
	}

	if current_section != nil && len(current_section.blocks) > 0 {
		sections = append(sections, *current_section)
	}

	return sections
}

func chunk_section(s section, file_path string, target_id string, version string) []Chunk {
	content := render_blocks(s.blocks)
	char_count := len(content)

	// If section fits in one chunk, return as-is
	if char_count <= MAX_CHUNK_CHARS {
		return []Chunk{create_chunk(s, file_path, target_id, version, content)}
	}

	// Try splitting by H3 headings first
	sub_sections := split_by_h3(s)
	if len(sub_sections) > 1 {
		var chunks []Chunk
		for _, sub := range sub_sections {
			sub_chunks := chunk_section(sub, file_path, target_id, version)
			chunks = append(chunks, sub_chunks...)
		}
		return chunks
	}

	// No H3s or still too large: split by paragraphs
	return split_by_paragraphs(s, file_path, target_id, version)
}

func split_by_h3(s section) []section {
	var sections []section
	var current *section

	for _, block := range s.blocks {
		if heading, ok := block.(HeadingBlock); ok && heading.Level == 3 {
			if current != nil && len(current.blocks) > 0 {
				sections = append(sections, *current)
			}
			current = &section{
				heading_path: heading.Path,
				anchor:       heading.Anchor,
				blocks:       []Block{block},
			}
		} else {
			if current == nil {
				current = &section{
					heading_path: s.heading_path,
					anchor:       s.anchor,
					blocks:       []Block{},
				}
			}
			current.blocks = append(current.blocks, block)
		}
	}

	if current != nil && len(current.blocks) > 0 {
		sections = append(sections, *current)
	}

	return sections
}

func split_by_paragraphs(s section, file_path string, target_id string, version string) []Chunk {
	var chunks []Chunk
	var current_blocks []Block
	current_chars := 0

	flush := func() {
		if len(current_blocks) == 0 {
			return
		}
		content := render_blocks(current_blocks)
		chunk := create_chunk_from_blocks(s.heading_path, s.anchor, current_blocks, file_path, target_id, version, content)
		chunks = append(chunks, chunk)
		current_blocks = nil
		current_chars = 0
	}

	for _, block := range s.blocks {
		block_content := render_block(block)
		block_chars := len(block_content)

		// Code blocks are atomic - never split them
		if _, is_code := block.(CodeBlock); is_code {
			// If adding this code block exceeds limit, flush first
			if current_chars > 0 && current_chars+block_chars > MAX_CHUNK_CHARS {
				flush()
			}
			current_blocks = append(current_blocks, block)
			current_chars += block_chars
			continue
		}

		// For other blocks, check if we need to flush
		if current_chars+block_chars > MAX_CHUNK_CHARS && current_chars > 0 {
			flush()
		}

		current_blocks = append(current_blocks, block)
		current_chars += block_chars
	}

	flush()
	return chunks
}

func render_blocks(blocks []Block) string {
	var parts []string
	for _, block := range blocks {
		parts = append(parts, render_block(block))
	}
	return strings.Join(parts, "\n\n")
}

func render_block(block Block) string {
	switch b := block.(type) {
	case HeadingBlock:
		prefix := strings.Repeat("#", b.Level)
		return prefix + " " + b.Text
	case CodeBlock:
		if b.Language != "" {
			return "```" + b.Language + "\n" + b.Content + "\n```"
		}
		return "```\n" + b.Content + "\n```"
	case ParagraphBlock:
		return b.Content
	default:
		return ""
	}
}

func create_chunk(s section, file_path string, target_id string, version string, content string) Chunk {
	has_code := false
	for _, block := range s.blocks {
		if _, ok := block.(CodeBlock); ok {
			has_code = true
			break
		}
	}

	content_hash := hash_content(content)
	chunk_id := generate_chunk_id(target_id, version, file_path, s.anchor, content_hash)

	return Chunk{
		ID:          chunk_id,
		TargetID:    target_id,
		Version:     version,
		FilePath:    file_path,
		HeadingPath: s.heading_path,
		Anchor:      s.anchor,
		Content:     content,
		ContentHash: content_hash,
		HasCode:     has_code,
		TokenCount:  estimate_tokens(content),
	}
}

func create_chunk_from_blocks(heading_path []string, anchor string, blocks []Block, file_path string, target_id string, version string, content string) Chunk {
	has_code := false
	for _, block := range blocks {
		if _, ok := block.(CodeBlock); ok {
			has_code = true
			break
		}
	}

	content_hash := hash_content(content)
	chunk_id := generate_chunk_id(target_id, version, file_path, anchor, content_hash)

	return Chunk{
		ID:          chunk_id,
		TargetID:    target_id,
		Version:     version,
		FilePath:    file_path,
		HeadingPath: heading_path,
		Anchor:      anchor,
		Content:     content,
		ContentHash: content_hash,
		HasCode:     has_code,
		TokenCount:  estimate_tokens(content),
	}
}

func merge_tiny_chunks(chunks []Chunk) []Chunk {
	if len(chunks) <= 1 {
		return chunks
	}

	var result []Chunk
	var pending *Chunk

	for i := range chunks {
		chunk := chunks[i]

		if pending == nil {
			if chunk.TokenCount < MIN_CHUNK_TOKENS && i < len(chunks)-1 {
				pending = &chunk
			} else {
				result = append(result, chunk)
			}
			continue
		}

		// Merge pending with current if combined size is reasonable
		combined_content := pending.Content + "\n\n" + chunk.Content
		combined_tokens := estimate_tokens(combined_content)

		if combined_tokens <= MAX_CHUNK_TOKENS {
			// Merge
			merged := Chunk{
				TargetID:    pending.TargetID,
				Version:     pending.Version,
				FilePath:    pending.FilePath,
				HeadingPath: pending.HeadingPath,
				Anchor:      pending.Anchor,
				Content:     combined_content,
				ContentHash: hash_content(combined_content),
				HasCode:     pending.HasCode || chunk.HasCode,
				TokenCount:  combined_tokens,
			}
			merged.ID = generate_chunk_id(merged.TargetID, merged.Version, merged.FilePath, merged.Anchor, merged.ContentHash)

			if merged.TokenCount < MIN_CHUNK_TOKENS && i < len(chunks)-1 {
				pending = &merged
			} else {
				result = append(result, merged)
				pending = nil
			}
		} else {
			// Can't merge, output pending and handle current
			result = append(result, *pending)
			if chunk.TokenCount < MIN_CHUNK_TOKENS && i < len(chunks)-1 {
				pending = &chunk
			} else {
				result = append(result, chunk)
				pending = nil
			}
		}
	}

	if pending != nil {
		result = append(result, *pending)
	}

	return result
}

func estimate_tokens(content string) int {
	// Rough heuristic: 1 token ≈ 4 characters
	return len(content) / 4
}

func hash_content(content string) string {
	h := sha256.Sum256([]byte(content))
	return hex.EncodeToString(h[:])
}

func generate_chunk_id(target_id string, version string, file_path string, anchor string, content_hash string) string {
	h := sha256.New()
	h.Write([]byte(target_id + version + file_path + anchor + content_hash))
	return hex.EncodeToString(h.Sum(nil))[:16]
}
