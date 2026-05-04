package commands

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/license"
	"github.com/niconiahi/docudocu/internal/mcp"
)

func Serve(args []string) {
	// Configure logging to stderr (stdout is for MCP protocol)
	log.SetOutput(os.Stderr)
	log.SetFlags(log.Ltime)

	if error := license.RequireLicense(); error != nil {
		log.Println(error)
		os.Exit(1)
	}

	// Check Ollama is running
	ctx := context.Background()
	ollama := embedding.NewOllamaClient()

	if error := ollama.Ping(ctx); error != nil {
		log.Println("Ollama is not running. Please start Ollama:")
		log.Println("  ollama serve")
		os.Exit(1)
	}

	// Open database
	database, error := db.Open()
	if error != nil {
		log.Printf("Failed to open database: %v\n", error)
		os.Exit(1)
	}
	defer database.Close()

	// Create tool handler (discovers all indexed targets with lazy loading)
	tools := mcp.NewToolHandler(database, ollama)

	// Log discovered targets
	indexed_count := tools.IndexedTargetCount()
	if indexed_count == 0 {
		log.Println("No indexed documentation found.")
		log.Println("Run 'docudocu sync <package.json>' first.")
		os.Exit(1)
	}

	log.Printf("MCP server ready (%d indexed targets, lazy loading enabled)\n", indexed_count)

	// Create and run MCP server
	server := mcp.NewServer(tools)

	// Handle shutdown signals
	signal_ctx, cancel := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	if error := server.Run(signal_ctx); error != nil {
		if error != context.Canceled {
			log.Printf("Server error: %v\n", error)
			os.Exit(1)
		}
	}

	log.Println("MCP server stopped")
}
