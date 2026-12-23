package cli

import (
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/serve"
)

func TestPairingOnLoopbackSaysTheDeviceCannotReachIt(t *testing.T) {
	t.Parallel()
	advice := pairingAdvice(serve.Reachability{Kind: serve.ReachLoopback})

	// Telling someone to pair a phone against a port only this machine can
	// reach is an instruction that cannot be followed.
	if advice == "" {
		t.Fatal("no advice for pairing against a loopback bind")
	}
	lowered := strings.ToLower(advice)
	if !strings.Contains(lowered, "tunnel") && !strings.Contains(lowered, "reach") {
		t.Fatalf("advice = %q, want it to say how the device gets there", advice)
	}
}

func TestPairingOnAReachableBindNeedsNoAdvice(t *testing.T) {
	t.Parallel()
	for _, kind := range []serve.ReachKind{serve.ReachTailscale, serve.ReachNetwork} {
		if advice := pairingAdvice(serve.Reachability{Kind: kind}); advice != "" {
			t.Fatalf("kind %v got unnecessary advice: %q", kind, advice)
		}
	}
}

// The advice is for a person whose next command would be refused without the token.
func TestPairingAdviceNamesTheTokenThatAnotherAddressNeeds(t *testing.T) {
	t.Parallel()
	if advice := pairingAdvice(serve.Reachability{Kind: serve.ReachLoopback}); !strings.Contains(advice, "KOLK_AUTH_TOKEN") {
		t.Errorf("%q", advice)
	}
}

// A socket whose name is no file has no tunnel to send a person to.
func TestPairingOnASocketNamesATunnelOnlyWhenThereIsOne(t *testing.T) {
	t.Parallel()
	for _, tunnel := range []string{"", "ssh -L 4096:'/tmp/s' <host>"} {
		advice := pairingAdvice(serve.Reachability{Kind: serve.ReachSocket, Tunnel: tunnel})
		if !strings.Contains(advice, "KOLK_AUTH_TOKEN") || strings.Contains(advice, "tunnel above") != (tunnel != "") {
			t.Errorf("with the tunnel %q: %q", tunnel, advice)
		}
	}
}

// A server on every interface is bound to [::], which is no address for a phone.
func TestADeviceIsGivenAnAddressThatItCanOpen(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		bound string
		found []serve.Interface
		want  string
	}{
		{"127.0.0.1:4096", nil, "http://127.0.0.1:4096/v1/pair"},
		{"192.0.2.5:4096", nil, "http://192.0.2.5:4096/v1/pair"},
		{"[::]:4096", []serve.Interface{{Name: "en0", Addrs: []string{"192.0.2.5/24"}}}, "http://192.0.2.5:4096/v1/pair"},
		{"[::]:4096", []serve.Interface{{Name: "en0", Addrs: []string{"192.0.2.5/24"}}, {Name: "utun3", Addrs: []string{"100.64.0.7/32"}}}, "http://100.64.0.7:4096/v1/pair"},
		{"[::]:4096", nil, "http://<this machine>:4096/v1/pair"},
	} {
		if got := pairingURL(serve.Describe(c.bound, c.found), c.bound); got != c.want {
			t.Errorf("bound to %s with %v: %s, want %s", c.bound, c.found, got, c.want)
		}
	}
}
