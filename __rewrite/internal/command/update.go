package command

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/niconiahi/docudocu/internal/license"
	"github.com/niconiahi/docudocu/internal/registry"
)

func Update(args []string) {
	if err := license.RequireKey(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	force := false
	var spe string

	for _, arg := range args {
		if arg == "--force" || arg == "-f" {
			force = true
		} else if !strings.HasPrefix(arg, "-") {
			spe = arg
		}
	}

	if spe == "" {
		fmt.Fprintln(os.Stderr, "Usage: docudocu update <target@version>")
		fmt.Fprintln(os.Stderr, "Example: docudocu update svelte@5.48.5")
		os.Exit(1)
	}

	library_name, version, err := registry.ParseSpecifier(spe)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	reg, err := registry.GetRegistry(library_name)

	if registry.VersionExists(library_name, version) && !force {
		fmt.Printf("version %s@%s already exists.\n", library_name, version)
		fmt.Println("use --force to re-download")
		return
	}
	log.Printf("this is the registry: %v", reg)
}
