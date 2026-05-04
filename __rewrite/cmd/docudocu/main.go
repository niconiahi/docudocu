package main

import (
	"os"

	"github.com/niconiahi/docudocu/internal/command"
)

func main() {
	if len(os.Args) < 2 {
		command.Help()
		os.Exit(0)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	switch cmd {
	case "help":
		command.Help()
	case "activate":
		command.Activate(args)
	case "license":
		command.License()
	case "update":
		command.Update(args)
	}
}
