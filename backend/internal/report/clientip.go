package report

import (
	"net/http"
	"strings"
)

// clientIP returns the client IP as reported by the reverse proxy.
//
// The backend listens only on a Unix domain socket, so there is no network peer
// to inspect (r.RemoteAddr is the socket name, not an address). The socket's
// filesystem permissions are the trust boundary: anything arriving on it came
// from nginx, which sets X-Forwarded-For to the real client address. We take the
// rightmost entry — the hop the proxy itself attached — so a client cannot
// smuggle a spoofed value by sending its own X-Forwarded-For. Returns "" when
// the header is absent (e.g. a direct socket probe).
func clientIP(r *http.Request) string {
	xff := r.Header.Get("X-Forwarded-For")
	if xff == "" {
		return ""
	}
	parts := strings.Split(xff, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		if ip := strings.TrimSpace(parts[i]); ip != "" {
			return ip
		}
	}
	return ""
}
