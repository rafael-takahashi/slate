package report

import (
	"net"
	"net/http"
)

// clientIP returns the client address recorded on abuse reports.
//
// When realIPHeader is empty (the default), the peer address in r.RemoteAddr
// is used directly — correct when clients connect straight to the backend, as
// in dev. When the backend sits behind a reverse proxy, every connection
// would otherwise appear to come from the proxy, so realIPHeader names a
// header the proxy is trusted to set with the real client address (e.g.
// nginx: `proxy_set_header X-Real-IP $remote_addr`). Only enable it when the
// backend is reachable exclusively through that proxy; the header value is
// attacker-controlled otherwise. A missing or non-IP header value falls back
// to the peer address.
func clientIP(r *http.Request, realIPHeader string) string {
	if realIPHeader != "" {
		if v := r.Header.Get(realIPHeader); net.ParseIP(v) != nil {
			return v
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
