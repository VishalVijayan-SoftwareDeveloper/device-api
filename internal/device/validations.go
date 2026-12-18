package device

import (
	"strings"
	"unicode/utf8"
)

func validateName(name string) error {
	if strings.TrimSpace(name) == "" ||
		utf8.RuneCountInString(name) > 255 {
		return ErrInvalidName
	}

	return nil
}

func validateBrand(brand string) error {
	if strings.TrimSpace(brand) == "" ||
		utf8.RuneCountInString(brand) > 255 {
		return ErrInvalidBrand
	}

	return nil
}

func validateState(state State) error {
	if !state.IsValid() {
		return ErrInvalidState
	}

	return nil
}
