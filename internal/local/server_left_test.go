//go:build !windows

package local

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/exectest"
)

// TestStandInForOllama is no test. It is the program that others start in place of Ollama:
// a server with a worker that has its output, as Ollama's runners do.
func TestStandInForOllama(t *testing.T) {
	if os.Getenv("KOLK_STANDS_IN_FOR_OLLAMA") == "" {
		t.Skip("a program that other tests run")
	}
	worker := exec.Command("sleep", "300")
	worker.Stdout = os.Stdout
	if err := worker.Start(); err != nil {
		t.Fatal(err)
	}
	serve := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			_, _ = io.WriteString(w, "Ollama is running")
		case "/api/version":
			_, _ = io.WriteString(w, `{"version":"0.33.1"}`)
		case "/v1/chat/completions":
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":\"%d %d\"}}]}\n\ndata: [DONE]\n\n", os.Getpid(), worker.Process.Pid)
		case "/crash":
			os.Exit(2)
		default:
			http.NotFound(w, r)
		}
	}
	fmt.Println("listening")
	t.Fatal(http.ListenAndServe(os.Getenv("OLLAMA_HOST"), http.HandlerFunc(serve)))
}

func gone(pid int) bool { return syscall.Kill(pid, 0) != nil }

func soon(what func() bool) bool {
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if what() {
			return true
		}
	}
	return false
}

// A server that crashed is started again for the next turn. Its workers do not leave with
// it: they have its output and the memory of the machine, and nobody else would end them.
func TestAServerThatCrashedIsStartedAgain(t *testing.T) {
	t.Parallel()
	for name, log := range map[string]io.Writer{"with its output in the panel": NewServeLog(20), "with no panel": nil} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bin := filepath.Join(t.TempDir(), "ollama")
			exectest.Write(t, bin, "#!/bin/sh\nKOLK_STANDS_IN_FOR_OLLAMA=1 exec '"+os.Args[0]+"' -test.run='^TestStandInForOllama$'\n")
			starter := &HostStarter{Binary: bin, Environ: os.Environ(), Out: io.Discard, ServeOutput: log}
			backend := NewLazyHostBackend(starter)
			defer func() { _ = backend.Close() }()
			ask := func() (server, worker int) {
				t.Helper()
				msg, _, err := backend.StreamChat(context.Background(), "qwen", nil, nil, nil)
				if err != nil {
					t.Fatalf("the turn failed: %v", err)
				}
				first, second, _ := strings.Cut(msg.Content, " ")
				server, _ = strconv.Atoi(first)
				worker, _ = strconv.Atoi(second)
				return server, worker
			}
			server, worker := ask()
			if again, _ := ask(); again != server || server == 0 {
				t.Fatalf("servers %d and %d, want one", server, again)
			}
			if answer, err := http.Get("http://" + backend.Addr() + "/crash"); err == nil {
				_ = answer.Body.Close()
				t.Fatal("it did not crash")
			}
			if !soon(func() bool { return gone(server) }) || !soon(func() bool { return gone(worker) }) {
				t.Errorf("left: the server %v, its worker %v", !gone(server), !gone(worker))
			}
			if !soon(func() bool {
				starter.mu.Lock()
				defer starter.mu.Unlock()
				process, ok := starter.process.(interface{ Exited() bool })
				return ok && process.Exited()
			}) {
				t.Error("nobody noticed that it has left")
			}
			next, worker := ask()
			if next == server {
				t.Errorf("the same server: %d", next)
			}
			if err := backend.Close(); err != nil || !soon(func() bool { return gone(next) && gone(worker) }) {
				t.Errorf("closed: %v, the server is gone: %v, its worker: %v", err, gone(next), gone(worker))
			}
		})
	}
}
