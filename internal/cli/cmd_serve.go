package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/onembyte/kolkrabbi/internal/bus"
	"github.com/onembyte/kolkrabbi/internal/dash"
	"github.com/onembyte/kolkrabbi/internal/devices"
	"github.com/onembyte/kolkrabbi/internal/serve"
)

// serveOptions are what one `kolk serve` takes from its command line.
type serveOptions struct {
	addr, token, session     string
	stdio, pair, fresh, help bool
}

const serveAddr = "127.0.0.1:4096"

// serveFlags is the table of its options. Each has its own name as the short form too,
// because `kolk serve -addr` worked from the start.
func serveFlags(o *serveOptions) []flagDef {
	return []flagDef{
		{long: "addr", short: "addr", arg: "<addr>", summary: "address to listen on (default " + serveAddr + "), or unix:<path> for a socket; one that other machines can reach needs KOLK_AUTH_TOKEN",
			set: func(_ *options, v string) { o.addr = v }},
		{long: "pair", short: "pair", summary: "open a two-minute window for a new device to pair",
			set: func(*options, string) { o.pair = true }},
		{long: "stdio", short: "stdio", summary: "run as stdio event stream instead of HTTP server",
			set: func(*options, string) { o.stdio = true }},
		{long: "session", short: "session", arg: "<id>", summary: "serve this saved session instead of asking",
			set: func(_ *options, v string) { o.session = v }},
		{long: "new", short: "new", summary: "serve a new session without asking",
			set: func(*options, string) { o.fresh = true }},
		// Refused when set: see runServe. It stays a flag so that the refusal, not
		// "unknown flag", is what an old script sees.
		{long: "token", short: "token", arg: "<token>", summary: "refused; set KOLK_AUTH_TOKEN instead",
			set: func(_ *options, v string) { o.token = v }},
		{long: "help", short: "h", summary: "show this",
			set: func(*options, string) { o.help = true }},
	}
}

func parseServe(args []string) (serveOptions, error) {
	o := serveOptions{addr: serveAddr}
	var words options
	if err := readFlags(serveFlags(&o), &words, "kolk help serve", args); err != nil {
		return o, err
	}
	return o, refuseExtra("kolk serve", lookupCommand("serve").args, words.rest, 0)
}

func (a *app) runServe(ctx context.Context, args []string) error {
	o, err := parseServe(args)
	if err != nil {
		return err
	}
	if o.help {
		return a.runHelp(ctx, []string{"serve"})
	}
	// A bearer token on the command line is in `ps` for every user on the
	// machine and in the shell's history afterwards (V34.1d.4a). The two ways
	// that do not leak already exist, so the flag form is refused, not merely
	// discouraged. The value is not repeated back.
	if o.token != "" {
		return usagef("kolk serve refuses --token: a bearer token on the command line sits in `ps` and in shell history. " +
			"Set KOLK_AUTH_TOKEN in the environment instead. A device that you pair with --pair gets a token of its own and never sees that one")
	}
	// A variable that was not set, most likely.
	if serve.NoAddress(o.addr) && !o.stdio {
		return usagef("kolk serve --addr %q names no address: name one, such as %s, or leave out --addr", o.addr, serveAddr)
	}
	token := a.env("KOLK_AUTH_TOKEN")
	// Said before a question is asked or a port is opened. Pairing is no way out: a device
	// gets its token from a server that is running.
	if token == "" && !o.stdio && serve.NeedsToken(o.addr) {
		return usagef("kolk serve needs a token for %s: without one it only listens on this machine's own address, such as 127.0.0.1. "+
			"Set KOLK_AUTH_TOKEN to a secret of your own, or leave out --addr", o.addr)
	}

	// Which conversation the server hosts is asked before anything binds: a
	// listener opened first would have to be closed again on a refused answer.
	dirs, err := a.resolve()
	if err != nil {
		return err
	}
	sessionID, err := a.pickServedSession(dirs.Sessions(), o.session, o.fresh)
	if err != nil {
		return err
	}
	// A served session keeps its journal in memory: no SpillPath here, so the
	// policy has nothing to flush and is stated only so a spill file added later
	// inherits the deliberate choice rather than a per-token fsync.
	b, err := bus.New(sessionID, bus.Options{SyncPolicy: bus.SyncOnTurnBoundary})
	if err != nil {
		return fmt.Errorf("initializing event bus: %w", err)
	}
	defer func() { _ = b.Close() }()

	if o.stdio {
		return serve.ServeStdio(ctx, os.Stdin, a.stdout, b)
	}

	deviceFile := dirs.DevicesFile()
	deviceStore, err := devices.Load(deviceFile)
	if err != nil {
		return fmt.Errorf("reading paired devices: %w", err)
	}
	pairing := &devices.Pairing{}

	// Built before the socket is opened, so what it refuses is never bound.
	srv, err := serve.New(serve.Options{
		// Every session on the machine, for the paired client's sessions page.
		Sessions: func(ctx context.Context) ([]dash.SessionCard, []dash.SharedCheckout) {
			return a.sessionCards(ctx, dirs.Data)
		},
		Bus:        b,
		Token:      token,
		Addr:       o.addr,
		Devices:    deviceStore,
		Pairing:    pairing,
		DeviceFile: deviceFile,
	})
	if err != nil {
		return fmt.Errorf("starting server: %w", err)
	}

	l, err := serve.Listen(o.addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", o.addr, err)
	}
	defer func() { _ = l.Close() }()

	fmt.Fprintf(a.stdout, "kolk serving on %s\n", l.Addr())
	reach := a.printReachability(l.Addr())
	if o.pair {
		code, expires, err := pairing.Arm()
		if err != nil {
			return fmt.Errorf("opening pairing: %w", err)
		}
		fmt.Fprintf(a.stdout, "pairing code %s — valid until %s, one device, five attempts\n",
			code, expires.Format("15:04:05"))
		fmt.Fprintf(a.stdout, "on the device: POST %s {\"code\":\"%s\",\"label\":\"...\"}\n",
			pairingURL(reach, l.Addr().String()), code)
		if advice := pairingAdvice(reach); advice != "" {
			fmt.Fprintf(a.stdout, "\033[2m%s\033[0m\n", advice)
		}
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(l)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		return ctx.Err()
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

// printReachability says how the server can be reached, and by whom.
//
// The common failure with a bound port is not insecurity but confusion:
// someone binds every interface, sets a token, and still cannot work out which
// URL to open on their phone. Saying it once, at startup, costs nothing.
func (a *app) printReachability(bound net.Addr) serve.Reachability {
	reach := serve.DescribeBound(bound, serve.LocalInterfaces())
	for i, url := range reach.URLs {
		marker := "  "
		if i == 0 && reach.Kind == serve.ReachTailscale {
			marker = "→ "
		}
		fmt.Fprintf(a.stdout, "%s%s\n", marker, url)
	}
	if reach.Note != "" {
		fmt.Fprintf(a.stdout, "\033[2m%s\033[0m\n", reach.Note)
	}
	if reach.Tunnel != "" {
		fmt.Fprintf(a.stdout, "\033[2mfrom elsewhere: %s\033[0m\n", reach.Tunnel)
	}
	return reach
}

// pairingAdvice warns when pairing has been armed on a port the device being
// paired cannot actually reach.
//
// "Pair your phone" against a loopback bind is an instruction nobody can
// follow, and the failure looks like a broken pairing code rather than a
// binding choice.
func pairingAdvice(reach serve.Reachability) string {
	switch reach.Kind {
	case serve.ReachSocket:
		again := "set KOLK_AUTH_TOKEN and run this again with --addr on an address that the device can open"
		if reach.Tunnel != "" {
			again = "start the tunnel above on the device, or " + again
		}
		return "a device cannot open a socket: " + again
	case serve.ReachLoopback:
	default:
		return ""
	}
	return "this port is loopback-only, so the device must reach it through the tunnel above (or set KOLK_AUTH_TOKEN and re-run with --addr on an address that it can open)"
}

// pairingURL is where a device sends the pairing code. A server on every interface is
// bound to [::], which no device can open, so it is the first address that reaches it, and
// a socket has none but at the end of a tunnel.
func pairingURL(reach serve.Reachability, bound string) string {
	if reach.Kind == serve.ReachSocket {
		return serve.TunnelURL + "/v1/pair"
	}
	if len(reach.URLs) > 0 {
		return reach.URLs[0] + "/v1/pair"
	}
	return "http://<this machine>" + bound[strings.LastIndex(bound, ":"):] + "/v1/pair"
}
