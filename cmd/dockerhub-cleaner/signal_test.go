// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main_test

import (
	"bytes"
	stderrors "errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

var (
	buildOnce sync.Once
	builtBin  string
	errBuild  error
)

func cliBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "dockerhub-cleaner-signal-bin-*")
		if err != nil {
			errBuild = err
			return
		}
		builtBin = filepath.Join(dir, "dockerhub-cleaner")
		cmd := exec.Command("go", "build", "-o", builtBin, "github.com/bborbe/docker-utils/cmd/dockerhub-cleaner")
		out, err := cmd.CombinedOutput()
		if err != nil {
			errBuild = fmt.Errorf("go build: %v\n%s", err, out)
		}
	})
	if errBuild != nil {
		t.Fatalf("build dockerhub-cleaner binary: %v", errBuild)
	}
	return builtBin
}

// hangingProxy accepts connections and never answers, so the HTTPS request
// through it blocks until the context is cancelled.
func hangingProxy(t *testing.T) (string, func()) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	var mu sync.Mutex
	var conns []net.Conn
	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			mu.Lock()
			conns = append(conns, conn)
			mu.Unlock()
		}
	}()
	return "http://" + listener.Addr().String(), func() {
		_ = listener.Close()
		mu.Lock()
		for _, conn := range conns {
			_ = conn.Close()
		}
		mu.Unlock()
	}
}

type signalRun struct {
	exitCode int
	elapsed  time.Duration
	output   string
}

func runUntilSignal(t *testing.T, sig syscall.Signal, env []string, args ...string) signalRun {
	t.Helper()
	cmd := exec.Command(cliBinary(t), args...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("stdin pipe: %v", err)
	}
	defer func() { _ = stdin.Close() }()
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	time.Sleep(time.Second)
	select {
	case err := <-done:
		t.Fatalf("process exited before signal (%v):\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	default:
	}

	if err := cmd.Process.Signal(sig); err != nil {
		t.Fatalf("send %s: %v", sig, err)
	}
	start := time.Now()
	select {
	case err := <-done:
		elapsed := time.Since(start)
		code := 0
		if err != nil {
			var exitErr *exec.ExitError
			if !stderrors.As(err, &exitErr) {
				t.Fatalf("wait: %v", err)
			}
			code = exitErr.ExitCode()
		}
		return signalRun{exitCode: code, elapsed: elapsed, output: stdout.String() + stderr.String()}
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatalf("process still running 5s after %s:\nstdout: %s\nstderr: %s", sig, stdout.String(), stderr.String())
		return signalRun{}
	}
}

func signalEnv(overrides map[string]string) []string {
	env := make([]string, 0, len(os.Environ())+len(overrides))
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if _, ok := overrides[name]; ok {
			continue
		}
		env = append(env, kv)
	}
	for name, value := range overrides {
		env = append(env, name+"="+value)
	}
	return env
}

func TestDockerhubCleanerStopsOnSignalBlockedOnHTTPS(t *testing.T) {
	proxyURL, cleanup := hangingProxy(t)
	defer cleanup()
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			env := signalEnv(map[string]string{
				"HTTPS_PROXY": proxyURL,
				"https_proxy": proxyURL,
				"HTTP_PROXY":  proxyURL,
				"http_proxy":  proxyURL,
				"NO_PROXY":    "",
				"no_proxy":    "",
			})
			result := runUntilSignal(t, sig, env,
				"-url", "https://registry-1.docker.io", "-username", "test", "-max-age", "2400h")
			if result.exitCode == 0 {
				t.Errorf("exit status = 0 after %s, want non-zero\noutput: %s", sig, result.output)
			}
			if result.elapsed >= time.Second {
				t.Errorf("exit took %v after %s, want under 1s", result.elapsed, sig)
			}
		})
	}
}
