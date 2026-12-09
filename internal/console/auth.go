package console

import (
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"net/url"
)

// allowedHosts are the Host values the server answers to: its own address and
// localhost on the same port. Any other name could be a DNS-rebinding page.
func allowedHosts(origin string) (map[string]bool, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.Port() == "" {
		return nil, errors.New("invalid origin")
	}
	return map[string]bool{u.Host: true, net.JoinHostPort("localhost", u.Port()): true}, nil
}

// allowedOrigins are the page origins whose mutations are accepted: the
// server's own and localhost on the same port, as allowedHosts.
func allowedOrigins(origin string) (map[string]bool, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.Port() == "" {
		return nil, errors.New("invalid origin")
	}
	return map[string]bool{origin: true, u.Scheme + "://" + net.JoinHostPort("localhost", u.Port()): true}, nil
}

// guard rejects mutating requests that lack the session token or come from a
// page on another origin. Reads need neither: the server listens on loopback
// only.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.hosts[r.Host] {
			writeError(w, http.StatusForbidden, "host not allowed")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			token := r.Header.Get("X-Angry-Bear-Token")
			if subtle.ConstantTimeCompare([]byte(token), []byte(s.opts.Token)) != 1 {
				writeError(w, http.StatusForbidden, "missing or wrong token")
				return
			}
			if !s.origins[r.Header.Get("Origin")] {
				writeError(w, http.StatusForbidden, "request origin not allowed")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
