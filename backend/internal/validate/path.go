package validate

import (
	"errors"
	"regexp"
	"strings"
)

var ErrInvalidPath = errors.New("invalid path")

var pathRe = regexp.MustCompile(`^[a-zA-Z0-9/_-]{1,100}$`)

// NormalizePath strips leading/trailing slashes and validates the result.
// Rejects empty results, results > 100 chars, results containing "//",
// and results with characters outside the allowed set.
func NormalizePath(p string) (string, error) {
	p = strings.Trim(p, "/")
	if p == "" {
		return "", ErrInvalidPath
	}
	if strings.Contains(p, "//") {
		return "", ErrInvalidPath
	}
	if !pathRe.MatchString(p) {
		return "", ErrInvalidPath
	}
	return p, nil
}
