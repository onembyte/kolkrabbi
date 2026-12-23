package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDaemonExecutableHelp(t *testing.T) {
	// The build has no limit of its own: with nothing in the cache, on a machine
	// that is compiling the other tests, it can take longer than all of the rest.
	binary := filepath.Join(t.TempDir(), "kolkd")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, binary, "--help").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "-stdio") || !strings.Contains(string(out), "-token") {
		t.Fatalf("help: %v\n%s", err, out)
	}
	// An address that other machines can reach is refused with what this program takes.
	refused := exec.CommandContext(ctx, binary, "-addr", "0.0.0.0:0")
	refused.Env = []string{"HOME=" + t.TempDir()}
	out, err = refused.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "KOLKD_AUTH_TOKEN") || !strings.Contains(string(out), "-token") {
		t.Errorf("an open address: %v\n%s", err, out)
	}
	for _, token := range []string{"", "secret"} {
		empty := exec.CommandContext(ctx, binary, "-addr", "", "-token", token)
		empty.Env = []string{"HOME=" + t.TempDir()}
		out, err = empty.CombinedOutput()
		if ctx.Err() != nil || err == nil || !strings.Contains(string(out), "-addr") {
			t.Errorf("no address, with the token %q: %v\n%s", token, err, out)
		}
	}
}
