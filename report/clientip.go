package report

import (
	"net"
	"net/http"
)

// clientIP returns the address of the connecting peer, recorded on abuse
// reports. The backend listens on a plain TCP socket in dev, so the peer
// address in r.RemoteAddr is the client itself — there is no reverse proxy to
// consult and no X-Forwarded-For to trust. Returns "" if RemoteAddr has no
// host part.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
