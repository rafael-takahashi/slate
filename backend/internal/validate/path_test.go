package validate

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizePath(t *testing.T) {
	max := strings.Repeat("a", 100)
	tooLong := strings.Repeat("a", 101)

	cases := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"simple", "foo", "foo", false},
		{"nested", "a/b/c", "a/b/c", false},
		{"mixed chars", "a_b-c/d_1", "a_b-c/d_1", false},
		{"underscore only", "_", "_", false},
		{"hyphen only", "-", "-", false},
		{"max length", max, max, false},
		{"trim leading slash", "/foo", "foo", false},
		{"trim trailing slash", "foo/", "foo", false},
		{"trim both", "/foo/bar/", "foo/bar", false},
		{"trim multiple leading", "//foo", "foo", false},
		{"trim multiple trailing", "foo//", "foo", false},

		{"empty", "", "", true},
		{"slash only", "/", "", true},
		{"all slashes", "///", "", true},
		{"double slash internal", "a//b", "", true},
		{"space", "foo bar", "", true},
		{"bang", "foo!", "", true},
		{"unicode", "日本", "", true},
		{"dot", "foo.bar", "", true},
		{"too long", tooLong, "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizePath(tc.in)
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidPath) {
					t.Fatalf("want ErrInvalidPath, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if got != tc.want {
				t.Fatalf("want %q, got %q", tc.want, got)
			}
		})
	}
}
