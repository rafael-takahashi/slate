// Package slate is the slate domain: the page identified by a path, its content
// and version, the rules for a valid path, and the optimistic-concurrency
// vocabulary. It is the core domain — the report domain references a slate by
// its Path.
package slate

import (
	"errors"
	"regexp"
	"strings"
)

// MaxContentBytes is the largest content a slate may hold.
const MaxContentBytes = 100 * 1024

// TakedownNotice is the content a slate is replaced with when removed via the
// abuse process.
const TakedownNotice = "This page has been removed."

var (
	ErrInvalidPath = errors.New("invalid path")
	ErrNotFound    = errors.New("slate not found")
	ErrLocked      = errors.New("slate is locked")
	ErrConflict    = errors.New("version conflict")
	ErrBadBase     = errors.New("base_version ahead of current")
)

// Path is a validated slate address. The zero value is not a valid path;
// construct one with ParsePath so an invalid path cannot be represented.
type Path string

var pathRe = regexp.MustCompile(`^[a-zA-Z0-9/_-]{1,100}$`)

// ParsePath normalizes (trims surrounding slashes) and validates a raw path,
// returning ErrInvalidPath if it is empty, contains "//", or holds disallowed
// characters.
func ParsePath(raw string) (Path, error) {
	raw = strings.Trim(raw, "/")
	if raw == "" || strings.Contains(raw, "//") || !pathRe.MatchString(raw) {
		return "", ErrInvalidPath
	}
	return Path(raw), nil
}

// String returns the path for storage and transport.
func (p Path) String() string { return string(p) }

// Slate is a stored page.
type Slate struct {
	Path    Path
	Content string
	Version int
	Locked  bool
}
