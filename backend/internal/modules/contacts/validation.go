package contacts

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"
)

func Validate(input Input) error {
	if length(strings.TrimSpace(input.Name)) < 1 || length(input.Name) > 120 {
		return fmt.Errorf("name must be between 1 and 120 characters")
	}
	if !validEmail(input.Email) {
		return fmt.Errorf("email format is invalid")
	}
	if length(strings.TrimSpace(input.Subject)) < 1 || length(input.Subject) > 180 {
		return fmt.Errorf("subject must be between 1 and 180 characters")
	}
	if length(strings.TrimSpace(input.Message)) < 1 || length(input.Message) > 5000 {
		return fmt.Errorf("message must be between 1 and 5000 characters")
	}
	return nil
}

func validEmail(value string) bool {
	if len(value) > 255 {
		return false
	}
	parsed, err := mail.ParseAddress(value)
	return err == nil && parsed.Address == value
}
func length(value string) int { return utf8.RuneCountInString(value) }
