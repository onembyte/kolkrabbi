package cli

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/local"
	"github.com/onembyte/kolkrabbi/internal/tui"
)

func TestTUIStatusCarriesLiveLocalPlacementWarning(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, ag, _ := replFixture(t, "")
	ag.SetSessionModel("ollama/qwen2.5-coder:7b")
	a.probeHardware = func(context.Context, string) local.Hardware {
		return local.Hardware{SystemRAM: local.Capacity{Bytes: 32 << 30, Known: true}}
	}
	if got := a.tuiLocalStatus(ctx, ag, "ready", "~/project").LocalWarning; got == "" {
		t.Fatal("TUI status lost the local CPU warning")
	}
	if err := a.runConfig(ctx, []string{"set", "local.gpu_mode", "cpu"}); err != nil {
		t.Fatal(err)
	}
	if got := a.tuiLocalStatus(ctx, ag, "ready", "~/project").LocalWarning; got != "" {
		t.Fatalf("TUI status kept warning after the persisted CPU choice: %q", got)
	}
}

func TestLocalPlacementWarningFollowsTheChoiceAndActualMachine(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, _, _ := newTestApp(t, "")
	a.probeHardware = func(context.Context, string) local.Hardware { return fakeHardware() }
	a.discoverHost = func(context.Context) local.Host {
		return local.Host{State: local.HostInstalled, Binary: "/fixture/ollama"}
	}
	model := "ollama/qwen2.5-coder:7b"
	if got := a.localPlacementWarning(ctx, model); got != "" {
		t.Fatalf("a fitting GPU produced a warning: %q", got)
	}
	a.discoverHost = func(context.Context) local.Host {
		return local.Host{State: local.HostInstalled, Binary: "/fixture/ollama", UnservedVendor: "amd"}
	}
	if got := a.localPlacementWarning(ctx, model); !strings.Contains(got, "CPU") || !strings.Contains(got, "/config set local.gpu_mode cpu") {
		t.Fatalf("unusable GPU warning = %q", got)
	}
	for _, model := range []string{"remote/model", "ollama/gpt-oss:120b-cloud"} {
		if got := a.localPlacementWarning(ctx, model); got != "" {
			t.Errorf("remote model %s warned about the local CPU: %q", model, got)
		}
	}
	if err := a.runConfig(ctx, []string{"set", "local.gpu_mode", "cpu"}); err != nil {
		t.Fatal(err)
	}
	if got := a.localPlacementWarning(ctx, "ollama/qwen2.5-coder:7b"); got != "" {
		t.Fatalf("explicit CPU choice did not dismiss warning: %q", got)
	}
	d, err := a.locate()
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(d.ConfigFile())
	if err != nil || cfg.Local.GPUMode != "cpu" {
		t.Fatalf("CPU choice was not durable: %+v, %v", cfg, err)
	}
	if err := a.runConfig(ctx, []string{"set", "local.gpu_mode", "auto"}); err != nil {
		t.Fatal(err)
	}
	if got := a.localPlacementWarning(ctx, "ollama/qwen2.5-coder:7b"); got == "" {
		t.Fatal("switching back to auto did not restore the warning")
	}
	if err := a.runConfig(ctx, []string{"set", "local.gpu_mode", "gpu"}); err != nil {
		t.Fatal(err)
	}
	if got := a.localPlacementWarning(ctx, "ollama/qwen2.5-coder:7b"); got == "" {
		t.Fatal("a GPU setting dismissed the warning without an explicit CPU choice")
	}
}

func TestCanceledTurnDoesNotInventCPUPlacement(t *testing.T) {
	t.Parallel()
	a, _, _ := newTestApp(t, "")
	a.probeHardware = func(ctx context.Context, _ string) local.Hardware {
		if ctx.Err() != nil {
			return local.Hardware{}
		}
		return fakeHardware()
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := a.localPlacementWarning(ctx, "ollama/qwen2.5-coder:7b"); got != "" {
		t.Fatalf("canceling a turn fabricated CPU placement: %q", got)
	}
}

func TestWarningJudgesAutomaticPlacementEvenWithAnExplicitGPUIndex(t *testing.T) {
	t.Parallel()
	a, _, _ := newTestApp(t, "")
	a.probeHardware = func(context.Context, string) local.Hardware {
		return local.Hardware{
			Accelerators: []local.Accelerator{
				{Vendor: "nvidia", Name: "small", AvailableVRAM: local.Capacity{Bytes: 1 << 30, Known: true}},
				{Vendor: "nvidia", Name: "large", AvailableVRAM: local.Capacity{Bytes: 16 << 30, Known: true}},
			},
			SystemRAM: local.Capacity{Bytes: 32 << 30, Known: true},
		}
	}
	ctx := context.Background()
	if err := a.runConfig(ctx, []string{"set", "local.gpu_index", "0"}); err != nil {
		t.Fatal(err)
	}
	if err := a.runConfig(ctx, []string{"set", "local.gpu_mode", "gpu"}); err != nil {
		t.Fatal(err)
	}
	if got := a.localPlacementWarning(ctx, "ollama/qwen2.5-coder:7b"); got != "" {
		t.Fatalf("auto would fit on the second GPU, yet footer warns about CPU: %q", got)
	}
}

func TestAutomaticCPUWarningCoversNoGPUAndTooSmallGPU(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, cards := range [][]local.Accelerator{
		nil,
		{{Vendor: "nvidia", Name: "small", AvailableVRAM: local.Capacity{Bytes: 1 << 30, Known: true}}},
	} {
		a, _, _ := newTestApp(t, "")
		a.probeHardware = func(context.Context, string) local.Hardware {
			return local.Hardware{Accelerators: cards, SystemRAM: local.Capacity{Bytes: 32 << 30, Known: true}, DiskFree: local.Capacity{Bytes: 50 << 30, Known: true}}
		}
		if got := a.localPlacementWarning(ctx, "ollama/qwen2.5-coder:7b"); got == "" {
			t.Fatalf("auto placed local model on CPU with %d cards, but no persistent warning", len(cards))
		}
		got := a.localPlacementWarning(ctx, "ollama/custom:latest")
		if len(cards) == 0 && !strings.Contains(got, "CPU fallback") {
			t.Fatalf("unknown-size custom model with no GPU lacks definite CPU warning: %q", got)
		}
		if len(cards) > 0 && (!strings.Contains(got, "CPU possible") || !strings.Contains(got, "/config set local.gpu_mode cpu")) {
			t.Fatalf("unknown-size custom model with a usable GPU lacks uncertainty warning: %q", got)
		}
	}
}

func TestNarrowTUIShowsCPUInActualPlacementWarnings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		model string
		cards []local.Accelerator
	}{
		{name: "definite", model: "ollama/qwen2.5-coder:7b"},
		{name: "uncertain custom", model: "ollama/custom:latest", cards: []local.Accelerator{{Vendor: "nvidia", Name: "GPU", AvailableVRAM: local.Capacity{Bytes: 8 << 30, Known: true}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, _, _ := newTestApp(t, "")
			a.probeHardware = func(context.Context, string) local.Hardware {
				return local.Hardware{Accelerators: tc.cards}
			}
			warning := a.localPlacementWarning(context.Background(), tc.model)
			view := tui.New(tui.Status{Model: tc.model, LocalWarning: warning}).View(48, 4)
			lines := strings.Split(view, "\n")
			if !strings.Contains(lines[len(lines)-1], "CPU") {
				t.Fatalf("48-column footer hides CPU in %q:\n%s", warning, view)
			}
		})
	}
}

// The status line is drawn again after every command and every turn, so all of them would wait
// with it for a server that is starting, /exit too. It says what it said before the start.
func TestTheStatusLineDoesNotWaitForTheServer(t *testing.T) {
	t.Parallel()
	for name, known := range map[string]bool{"its state is known": true, "nobody has asked yet": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, ag, _ := replFixture(t, "")
			ag.SetSessionModel("ollama/qwen2.5-coder:7b")
			a.probeHardware = func(context.Context, string) local.Hardware {
				return local.Hardware{Accelerators: []local.Accelerator{{Vendor: "amd", Name: "card", AvailableVRAM: local.Capacity{Bytes: 24 << 30, Known: true}}}}
			}
			begun := make(chan struct{})
			begin := sync.OnceFunc(func() { close(begun) })
			a.localRuntime = &local.HostStarter{
				Discover: func(context.Context) local.Host {
					return local.Host{State: local.HostInstalled, Binary: "/opt/ollama", UnservedVendor: "amd"}
				},
				Port: func() (int, error) { return 43118, nil },
				Start: func(context.Context, string, []string, []string) (local.Process, error) {
					return fakeServeProcess{}, nil
				},
				Ready:       func(ctx context.Context, _ string) bool { begin(); <-ctx.Done(); return false },
				ReadyBudget: time.Hour,
			}
			before := ""
			if known {
				if before = a.tuiLocalStatus(context.Background(), ag, "ready", "~").LocalWarning; before == "" {
					t.Fatal("a card that Ollama cannot use is not told")
				}
			}
			ended := make(chan struct{})
			go func() { defer close(ended); _, _ = a.localRuntime.Ensure(context.Background()) }()
			<-begun
			during := make(chan string, 1)
			go func() { during <- a.tuiLocalStatus(context.Background(), ag, "ready", "~").LocalWarning }()
			select {
			case got := <-during:
				if got != before {
					t.Errorf("while it starts %q, before %q", got, before)
				}
			case <-time.After(5 * time.Second):
				t.Error("it waits for the server")
			}
			_ = a.localRuntime.Close()
			<-ended
		})
	}
}

// Whoever interrupts a question about the server is not told that there is none.
func TestAnInterruptedQuestionSaysNothingOfTheServer(t *testing.T) {
	t.Parallel()
	for name, ask := range map[string]func(*app, context.Context) error{
		"/localia":       func(a *app, ctx context.Context) error { return a.runLocalia(ctx, nil) },
		"/localia serve": func(a *app, ctx context.Context) error { return a.serveStateLine(ctx) },
	} {
		a, out, _ := newTestApp(t, "")
		held := make(chan struct{})
		begun := make(chan struct{})
		a.localRuntime = &local.HostStarter{Discover: func(context.Context) local.Host { close(begun); <-held; return local.Host{} }}
		go func() { a.localRuntime.Host(context.Background()) }()
		<-begun
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := ask(a, ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: %v", name, err)
		}
		if got := out.String(); strings.Contains(got, "not installed") || strings.Contains(got, "RUNTIME") {
			t.Errorf("%s said %q", name, got)
		}
		close(held)
	}
}
