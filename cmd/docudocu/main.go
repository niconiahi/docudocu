package main

import (
	"fmt"
	"os"

	"github.com/niconiahi/docudocu/internal/commands"
)

func main() {
	if len(os.Args) < 2 {
		commands.Help()
		os.Exit(0)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "activate":
		commands.Activate(args)
	case "license":
		commands.License()
	case "update":
		commands.Update(args)
	case "index":
		commands.Index(args)
	case "query":
		commands.Query(args)
	case "status":
		commands.Status(args)
	case "serve":
		commands.Serve(args)
	case "sync":
		commands.Sync(args)
	case "help", "--help", "-h":
		commands.Help()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		commands.Help()
		os.Exit(1)
	}
}
