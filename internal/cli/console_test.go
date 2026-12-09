package cli_test

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bluebear-io/angry-bear/internal/cli"
)

func TestConsolePortInUse(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	port := ln.Addr().(*net.TCPAddr).Port

	cmd := cli.NewConsoleCommand()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--no-open", "--dev", "http://127.0.0.1:9", "--port", strconv.Itoa(port)})
	err = cmd.Execute()
	want := "port " + strconv.Itoa(port) + " is in use"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want it to contain %q", err, want)
	}
}

func TestConsoleServesHealth(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Chdir(t.TempDir())

	pr, pw := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	cmd := cli.NewConsoleCommand()
	cmd.SetOut(pw)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--no-open", "--dev", "http://127.0.0.1:9"})
	done := make(chan error, 1)
	go func() {
		err := cmd.ExecuteContext(ctx)
		_ = pw.Close()
		done <- err
	}()

	line, err := bufio.NewReader(pr).ReadString('\n')
	if err != nil {
		t.Fatalf("reading URL line: %v", err)
	}
	const prefix = "angry-bear console: "
	if !strings.HasPrefix(line, prefix) {
		t.Fatalf("line = %q", line)
	}
	url := strings.TrimSpace(strings.TrimPrefix(line, prefix))
	if !strings.HasPrefix(url, "http://127.0.0.1:") || !strings.Contains(url, "/?token=") {
		t.Fatalf("url = %q", url)
	}
	token := url[strings.Index(url, "token=")+len("token="):]
	if len(token) != 64 {
		t.Fatalf("token %q is not 32 hex bytes", token)
	}
	go func() { _, _ = io.Copy(io.Discard, pr) }()

	resp, err := http.Get(url[:strings.Index(url, "/?")] + "/api/projects")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("command did not stop after cancel")
	}
}

func TestConsoleStopsPromptlyWithOpenStream(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Chdir(t.TempDir())

	pr, pw := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := cli.NewConsoleCommand()
	cmd.SetOut(pw)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--no-open", "--dev", "http://127.0.0.1:9"})
	done := make(chan error, 1)
	go func() {
		err := cmd.ExecuteContext(ctx)
		_ = pw.Close()
		done <- err
	}()

	line, err := bufio.NewReader(pr).ReadString('\n')
	if err != nil {
		t.Fatalf("reading URL line: %v", err)
	}
	go func() { _, _ = io.Copy(io.Discard, pr) }()
	url := strings.TrimSpace(strings.TrimPrefix(line, "angry-bear console: "))
	base := url[:strings.Index(url, "/?")]

	resp, err := http.Get(base + "/api/stream")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	br := bufio.NewReader(resp.Body)
	for {
		l, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("reading stream: %v", err)
		}
		if strings.HasPrefix(l, "event: snapshot") {
			break
		}
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown with an open stream: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("command still running 2s after cancel with an open stream")
	}
}
