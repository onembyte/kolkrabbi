//go:build darwin || linux

package shell

import (
	"context"
	"sort"
	"testing"
	"time"
)

// The wrapper's own cost, measured against the same budget the binary's cold
// start is held to (scripts/check-budgets.sh: soft 20 ms, hard 30 ms). The
// sandbox adds one exec in front of every command -- sandbox-exec compiling a
// profile on darwin, kolk re-executing itself and installing a ruleset on
// linux -- and a cost that is felt on every `ls` is a cost the user pays for
// opting in. The number is logged so the budgets job carries it beside cold
// start; the test fails only past the hard line, so a slow runner earns a
// visible warning line, not a red gate on runner noise -- a shared macOS runner
// measured 30.1 ms on 2026-09-05 and turned main red, which is exactly the flake
// a budget must not be. So: the line always carries the number; the hard budget
// is enforced as an error by the budgets job, on a runner whose timing is
// trusted; and this test fails only at three times the hard line, which no
// runner noise reaches and any real regression (a forked wrapper, a profile
// that stopped compiling quickly) does. Over budget is a finding to record.
//
// The enforced number is the sampled minimum of each class, not the median:
// on 2026-10-28 the suite's own parallel pools (O10.2's converted packages
// running beside this one) put 112.8 ms on the p50 while this test alone
// measured 10.9 ms -- load the suite itself creates, not product cost -- and
// the minimum is the one number load cannot inflate. The medians ride along
// in the same line for diagnosis, so a loaded runner is still visible in the
// budgets log beside the stable floor.
func TestSandboxWrapperOverheadStaysUnderTheColdStartBudget(t *testing.T) {
	t.Parallel()
	if _, err := mechanism(); err != nil {
		t.Skipf("no sandbox mechanism here: %v", err)
	}
	const soft, hard = 20 * time.Millisecond, 30 * time.Millisecond
	root, temp := t.TempDir(), t.TempDir()
	policy := &Sandbox{Root: root, Temp: temp, Network: NetworkAllow}

	once := func(sb *Sandbox) time.Duration {
		start := time.Now()
		res, err := New().Run(context.Background(), Cmd{Command: "true", Dir: root, Timeout: 10 * time.Second, Sandbox: sb})
		if err != nil || !res.OK() {
			t.Fatalf("true did not run cleanly: %v %+v", err, res)
		}
		return time.Since(start)
	}
	once(policy) // warm the wrapper's first exec out of the sample
	// Interleave the two classes so both samples share the same load windows:
	// the floor difference then reflects the wrapper, not which phase caught
	// the suite's quiet moment.
	var bare, boxed []time.Duration
	for i := 0; i < 21; i++ {
		bare = append(bare, once(nil))
		boxed = append(boxed, once(policy))
	}
	overhead := floorOverhead(bare, boxed)
	// One line, greppable: check-budgets.sh lifts it into the budgets log.
	// The enforced number is the sampled minimum -- contention-immune since
	// 2026-10-28, when the suite's own parallel pools put 112.8 ms on the p50
	// while this test alone measured 10.9 ms -- and the medians ride along
	// for diagnosis.
	t.Logf("sandbox overhead min: %.1f ms (p50 bare %.1f ms, p50 sandboxed %.1f ms; soft %d ms, hard %d ms)",
		ms(overhead), ms(medianOf(bare)), ms(medianOf(boxed)), soft.Milliseconds(), hard.Milliseconds())
	if ceiling := 3 * hard; overhead > ceiling {
		t.Fatalf("sandbox overhead %.1f ms is past %d ms, three times the hard budget: not noise", ms(overhead), ceiling.Milliseconds())
	}
	switch {
	case overhead > hard:
		t.Logf("::warning::sandbox overhead %.1f ms is over the %d ms hard budget on this runner", ms(overhead), hard.Milliseconds())
	case overhead > soft:
		t.Logf("::warning::sandbox overhead %.1f ms is over the %d ms soft budget", ms(overhead), soft.Milliseconds())
	}
}

// floorOverhead estimates the wrapper's additive cost from the sampled
// minimum of each class: the best window either class got.
func floorOverhead(bare, boxed []time.Duration) time.Duration {
	return floorOf(boxed) - floorOf(bare)
}

// floorOf is the sampled minimum. A loaded runner inflates individual runs
// but cannot hide the floor, so the estimate holds the quiet-machine cost the
// user pays, not the suite's own contention.
func floorOf(runs []time.Duration) time.Duration {
	best := runs[0]
	for _, d := range runs[1:] {
		if d < best {
			best = d
		}
	}
	return best
}

// medianOf sorts a copy: the diagnostic half of the log line, kept so a
// loaded runner is still visible in the budgets log beside the stable floor.
func medianOf(runs []time.Duration) time.Duration {
	sorted := append([]time.Duration(nil), runs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	return sorted[len(sorted)/2]
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
