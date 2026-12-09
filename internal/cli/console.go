// console.go implements the angry-bear console command, which serves the
// web console on a loopback port.
package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/bluebear-io/angry-bear/internal/console"
	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/web"
)

const shutdownTimeout = 3 * time.Second

// NewConsoleCommand returns the console subcommand.
func NewConsoleCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "console",
		Short: "Open the angry-bear web console",
		Long: `Serve the web console on 127.0.0.1 and open it in the browser.

The printed URL carries a per-launch token that the console needs to change
anything. Stop it with Ctrl-C.`,
		Args: cobra.NoArgs,
		RunE: runConsole,
	}
	cmd.Flags().Int("port", 0, "Port to listen on (0 picks a free port)")
	cmd.Flags().Bool("no-open", false, "Do not open the browser")
	cmd.Flags().String("dev", "", "Proxy non-API requests to this dev server URL")
	return cmd
}

func runConsole(cmd *cobra.Command, args []string) error {
	port, _ := cmd.Flags().GetInt("port")
	noOpen, _ := cmd.Flags().GetBool("no-open")
	dev, _ := cmd.Flags().GetString("dev")

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("finding home directory: %w", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}
	dist, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return fmt.Errorf("opening embedded web build: %w", err)
	}
	if err := checkWebBuild(dist, dev); err != nil {
		return err
	}
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return fmt.Errorf("generating token: %w", err)
	}
	token := hex.EncodeToString(tokenBytes)

	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) {
			return fmt.Errorf("port %d is in use; pick another with --port", port)
		}
		return fmt.Errorf("listening: %w", err)
	}
	defer func() { _ = ln.Close() }()
	actual := ln.Addr().(*net.TCPAddr).Port
	origin := "http://127.0.0.1:" + strconv.Itoa(actual)

	srv, err := console.New(console.Options{
		Home:       home,
		Root:       engine.ResolveProjectRoot(cwd),
		Token:      token,
		Origin:     origin,
		Dist:       dist,
		DevProxy:   dev,
		HookHealth: CheckHookHealth,
	})
	if err != nil {
		return err
	}
	httpSrv := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}

	// Open streams only end when the console server closes, so Shutdown would
	// otherwise wait on them until its timeout.
	httpSrv.RegisterOnShutdown(func() { _ = srv.Close() })

	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() { serveErr <- httpSrv.Serve(ln) }()

	url := fmt.Sprintf("%s/?token=%s", origin, token)
	fmt.Fprintf(cmd.OutOrStdout(), "angry-bear console: %s\n", url)
	if !noOpen {
		if err := openBrowser(url); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: could not open the browser: %v\n", err)
		}
	}

	var runErr error
	select {
	case <-ctx.Done():
	case err := <-serveErr:
		runErr = fmt.Errorf("serving: %w", err)
	}

	shutCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := httpSrv.Shutdown(shutCtx); err != nil && runErr == nil {
		runErr = fmt.Errorf("shutting down: %w", err)
	}
	if err := srv.Close(); err != nil && runErr == nil {
		runErr = fmt.Errorf("stopping live updates: %w", err)
	}
	return runErr
}

// checkWebBuild fails when the binary carries no web build and no dev server
// stands in for it: a `go install` build embeds only web/dist/.gitkeep.
func checkWebBuild(dist fs.FS, dev string) error {
	if dev != "" {
		return nil
	}
	if info, err := fs.Stat(dist, "index.html"); err == nil && !info.IsDir() {
		return nil
	}
	return errors.New("this binary has no web console build: install a release binary (Homebrew or GitHub releases), or build from source with `make build`")
}

func openBrowser(url string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}
