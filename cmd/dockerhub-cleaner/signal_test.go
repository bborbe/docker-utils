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
	"sync/atomic"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var (
	signalBuildOnce sync.Once
	signalBinary    string
	errSignalBuild  error
)

func cliBinary() string {
	signalBuildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "dockerhub-cleaner-signal-bin-*")
		if err != nil {
			errSignalBuild = err
			return
		}
		signalBinary = filepath.Join(dir, "dockerhub-cleaner")
		cmd := exec.Command("go", "build", "-o", signalBinary, "github.com/bborbe/docker-utils/cmd/dockerhub-cleaner")
		out, err := cmd.CombinedOutput()
		if err != nil {
			errSignalBuild = fmt.Errorf("go build: %v\n%s", err, out)
		}
	})
	Expect(errSignalBuild).NotTo(HaveOccurred())
	return signalBinary
}

type hangingProxy struct {
	url      string
	accepted int64
	cleanup  func()
}

// newHangingProxy accepts connections and never answers, so the HTTPS request
// through it blocks until the context is cancelled. accepted counts the
// connections the binary opened, proving it reached the blocked request.
func newHangingProxy() *hangingProxy {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	proxy := &hangingProxy{url: "http://" + listener.Addr().String()}
	var mu sync.Mutex
	var conns []net.Conn
	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			atomic.AddInt64(&proxy.accepted, 1)
			mu.Lock()
			conns = append(conns, conn)
			mu.Unlock()
		}
	}()
	proxy.cleanup = func() {
		_ = listener.Close()
		mu.Lock()
		for _, conn := range conns {
			_ = conn.Close()
		}
		mu.Unlock()
	}
	return proxy
}

type signalRun struct {
	exitCode int
	elapsed  time.Duration
	output   string
}

// runUntilSignal starts the binary, waits until proveBlocked confirms the
// blocked state was reached (never a bare sleep: a signal sent before the
// handler is installed kills the process by default and would read as a pass),
// sends sig and waits for exit.
func runUntilSignal(sig syscall.Signal, env []string, proveBlocked func(), args ...string) signalRun {
	cmd := exec.Command(cliBinary(), args...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	stdin, err := cmd.StdinPipe()
	Expect(err).NotTo(HaveOccurred())
	defer func() { _ = stdin.Close() }()
	Expect(cmd.Start()).To(Succeed())

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	proveBlocked()
	select {
	case waitErr := <-done:
		Fail(fmt.Sprintf("process exited before signal (%v):\nstdout: %s\nstderr: %s", waitErr, stdout.String(), stderr.String()))
	default:
	}

	Expect(cmd.Process.Signal(sig)).To(Succeed())
	start := time.Now()
	select {
	case waitErr := <-done:
		elapsed := time.Since(start)
		code := 0
		if waitErr != nil {
			var exitErr *exec.ExitError
			if !stderrors.As(waitErr, &exitErr) {
				Fail(fmt.Sprintf("wait: %v", waitErr))
			}
			code = exitErr.ExitCode()
		}
		return signalRun{exitCode: code, elapsed: elapsed, output: stdout.String() + stderr.String()}
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		Fail(fmt.Sprintf("process still running 5s after %s:\nstdout: %s\nstderr: %s", sig, stdout.String(), stderr.String()))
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

var _ = Describe("Dockerhub Cleaner signal handling", func() {
	runBlocked := func(sig syscall.Signal) {
		proxy := newHangingProxy()
		defer proxy.cleanup()
		env := signalEnv(map[string]string{
			"HTTPS_PROXY": proxy.url,
			"https_proxy": proxy.url,
			"HTTP_PROXY":  proxy.url,
			"http_proxy":  proxy.url,
			"NO_PROXY":    "",
			"no_proxy":    "",
		})
		result := runUntilSignal(sig, env, func() {
			Eventually(func() int64 { return atomic.LoadInt64(&proxy.accepted) }, 15*time.Second, 50*time.Millisecond).
				Should(BeNumerically(">", 0))
		}, "-url", "https://registry-1.docker.io", "-username", "test", "-max-age", "2400h")
		// Exit code -1 is a signal-killed process, not the fix's non-zero exit.
		Expect(result.exitCode).To(BeNumerically(">", 0), "output: %s", result.output)
		Expect(result.elapsed).To(BeNumerically("<", time.Second))
	}

	It("exits non-zero within 1s when SIGINT cancels the blocked HTTPS request", func() {
		runBlocked(syscall.SIGINT)
	})

	It("exits non-zero within 1s when SIGTERM cancels the blocked HTTPS request", func() {
		runBlocked(syscall.SIGTERM)
	})
})
