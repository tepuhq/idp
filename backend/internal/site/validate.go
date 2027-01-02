package site

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var nameRegexp = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func ValidateName(name string) error {
	if len(name) < 3 || len(name) > 40 {
		return fmt.Errorf("%w: name must be between 3 and 40 characters", ErrInvalid)
	}
	if !nameRegexp.MatchString(name) {
		return fmt.Errorf("%w: name must contain only lowercase letters, numbers and single hyphens, and cannot start or end with a hyphen", ErrInvalid)
	}
	return nil
}

func NormalizeTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if n := utf8.RuneCountInString(title); n < 1 || n > 100 {
		return "", fmt.Errorf("%w: title must be between 1 and 100 characters", ErrInvalid)
	}
	return title, nil
}
