// Package console serves the angry-bear web console: a JSON API over the
// workspace, event log and judge runs, plus the embedded web build.
package console

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync"
)

// Options configures a Server.
type Options struct {
	Home string // user home; holds ~/.angry-bear/events.log
	// Token must accompany every mutating request in X-Angry-Bear-Token.
	Token string
	// Origin is the server's own origin, e.g. "http://127.0.0.1:4321"; every
	// mutating request must carry it in its Origin header.
	Origin string
	// Dist is the web build. Without an index.html, pages answer 404.
	Dist fs.FS
	// DevProxy, when set, forwards non-API requests to this URL (a dev server)
	// instead of serving Dist.
	DevProxy string
	// Agents names every registered adapter, in display order.
	Agents []string
	// HookHealth reports which agents have their hooks installed.
	HookHealth func() map[string]bool
}

// Server is the console's HTTP handler.
type Server struct {
	opts    Options
	proxy   *httputil.ReverseProxy
	hosts   map[string]bool
	origins map[string]bool

	// editMu serialises writes to rules and config files, which are
	// read-modify-write.
	editMu sync.Mutex

	hubMu sync.Mutex
	hub   *hub // started by the first stream
}

// New returns a server over every project angry-bear hooks have run in.
func New(opts Options) (*Server, error) {
	if opts.Token == "" || opts.Origin == "" {
		return nil, errors.New("console: Token and Origin are required")
	}
	if len(opts.Agents) == 0 {
		return nil, errors.New("console: Agents is required")
	}
	if opts.HookHealth == nil {
		return nil, errors.New("console: HookHealth is required")
	}
	if opts.Home == "" {
		return nil, errors.New("console: Home is required")
	}
	hosts, err := allowedHosts(opts.Origin)
	if err != nil {
		return nil, fmt.Errorf("console: invalid Origin %q", opts.Origin)
	}
	origins, err := allowedOrigins(opts.Origin)
	if err != nil {
		return nil, fmt.Errorf("console: invalid Origin %q", opts.Origin)
	}
	s := &Server{opts: opts, hosts: hosts, origins: origins}
	if opts.DevProxy != "" {
		target, err := url.Parse(opts.DevProxy)
		if err != nil || target.Host == "" {
			return nil, fmt.Errorf("console: invalid DevProxy %q", opts.DevProxy)
		}
		s.proxy = httputil.NewSingleHostReverseProxy(target)
	}
	return s, nil
}

// Handler returns the server's routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	s.routes(mux)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "no such endpoint")
	})
	mux.Handle("/", s.static())
	return s.guard(mux)
}

func (s *Server) eventsPath() string {
	return eventsLogPath(s.opts.Home)
}

func isNotExist(err error) bool { return errors.Is(err, os.ErrNotExist) }
