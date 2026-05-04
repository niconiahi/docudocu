package license

import (
	"errors"
	"os"
)

var ErrorNoLicense = errors.New("no valid license found. Run 'docudocu activate <license_key>' to activate")

func RequireLicense() error {
	_, err := GetActiveLicense()
	if err != nil {
		if os.IsNotExist(err) {
			return ErrorNoLicense
		}
		return ErrorNoLicense
	}
	return nil
}
