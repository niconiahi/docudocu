package command

import (
	"fmt"
	"os"

	"github.com/niconiahi/docudocu/internal/license"
)

func Activate(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "docudocu activate <license_key>")
		os.Exit(1)
	}

	key := args[0]
	lic, err := license.DecodeLicense(key)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid license: %v\n", err)
		os.Exit(1)
	}

	if error := license.SaveKey(key); error != nil {
		fmt.Fprintf(os.Stderr, "Failed to save license: %v\n", error)
	}

	fmt.Printf("License activated for %s\n", lic.Email)
}
