package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/local"
)

// What Ollama has is counted and listed from one question about the names. And when that is not
// answered, kolk says so: it does not say that there are no models.
func TestWhatOllamaHasIsToldFromItsNames(t *testing.T) {
	t.Parallel()
	const silent = "its list of models did not answer"
	for _, c := range []struct {
		name   string
		names  []string
		err    error
		disk   string
		doctor string
		pulled string
	}{
		{"three", []string{"c", "a", "b"}, nil, "from-the-disk", ", 3 model(s) ", "\nPULLED\n  a\n  b\n  c\n"},
		{"none", nil, nil, "from-the-disk", ", 0 model(s) ", "\nPULLED\n  nothing pulled yet"},
		{"no answer", nil, errors.New("ollama did not answer /api/tags"), "from-the-disk", ", " + silent + " ", "\nPULLED\n  Ollama's list of models did not answer; found on the disk:\n  from-the-disk\n"},
		{"no answer and nothing found", nil, errors.New("ollama did not answer /api/tags"), "", ", " + silent + " ", "\nPULLED\n  Ollama's list of models did not answer, and kolk finds none on the disk\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, out, _ := newTestApp(t, "")
			a.discoverHost = func(context.Context) local.Host {
				return local.Host{State: local.HostRunning, Addr: "127.0.0.1:11434", Version: "0.40.26"}
			}
			a.listHostModels = func(context.Context, string, string) ([]local.HostModel, error) {
				t.Error("each model was asked about")
				return nil, nil
			}
			a.listHostNames = func(_ context.Context, addr string) ([]string, error) {
				if addr != "127.0.0.1:11434" {
					t.Errorf("asked %s", addr)
				}
				return c.names, c.err
			}
			a.pulledNames = func() map[string]bool {
				if c.disk == "" {
					return nil
				}
				return map[string]bool{c.disk: true}
			}
			a.doctorLocalModels(context.Background())
			if !strings.Contains(out.String(), "running at 127.0.0.1:11434"+c.doctor) {
				t.Errorf("/doctor:\n%s", out)
			}
			out.Reset()
			if err := a.runLocalia(context.Background(), nil); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), c.pulled) {
				t.Errorf("/localia:\n%s", out)
			}
		})
	}
}

// The same for a server that was added by its address.
func TestAnEndpointThatDoesNotListIsNotCalledEmpty(t *testing.T) {
	t.Parallel()
	const silent, empty = "its list of models did not answer", "it lists no models yet"
	for _, unlisted := range []error{nil, errors.New("ollama did not answer /api/tags")} {
		t.Run(fmt.Sprint(unlisted), func(t *testing.T) {
			t.Parallel()
			a, out, _ := newTestApp(t, "")
			stubIdentify(a, map[string]local.Runtime{
				"192.168.1.50:11434": {Kind: local.KindOllama, Base: "http://192.168.1.50:11434/v1", Version: "0.40.26", Unlisted: unlisted},
			})
			want, not := empty, silent
			if unlisted != nil {
				want, not = silent, empty
			}
			for _, command := range [][]string{{"add", "shop", "192.168.1.50:11434"}, {"use", "shop"}} {
				out.Reset()
				if err := a.runLocalia(context.Background(), command); err != nil {
					t.Fatal(err)
				}
				if got := out.String(); !strings.Contains(got, want) || strings.Contains(got, not) || !strings.Contains(got, "`/localia use shop`") {
					t.Errorf("%v with %v:\n%s", command, unlisted, got)
				}
			}
			if saved := endpointsOf(t, a); len(saved) != 1 || saved[0] != (config.Endpoint{Name: "shop", Addr: "192.168.1.50:11434", Kind: local.KindOllama, Base: "http://192.168.1.50:11434/v1"}) {
				t.Errorf("saved %+v", saved)
			}
			out.Reset()
			a.doctorEndpoints(context.Background())
			if got := out.String(); strings.Contains(got, silent) != (unlisted != nil) || strings.Contains(got, "0 model(s)") != (unlisted == nil) {
				t.Errorf("/doctor with %v:\n%s", unlisted, got)
			}
		})
	}
}
