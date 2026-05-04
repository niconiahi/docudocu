package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/license"
	"github.com/niconiahi/docudocu/internal/storage"
	"github.com/niconiahi/docudocu/internal/targets"
	"github.com/niconiahi/docudocu/internal/version"
)

func Status(args []string) {
	if error := license.RequireLicense(); error != nil {
		fmt.Fprintln(os.Stderr, error)
		os.Exit(1)
	}

	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: docudocu status <target@version>")
		fmt.Fprintln(os.Stderr, "Examples:")
		fmt.Fprintln(os.Stderr, "  docudocu status svelte@5.48.5")
		fmt.Fprintln(os.Stderr, "  docudocu status svelte-kit@2.15.0")
		os.Exit(1)
	}

	target_id, version_number, error := targets.ParseTargetVersion(args[0])
	if error != nil {
		fmt.Fprintln(os.Stderr, error)
		os.Exit(1)
	}

	target, error := targets.Get(target_id)
	if error != nil {
		fmt.Fprintf(os.Stderr, "Unknown target: %s\n", target_id)
		fmt.Fprintln(os.Stderr, "Available targets: svelte, svelte-kit")
		os.Exit(1)
	}

	print_status(target, version_number)
}

func print_status(target targets.Target, version_number string) {
	fmt.Printf("\n%s@%s Documentation Status\n", target.Name, version_number)
	fmt.Println(strings.Repeat("━", 50))
	fmt.Println()

	// Version info
	print_version_status(target.ID, version_number)
	fmt.Println()

	// Index info
	print_index_status(target.ID, version_number)
	fmt.Println()

	// Ollama info
	print_ollama_status()
	fmt.Println()
}

func print_version_status(target_id string, version_number string) {
	fmt.Println("Version")

	ver, error := version.Get(target_id, version_number)
	if error != nil {
		fmt.Printf("  Status:     Error reading version: %v\n", error)
		return
	}

	if ver == nil {
		fmt.Println("  Status:     Not downloaded ✗")
		fmt.Printf("  Action:     Run 'docudocu update %s@%s' to download\n", target_id, version_number)
		return
	}

	fmt.Printf("  Version:    %s\n", ver.Version)
	fmt.Printf("  Fetched:    %s\n", ver.FetchedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("  Size:       %s\n", format_bytes(ver.SizeBytes))
	fmt.Printf("  Hash:       %s...\n", truncate_hash(ver.ContentHash))
}

func print_index_status(target_id string, version_number string) {
	fmt.Println("Index")

	ver, _ := version.Get(target_id, version_number)
	if ver == nil {
		fmt.Println("  Status:     No version available ✗")
		return
	}

	// Check index files exist
	index_dir := storage.IndexDir(target_id)
	vector_path := filepath.Join(index_dir, "vectors.gob")
	bm25_path := filepath.Join(index_dir, "bm25.gob")

	vector_info, vector_error := os.Stat(vector_path)
	bm25_info, bm25_error := os.Stat(bm25_path)

	if os.IsNotExist(vector_error) || os.IsNotExist(bm25_error) {
		fmt.Println("  Status:     Not indexed ✗")
		fmt.Printf("  Action:     Run 'docudocu index %s@%s' to build index\n", target_id, version_number)
		return
	}

	// Get index state from database
	database, error := db.Open()
	if error != nil {
		fmt.Printf("  Status:     Error opening database: %v\n", error)
		return
	}
	defer database.Close()

	index_state, error := database.GetIndexState(target_id, version_number)
	if error != nil {
		fmt.Printf("  Status:     Error reading index state: %v\n", error)
		return
	}

	if index_state == nil {
		fmt.Println("  Status:     Partial (no state recorded) ⚠")
		return
	}

	fmt.Println("  Status:     Ready ✓")
	fmt.Printf("  Chunks:     %d\n", index_state.ChunkCount)
	fmt.Printf("  Indexed:    %s\n", index_state.IndexedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("  Vectors:    %s (%s)\n", shorten_path(vector_path), format_bytes(vector_info.Size()))
	fmt.Printf("  BM25:       %s (%s)\n", shorten_path(bm25_path), format_bytes(bm25_info.Size()))

	// Check if reindex needed
	if index_state.ContentHash != ver.ContentHash {
		fmt.Println()
		fmt.Println("  ⚠ Index is stale - version has been updated")
		fmt.Printf("  Action:     Run 'docudocu index %s@%s' to reindex\n", target_id, version_number)
	}
}

func print_ollama_status() {
	fmt.Println("Ollama")

	ctx := context.Background()
	ollama := embedding.NewOllamaClient()

	// Check if running
	error := ollama.Ping(ctx)
	if error != nil {
		fmt.Println("  Status:     Not running ✗")
		fmt.Println("  Action:     Start with 'ollama serve' or launch Ollama.app")
		return
	}

	fmt.Println("  Status:     Running ✓")
	fmt.Printf("  URL:        %s\n", ollama.URL())

	// Check if model is available
	model := ollama.Model()
	has_model, error := ollama.HasModel(ctx, model)
	if error != nil {
		fmt.Printf("  Model:      Error checking: %v\n", error)
		return
	}

	if has_model {
		fmt.Printf("  Model:      %s ✓\n", model)
	} else {
		fmt.Printf("  Model:      %s ✗ (not pulled)\n", model)
		fmt.Printf("  Action:     Run 'ollama pull %s'\n", model)
	}
}

func format_bytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func truncate_hash(hash string) string {
	if len(hash) > 8 {
		return hash[:8]
	}
	return hash
}

func shorten_path(path string) string {
	home, error := os.UserHomeDir()
	if error != nil {
		return path
	}
	if strings.HasPrefix(path, home) {
		return "~" + path[len(home):]
	}
	return path
}
