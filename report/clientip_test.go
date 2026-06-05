package report

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	cases := []struct {
		name string
		xff  string
		want string
	}{
		{"absent header", "", ""},
		{"single value", "198.51.100.23", "198.51.100.23"},
		{"trimmed", "  198.51.100.23  ", "198.51.100.23"},
		{"chain takes rightmost", "1.1.1.1, 198.51.100.23", "198.51.100.23"},
		{"spoofed leftmost ignored", "evil, 203.0.113.9", "203.0.113.9"},
		{"trailing comma skipped", "198.51.100.23, ", "198.51.100.23"},
		{"ipv6", "2001:db8::1", "2001:db8::1"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			if tc.xff != "" {
				r.Header.Set("X-Forwarded-For", tc.xff)
			}
			if got := clientIP(r); got != tc.want {
				t.Fatalf("clientIP = %q, want %q", got, tc.want)
			}
		})
	}
}
