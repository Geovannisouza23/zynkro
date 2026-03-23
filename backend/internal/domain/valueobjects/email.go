package valueobjects

import (
	"errors"
	"regexp"
	"strings"
)

var emailPattern = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func NormalizeEmail(raw string) string {
	return strings.TrimSpace(strings.ToLower(raw))
}

func ValidateEmail(raw string) error {
	normalized := NormalizeEmail(raw)
	if normalized == "" {
		return errors.New("email is required")
	}
	if !emailPattern.MatchString(normalized) {
		return errors.New("invalid email format")
	}
	return nil
}
