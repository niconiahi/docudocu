//go:build mage

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

const (
	ollamaURL   = "http://localhost:11434"
	ollamaModel = "rjmalagon/gte-qwen2-1.5b-instruct-embed-f16"
)

type Test mg.Namespace
type Ollama mg.Namespace

func (Test) Default() error {
	return sh.RunV("go", "test", "./...")
}

func (Test) Verbose() error {
	return sh.RunV("go", "test", "./...", "-v")
}

func (Test) Integration(pattern string) error {
	if pattern == "" {
		return sh.RunV("go", "test", "-v", "./integration/...")
	}
	return sh.RunV("go", "test", "-v", "-run", pattern, "./integration/...")
}

var Aliases = map[string]interface{}{
	"test": Test.Default,
}

func Build() error {
	return sh.Run("go", "build", "-o", "docudocu", "./cmd/docudocu")
}

func Clean() error {
	os.Remove("docudocu")
	home, _ := os.UserHomeDir()
	return os.RemoveAll(home + "/.docudocu")
}

// Ollama:Status checks if Ollama is running and model is available
func (Ollama) Status() error {
	fmt.Println("Checking Ollama status...")

	// Check if server is running
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(ollamaURL + "/api/tags")
	if err != nil {
		fmt.Println("✗ Ollama is not running")
		fmt.Println("  Start it with: ollama serve")
		return fmt.Errorf("ollama not running")
	}
	defer resp.Body.Close()

	fmt.Println("✓ Ollama is running")

	// Check if model is available
	var result struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}

	for _, m := range result.Models {
		if strings.HasPrefix(m.Name, ollamaModel) {
			fmt.Printf("✓ Model %s is available\n", ollamaModel)
			return nil
		}
	}

	fmt.Printf("✗ Model %s not found\n", ollamaModel)
	fmt.Printf("  Pull it with: mage ollama:pull\n")
	return fmt.Errorf("model not found")
}

// Ollama:Pull downloads the embedding model
func (Ollama) Pull() error {
	fmt.Printf("Pulling %s...\n", ollamaModel)
	return sh.RunV("ollama", "pull", ollamaModel)
}

// Ollama:Setup ensures Ollama is ready (checks server, pulls model if needed)
func (Ollama) Setup() error {
	fmt.Println("Setting up Ollama...")

	// Check if server is running
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(ollamaURL + "/api/tags")
	if err != nil {
		fmt.Println("✗ Ollama is not running")
		fmt.Println()
		fmt.Println("Please start Ollama first:")
		fmt.Println("  ollama serve")
		fmt.Println()
		fmt.Println("Or if using the macOS app, launch Ollama.app")
		return fmt.Errorf("ollama not running")
	}
	defer resp.Body.Close()

	fmt.Println("✓ Ollama is running")

	// Check if model exists
	var result struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}

	for _, m := range result.Models {
		if strings.HasPrefix(m.Name, ollamaModel) {
			fmt.Printf("✓ Model %s is ready\n", ollamaModel)
			fmt.Println()
			fmt.Println("Ready to index! Run:")
			fmt.Println("  ./docudocu index svelte")
			return nil
		}
	}

	// Pull model
	fmt.Printf("Pulling %s (this may take a few minutes)...\n", ollamaModel)
	if err := sh.RunV("ollama", "pull", ollamaModel); err != nil {
		return err
	}

	fmt.Println()
	fmt.Println("✓ Setup complete! Run:")
	fmt.Println("  ./docudocu index svelte")
	return nil
}

// Ollama:Run starts Ollama server in background (if not already running)
func (Ollama) Run() error {
	// Check if already running
	client := &http.Client{Timeout: 2 * time.Second}
	if resp, err := client.Get(ollamaURL + "/api/tags"); err == nil {
		resp.Body.Close()
		fmt.Println("Ollama is already running")
		return nil
	}

	fmt.Println("Starting Ollama server...")
	cmd := exec.Command("ollama", "serve")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}

	// Wait for server to be ready
	for i := 0; i < 10; i++ {
		time.Sleep(500 * time.Millisecond)
		if resp, err := client.Get(ollamaURL + "/api/tags"); err == nil {
			resp.Body.Close()
			fmt.Println("✓ Ollama server started")
			return nil
		}
	}

	return fmt.Errorf("ollama server failed to start")
}
