package tui

import (
	"slices"
	"strings"
	"testing"
)

// The picker of models draws every menu, and a filter that found nothing in one of
// those said that no models match. Nothing said how to get out either, and Enter does
// nothing there.
func TestAFilterThatFindsNothingSaysWhatWasSearchedAndHowToGoOn(t *testing.T) {
	t.Parallel()
	menu := func(title string) func(*Controller) {
		return func(c *Controller) {
			c.RequestModelPicker([]ModelPickEntry{{ID: "last", Name: "undo the last turn", Command: "/undo last", PickerTitle: title}})
		}
	}
	for name, tc := range map[string]struct {
		open  func(*Controller)
		lines func(*Controller, int) []string
		what  string
	}{
		"models": {func(c *Controller) { c.RequestModelPicker([]ModelPickEntry{{ID: "vendor/mock", Name: "metered"}}) },
			(*Controller).modelPickerLines, "models"},
		"a menu":       {menu("undo"), (*Controller).modelPickerLines, "choices"},
		"the commands": {menu("commands"), (*Controller).modelPickerLines, "choices"},
		"settings": {func(c *Controller) { c.RequestConfigPicker([]SettingSpec{{Key: "theme", Summary: "the colors"}}) },
			(*Controller).configPickerLines, "settings"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := NewController(Status{}, defaultDraftSize)
			tc.open(c)
			want := "no " + tc.what + " match this filter. Esc clears it; Esc again closes the list."
			if lines := tc.lines(c, 80); slices.Contains(lines, want) {
				t.Errorf("said before anything was typed: %q", lines)
			}
			c.HandleKey(Key{Kind: KeyText, Text: "zzz"})
			if lines := tc.lines(c, 80); !slices.Contains(lines, want) {
				t.Errorf("%q\nwant a line %q", lines, want)
			}
			// What it says has to be so.
			c.HandleKey(Key{Kind: KeyEnter})
			c.HandleKey(Key{Kind: KeyEscape})
			if lines := strings.Join(tc.lines(c, 80), "\n"); strings.Contains(lines, "match this filter") || !strings.Contains(lines, "> ") {
				t.Errorf("after one Esc: %q", lines)
			}
			c.HandleKey(Key{Kind: KeyEscape})
			if c.ModelPicker() != nil || c.ConfigPicker() != nil {
				t.Error("the list is open after two")
			}
		})
	}
}
