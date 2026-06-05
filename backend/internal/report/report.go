// Package report is the abuse-report domain: a report references a slate (by
// slate.Path) under a validated category, with optional free-text context.
package report

import (
	"errors"

	"github.com/rafael-takahashi/slate/backend/internal/slate"
)

// MaxContextChars caps the free-text context on a report.
const MaxContextChars = 500

var ErrInvalidCategory = errors.New("invalid report category")

// Category is a validated report reason. Construct one with ParseCategory.
type Category string

var validCategories = map[Category]struct{}{
	"spam":       {},
	"illegal":    {},
	"harassment": {},
	"csam":       {},
	"malware":    {},
	"other":      {},
}

// ParseCategory validates a raw category against the allow-list.
func ParseCategory(raw string) (Category, error) {
	c := Category(raw)
	if _, ok := validCategories[c]; !ok {
		return "", ErrInvalidCategory
	}
	return c, nil
}

// String returns the category for storage and transport.
func (c Category) String() string { return string(c) }

// Report is a submitted abuse report. Path reuses the slate domain's value
// object — a report is always about some slate.
type Report struct {
	Path       slate.Path
	Category   Category
	Context    string
	ReporterIP string
}
