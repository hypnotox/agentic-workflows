package repofs

import (
	"fmt"
	"regexp"
)

var slugPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// ValidateSlug checks a single path component and names it by label on error.
func ValidateSlug(label, slug string) error {
	if !slugPattern.MatchString(slug) {
		return fmt.Errorf("invalid %s %q: start with an ASCII letter or digit, then use ASCII letters, digits, hyphens, or underscores", label, slug)
	}
	return nil
}
