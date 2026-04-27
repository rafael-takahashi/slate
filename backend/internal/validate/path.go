package validate

import (
	"errors"
	"regexp"
	"strings"
)

var ErrInvalidPath = errors.New("invalid path")

var pathRe = regexp.MustCompile(`^[a-zA-Z0-9/_-]{1,100}$`)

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
