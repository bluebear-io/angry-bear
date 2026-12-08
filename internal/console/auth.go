package console

import (
	"crypto/subtle"
	"net/http"
)

// guard rejects mutating requests that lack the session token or come from a
// page on another origin. Reads need neither: the server listens on loopback
// only.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			token := r.Header.Get("X-Angry-Bear-Token")
			if subtle.ConstantTimeCompare([]byte(token), []byte(s.opts.Token)) != 1 {
				writeError(w, http.StatusForbidden, "missing or wrong token")
				return
			}
			if r.Header.Get("Origin") != s.opts.Origin {
				writeError(w, http.StatusForbidden, "request origin not allowed")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
