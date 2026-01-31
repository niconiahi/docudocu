package command

import (
	"fmt"
	"os"

	"github.com/niconiahi/docudocu/internal/license"
)

func Activate(arguments []string) {
	if len(arguments) < 1 {
		fmt.Fprintln(os.Stderr, "docudocu activate <license_key>")
		os.Exit(1)
	}

	key := arguments[0]
	lic, error := license.DecodeLicense(key)

	if error != nil {
		fmt.Fprintf(os.Stderr, "Invalid license: %v\n", error)
		os.Exit(1)
	}

	if error := license.SaveKey(key); error != nil {
		fmt.Fprintf(os.Stderr, "Failed to save license: %v\n", error)
	}

	fmt.Printf("License activated for %s\n", lic.Email)
}
