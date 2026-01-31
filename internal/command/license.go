package command

import (
	"fmt"
	"os"

	"github.com/niconiahi/docudocu/internal/license"
)

func License() {
	lic, error := license.GetActiveLicense()
	if error != nil {
		if !os.IsNotExist(error) {
			fmt.Println("Status: inactive license")
			fmt.Println("Run 'docudocu activate <license_key>' to activate")
			return
		}
		fmt.Fprintf(os.Stderr, "Error reading license: %v\n", error)
		os.Exit(1)
	}
	fmt.Println("Status: active license")
	fmt.Printf("Email: %s\n", lic.Email)
	fmt.Printf("Created at: %s\n", lic.CreatedAt.Format("2005-05-24"))
}
