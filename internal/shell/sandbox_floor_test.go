//go:build darwin || linux

package shell

import (
	"testing"
	"time"
)

// The 2026-10-28 suite-load incident, in miniature: O10.2's parallel pools
// put 112.8 ms on the p50 estimate while the same test alone measured 10.9 ms
// -- load the suite itself creates, not product cost. The budget now
// estimates from the sampled minimum of each class, which measures the cost
// in the runs' best window and is therefore immune to contention the runner
// is under. This pins that contract: inflated samples must not move the
// estimate, and the median the old estimate used must demonstrably collapse.
func TestFloorOverheadEstimateIgnoresLoadedRuns(t *testing.T) {
	t.Parallel()
	inMS := func(vals ...int) []time.Duration {
		var out []time.Duration
		for _, v := range vals {
			out = append(out, time.Duration(v)*time.Millisecond)
		}
		return out
	}
	bare := inMS(3, 4, 5, 8, 9, 12)        // quiet head, loaded tail
	boxed := inMS(12, 13, 14, 60, 80, 100) // same shape, loader tail
	quiet := 12*time.Millisecond - 3*time.Millisecond
	if got := floorOverhead(bare, boxed); got != quiet {
		t.Fatalf("floor estimate %.1f ms is not the quiet cost %.1f ms; loaded runs moved it", ms(got), ms(quiet))
	}
	if got := medianOf(boxed) - medianOf(bare); got <= 2*quiet {
		t.Fatalf("median estimate %.1f ms should collapse under the loaded tail; the floor must not", ms(got))
	}
}
