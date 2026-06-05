package report

import (
	"errors"

	"github.com/rafael-takahashi/slate/backend/internal/slate"
)

const MaxContextChars = 500

var ErrInvalidCategory = errors.New("invalid report category")

type Category string

var validCategories = map[Category]struct{}{
	"spam":       {},
	"illegal":    {},
	"harassment": {},
	"csam":       {},
	"malware":    {},
	"other":      {},
}

func ParseCategory(raw string) (Category, error) {
	c := Category(raw)
	if _, ok := validCategories[c]; !ok {
		return "", ErrInvalidCategory
	}
	return c, nil
}

func (c Category) String() string { return string(c) }

type Report struct {
	Path       slate.Path
	Category   Category
	Context    string
	ReporterIP string
}
