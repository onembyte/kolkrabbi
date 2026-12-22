package shell

import (
	"context"
	"strings"
	"testing"
)

// A caller that reads what a command prints gets all of it, and what the command
// says on the side stays out of it.
func TestStdoutIsWholeAndAlone(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	res, err := New().Run(context.Background(), Cmd{Command: "echo a warning >&2; head -c 3145728 /dev/zero | tr '\\0' x", Stdout: &out})
	if err != nil || !res.OK() {
		t.Fatalf("%+v, %v", res, err)
	}
	if out.Len() != 3<<20 || strings.Trim(out.String(), "x") != "" {
		t.Errorf("%d bytes of standard output, want %d", out.Len(), 3<<20)
	}
	if res.Output != "a warning\n" || res.Dropped != 0 {
		t.Errorf("output %q, dropped %d", res.Output, res.Dropped)
	}
}
