package slate

import (
	"errors"
	"regexp"
	"strings"
)

const MaxContentBytes = 100 * 1024

const TakedownNotice = "This page has been removed."

var (
	ErrInvalidPath = errors.New("invalid path")
	ErrNotFound    = errors.New("slate not found")
	ErrLocked      = errors.New("slate is locked")
	ErrConflict    = errors.New("version conflict")
	ErrBadBase     = errors.New("base_version ahead of current")
)

type Path string

var pathRe = regexp.MustCompile(`^[a-zA-Z0-9/_-]{1,100}$`)

func ParsePath(raw string) (Path, error) {
	raw = strings.Trim(raw, "/")
	if raw == "" || strings.Contains(raw, "//") || !pathRe.MatchString(raw) {
		return "", ErrInvalidPath
	}
	return Path(raw), nil
}

func (p Path) String() string { return string(p) }

type Slate struct {
	Path    Path
	Content string
	Version int
	Locked  bool
}
