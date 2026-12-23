package cli

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestServeHelpAndUsage(t *testing.T) {
	t.Parallel()
	a, out, _ := newTestApp(t, "")
	if err := a.runHelp(context.Background(), []string{"serve"}); err != nil {
		t.Fatalf("runHelp serve: %v", err)
	}
	if !strings.Contains(out.String(), "usage: kolk serve") {
		t.Errorf("missing usage line: %s", out.String())
	}
}

func TestServeStdioShutdownCleanly(t *testing.T) {
	a, _, _ := newTestApp(t, "")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := a.runServe(ctx, []string{"--stdio"})
	if err != nil && !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Fatalf("runServe --stdio error: %v", err)
	}
}

// A bearer token on the command line is in `ps` for every user on the machine
// and in the shell's history file afterwards. The environment and pairing both
// exist; the flag form is refused, and the refusal names them.
func TestServeRefusesABearerTokenOnTheCommandLine(t *testing.T) {
	a, _, _ := newTestApp(t, "")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := a.runServe(ctx, []string{"--token", "bearer-secret-on-argv", "--stdio"})
	if err == nil || errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("serve ran with a token on argv (err=%v); it must refuse before doing anything", err)
	}
	for _, want := range []string{"KOLK_AUTH_TOKEN", "--pair"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal does not name %s: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "bearer-secret-on-argv") {
		t.Errorf("refusal echoes the token: %v", err)
	}
}

// The environment form keeps working: that is the way out the refusal names.
func TestServeStillTakesTheTokenFromTheEnvironment(t *testing.T) {
	setEnv(t, "KOLK_AUTH_TOKEN", "from-the-environment")
	a, _, _ := newTestApp(t, "")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := a.runServe(ctx, []string{"--stdio"})
	if err != nil && !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Fatalf("serve with the token in the environment: %v", err)
	}
}

// The forms that the options of kolk serve can have. A single dash is how some have
// written them since the command exists.
func TestServeReadsItsOptions(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]serveOptions{
		"":                               {addr: "127.0.0.1:4096"},
		"--addr 127.0.0.1:0 --pair":      {addr: "127.0.0.1:0", pair: true},
		"--addr=127.0.0.1:0 --new":       {addr: "127.0.0.1:0", fresh: true},
		"-addr 127.0.0.1:0 -new -stdio":  {addr: "127.0.0.1:0", fresh: true, stdio: true},
		"--session s_1 --stdio":          {addr: "127.0.0.1:4096", session: "s_1", stdio: true},
		"--token secret":                 {addr: "127.0.0.1:4096", token: "secret"},
		"--help":                         {addr: "127.0.0.1:4096", help: true},
		"-h --pair":                      {addr: "127.0.0.1:4096", help: true, pair: true},
		"--token= --addr unix:/tmp/sock": {addr: "unix:/tmp/sock"},
	} {
		got, err := parseServe(strings.Fields(line))
		if err != nil || got != want {
			t.Errorf("kolk serve %s: %+v (%v), want %+v", line, got, err, want)
		}
	}
}

// A wrong one is a usage error, as everywhere else, and nothing starts.
func TestServeRefusesWhatItDoesNotKnow(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]string{
		"--nope":           "unknown flag \"--nope\" (try `kolk help serve`)",
		"--nope=1":         "unknown flag \"--nope\" (try `kolk help serve`)",
		"---new":           "unknown flag \"---new\" (try `kolk help serve`)",
		"--addr":           "flag --addr needs a value: --addr <addr>",
		"--pair=maybe":     "flag --pair takes no value",
		"--new now":        `kolk serve does not take "now", so nothing was done. usage: kolk serve [--addr <addr>] [--pair] [--stdio]`,
		"-- --new":         `kolk serve does not take "--new", so nothing was done. usage: kolk serve [--addr <addr>] [--pair] [--stdio]`,
		"--new --stdio -":  `kolk serve does not take "-", so nothing was done. usage: kolk serve [--addr <addr>] [--pair] [--stdio]`,
		"--model x --help": "unknown flag \"--model\" (try `kolk help serve`)",
	} {
		a, out, errOut := newTestApp(t, "")
		err := a.runServe(context.Background(), strings.Fields(line))
		var usage *UsageError
		if !errors.As(err, &usage) || usage.Msg != want || out.String()+errOut.String() != "" {
			t.Errorf("kolk serve %s: %v and %q, want %q", line, err, out.String()+errOut.String(), want)
		}
	}
}

// Every option is in the help, which is an answer and not an error.
func TestServeHelpListsTheOptions(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"serve", "--help"}, {"serve", "-h"}, {"help", "serve"}} {
		a, out, _ := newTestApp(t, "")
		if err := a.dispatch(context.Background(), args); err != nil {
			t.Fatalf("kolk %s: %v", strings.Join(args, " "), err)
		}
		for _, want := range []string{"usage: kolk serve", "\n  --addr <addr> ", "\n  --pair ", "\n  --stdio ", "\n  --session <id> ", "\n  --new "} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("kolk %s does not say %q: %s", strings.Join(args, " "), want, out.String())
			}
		}
	}
}

// Without a token kolk serves this machine alone. The refusal comes before a question or a
// port, and names what kolk serve takes: --token is refused, and --pair ends here again.
func TestServeRefusesAnOpenAddressWithAdviceThatWorks(t *testing.T) {
	t.Parallel()
	for _, addr := range []string{"0.0.0.0:4097", ":4097", "[::]:4097", "192.0.2.5:4097", "kolk.example:4097", "unix:@name"} {
		for _, more := range []string{"", " --pair", " --session nosuch"} {
			a, out, errOut := newTestApp(t, "")
			err := a.runServe(context.Background(), strings.Fields("--addr "+addr+more))
			var usage *UsageError
			if !errors.As(err, &usage) || out.String()+errOut.String() != "" {
				t.Fatalf("--addr %s%s: %v and %q", addr, more, err, out.String()+errOut.String())
			}
			for _, want := range []string{addr, "KOLK_AUTH_TOKEN", "127.0.0.1"} {
				if !strings.Contains(usage.Msg, want) {
					t.Errorf("--addr %s%s: %q does not name %s", addr, more, usage.Msg, want)
				}
			}
			for _, refused := range []string{"--token", "--pair"} {
				if strings.Contains(usage.Msg, refused) {
					t.Errorf("--addr %s%s: %q names %s, which does not help", addr, more, usage.Msg, refused)
				}
			}
		}
	}
}

// An empty address is a variable that was not set. It is refused with a token too: who sets
// one still did not say where.
func TestServeRefusesAnEmptyAddress(t *testing.T) {
	t.Parallel()
	for _, token := range []string{"", "from-the-environment"} {
		for _, args := range [][]string{{"--addr="}, {"--addr", ""}, {"--new", "--pair", "--addr="}, {"--addr", "unix:"}, {"--addr", "tcp:"}} {
			setEnv(t, "KOLK_AUTH_TOKEN", token)
			a, out, errOut := newTestApp(t, "")
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			err := a.runServe(ctx, args)
			cancel()
			var usage *UsageError
			if !errors.As(err, &usage) || out.String()+errOut.String() != "" {
				t.Fatalf("kolk serve %q with the token %q: %v and %q", args, token, err, out.String()+errOut.String())
			}
			for _, want := range []string{"--addr", "127.0.0.1:4096"} {
				if !strings.Contains(usage.Msg, want) {
					t.Errorf("%q does not name %s", usage.Msg, want)
				}
			}
		}
	}
}

// It is not listened on with --stdio, so an empty one does no harm there.
func TestServeOverStdioNeedsNoAddress(t *testing.T) {
	t.Parallel()
	a, _, _ := newTestApp(t, "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var usage *UsageError
	if err := a.runServe(ctx, []string{"--new", "--stdio", "--addr="}); errors.As(err, &usage) {
		t.Errorf("%v", err)
	}
}

// Setting what the refusal names is enough. The address is one for examples, which no
// machine has, so that no test opens a port to the network: opening it is what fails.
func TestServeStartsOnAnOpenAddressWithTheToken(t *testing.T) {
	t.Parallel()
	setEnv(t, "KOLK_AUTH_TOKEN", "from-the-environment")
	a, out, _ := newTestApp(t, "")
	err := a.runServe(context.Background(), []string{"--new", "--addr", "192.0.2.5:4097"})
	var usage *UsageError
	if err == nil || errors.As(err, &usage) || !strings.Contains(err.Error(), "listen on 192.0.2.5:4097") {
		t.Fatalf("%v: %s", err, out)
	}
	if strings.Contains(out.String()+err.Error(), "from-the-environment") {
		t.Errorf("%v: %s", err, out)
	}
}

// A socket is a file of this machine, so it needs no token, and what is printed can be
// followed: a socket has no address that begins with http.
func TestServeStartsOnASocket(t *testing.T) {
	t.Parallel()
	a, out, _ := newTestApp(t, "")
	dir, err := os.MkdirTemp("", "kolk") // the name of a socket can be no longer than this
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if err := a.runServe(ctx, []string{"--new", "--pair", "--addr", "unix:" + dir + "/s"}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("%v: %s", err, out)
	}
	for _, want := range []string{"kolk serving on " + dir + "/s\n", "curl --unix-socket '" + dir + "/s' http://localhost/v1/health", "from elsewhere: ssh -L 4096:'" + dir + "/s' <host>", "POST http://127.0.0.1:4096/v1/pair ", "cannot open a socket"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q is not in: %s", want, out)
		}
	}
	for _, wrong := range []string{"http://" + dir, "http:///", "loopback"} {
		if strings.Contains(out.String(), wrong) {
			t.Errorf("%q is in: %s", wrong, out)
		}
	}
}

// The help says it before anybody runs into it.
func TestServeHelpSaysWhichAddressNeedsAToken(t *testing.T) {
	t.Parallel()
	a, out, _ := newTestApp(t, "")
	if err := a.runHelp(context.Background(), []string{"serve"}); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(out.String(), "\n") {
		for _, want := range []string{"KOLK_AUTH_TOKEN", "unix:<path>"} {
			if strings.HasPrefix(line, "  --addr") && !strings.Contains(line, want) {
				t.Errorf("%q does not name %s", line, want)
			}
		}
		if strings.HasPrefix(line, "  --token") && strings.Contains(line, "--pair") {
			t.Errorf("%q sends to --pair, which needs the token as well", line)
		}
	}
}
