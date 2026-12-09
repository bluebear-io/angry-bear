package console

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// static serves the web build, falling back to index.html for client routes.
func (s *Server) static() http.Handler {
	dist := s.opts.Dist
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && s.proxy == nil {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if s.proxy != nil {
			s.proxy.ServeHTTP(w, r)
			return
		}
		if dist == nil || !fileExists(dist, "index.html") {
			http.Error(w, "the web build is missing: run the web build to create web/dist", http.StatusNotFound)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		if !fileExists(dist, name) {
			if inBuildDir(dist, name) {
				http.NotFound(w, r)
				return
			}
			name = "index.html"
		}
		http.ServeFileFS(w, r, dist, name)
	})
}

// inBuildDir reports whether name lies in a folder of the build, such as
// assets/: a missing file there is a missing asset, not a client route. A
// client route can end in a dot, as a project key like /Users/me/my.repo does.
func inBuildDir(fsys fs.FS, name string) bool {
	first, _, nested := strings.Cut(name, "/")
	if !nested {
		return false
	}
	info, err := fs.Stat(fsys, first)
	return err == nil && info.IsDir()
}

func fileExists(fsys fs.FS, name string) bool {
	info, err := fs.Stat(fsys, name)
	return err == nil && !info.IsDir()
}
