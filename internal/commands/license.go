package commands

import (
	"fmt"
	"os"

	"github.com/niconiahi/docudocu/internal/license"
)

func License() {
	lic, err := license.GetActiveLicense()
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("Status: No license")
			fmt.Println("Run 'docudocu activate <license_key>' to activate")
			return
		}
		fmt.Fprintf(os.Stderr, "Error reading license: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Status: Active")
	fmt.Printf("Email: %s\n", lic.Email)
	fmt.Printf("Created: %s\n", lic.CreatedAt.Format("2006-01-02"))
}
