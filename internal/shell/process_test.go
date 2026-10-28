package shell

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestStartManagedProcessUsesExplicitEnvironmentAndCloses(t *testing.T) {
	t.Parallel()
	process, err := StartManagedProcess(context.Background(), "echo", []string{"kolk-local-runtime"}, []string{"KOLK_TEST_VAR=managed"})
	if err != nil {
		t.Fatal(err)
	}
	if err := process.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := process.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

func TestStartManagedProcessLoggedStreamsCombinedOutput(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var output strings.Builder
	process, err := StartManagedProcessLogged(context.Background(), "sh",
		[]string{"-c", "printf 'serving on 127.0.0.1\\n'; printf 'a diagnostic line\\n' 1>&2"},
		[]string{"KOLK_TEST_VAR=managed"}, writerFunc(func(p []byte) (int, error) {
			mu.Lock()
			defer mu.Unlock()
			return output.Write(p)
		}))
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		got := output.String()
		mu.Unlock()
		if strings.Contains(got, "serving on 127.0.0.1") && strings.Contains(got, "a diagnostic line") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("captured output = %q", got)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := process.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := process.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

type writerFunc func(p []byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }
