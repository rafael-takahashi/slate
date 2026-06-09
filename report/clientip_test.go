package report

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	cases := []struct {
		name         string
		remoteAddr   string
		realIPHeader string
		headers      map[string]string
		want         string
	}{
		{name: "ipv4 with port", remoteAddr: "198.51.100.23:54321", want: "198.51.100.23"},
		{name: "ipv6 with port", remoteAddr: "[2001:db8::1]:443", want: "2001:db8::1"},
		{name: "no port falls back to raw", remoteAddr: "198.51.100.23", want: "198.51.100.23"},
		{name: "empty", remoteAddr: "", want: ""},
		{
			name:       "header ignored when not configured",
			remoteAddr: "198.51.100.23:54321",
			headers:    map[string]string{"X-Real-IP": "203.0.113.9"},
			want:       "198.51.100.23",
		},
		{
			name:         "trusted header used",
			remoteAddr:   "10.0.0.1:54321",
			realIPHeader: "X-Real-IP",
			headers:      map[string]string{"X-Real-IP": "203.0.113.9"},
			want:         "203.0.113.9",
		},
		{
			name:         "trusted header missing falls back to peer",
			remoteAddr:   "10.0.0.1:54321",
			realIPHeader: "X-Real-IP",
			want:         "10.0.0.1",
		},
		{
			name:         "non-IP header value falls back to peer",
			remoteAddr:   "10.0.0.1:54321",
			realIPHeader: "X-Real-IP",
			headers:      map[string]string{"X-Real-IP": "evil, 203.0.113.9"},
			want:         "10.0.0.1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tc.remoteAddr
			for k, v := range tc.headers {
				r.Header.Set(k, v)
			}
			if got := clientIP(r, tc.realIPHeader); got != tc.want {
				t.Fatalf("clientIP = %q, want %q", got, tc.want)
			}
		})
	}
}
