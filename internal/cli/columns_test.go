package cli

import (
	"bytes"
	"testing"
	"text/tabwriter"
)

// The standard library's tables are what these replace, so they are what they are
// compared with.
func TestColumnsAreAsWideAsWhatIsInThem(t *testing.T) {
	t.Parallel()
	for name, rows := range map[string][][]string{
		"none":          nil,
		"one":           {{"a", "b"}},
		"of all widths": {{"ID", "LABEL", "SEEN"}, {"1", "a longer label", "now"}, {"12345", "é", "an hour ago"}, {"", "", ""}},
		"single":        {{"alone"}, {"also alone"}},
	} {
		var want, got bytes.Buffer
		w := tabwriter.NewWriter(&want, 0, 0, 2, ' ', 0)
		for _, row := range rows {
			for i, cell := range row {
				if i > 0 {
					_, _ = w.Write([]byte("\t"))
				}
				_, _ = w.Write([]byte(cell))
			}
			_, _ = w.Write([]byte("\n"))
		}
		if err := w.Flush(); err != nil {
			t.Fatal(err)
		}
		if err := writeColumns(&got, rows); err != nil {
			t.Fatal(err)
		}
		if got.String() != want.String() {
			t.Errorf("%s:\n%q, want\n%q", name, got.String(), want.String())
		}
	}
}
