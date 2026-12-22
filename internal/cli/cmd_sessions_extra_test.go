package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/continuity"
	"github.com/onembyte/kolkrabbi/internal/paths"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/session"
)

func seedSessions(t *testing.T) (paths.Dirs, *session.Session) {
	t.Helper()
	dirs := isolateConnectorState(t)
	if err := dirs.EnsureData(); err != nil {
		t.Fatal(err)
	}
	first := session.New(dirs.Sessions(), "vendor/model")
	first.Title = "add the parser"
	first.SetMessages([]provider.Message{
		{Role: "user", Content: "write a tokenizer for the config format"},
		{Role: "assistant", Content: "done, see internal/config/token.go"},
	})
	if err := first.Save(); err != nil {
		t.Fatal(err)
	}
	second := session.New(dirs.Sessions(), "vendor/model")
	second.Title = "fix the flaky test"
	second.SetMessages([]provider.Message{{Role: "user", Content: "why does the deploy hang"}})
	if err := second.Save(); err != nil {
		t.Fatal(err)
	}
	return dirs, first
}

func TestSessionsSearchMatchesTitleAndContent(t *testing.T) {
	t.Parallel()
	seedSessions(t)
	a, out, errOut := newTestApp(t, "")

	if code := a.main(context.Background(), []string{"sessions", "search", "tokenizer"}); code != ExitOK {
		t.Fatalf("search exit = %d, stderr = %q", code, errOut.String())
	}
	got := out.String()
	if !strings.Contains(got, "add the parser") {
		t.Fatalf("search output = %q, want the session whose message matched", got)
	}
	if strings.Contains(got, "fix the flaky test") {
		t.Fatalf("search output = %q, want only matches", got)
	}
}

func TestSessionsSearchIsCaseInsensitiveAndSaysWhenNothingMatches(t *testing.T) {
	t.Parallel()
	seedSessions(t)
	a, out, _ := newTestApp(t, "")
	if code := a.main(context.Background(), []string{"sessions", "search", "FLAKY"}); code != ExitOK {
		t.Fatal("search must succeed")
	}
	if !strings.Contains(out.String(), "fix the flaky test") {
		t.Fatalf("output = %q, want a case-insensitive match", out.String())
	}

	a, out, _ = newTestApp(t, "")
	if code := a.main(context.Background(), []string{"sessions", "search", "nothing-like-this"}); code != ExitOK {
		t.Fatal("a search with no matches is not a failure")
	}
	if !strings.Contains(out.String(), "no session matches") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestSessionsRenameReplacesTheTitle(t *testing.T) {
	t.Parallel()
	dirs, first := seedSessions(t)
	a, out, errOut := newTestApp(t, "")

	if code := a.main(context.Background(), []string{"sessions", "rename", first.ID, "config", "parser"}); code != ExitOK {
		t.Fatalf("rename exit = %d, stderr = %q", code, errOut.String())
	}
	reloaded, err := session.Load(dirs.Sessions(), first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Title != "config parser" {
		t.Fatalf("title = %q", reloaded.Title)
	}
	if !strings.Contains(out.String(), "config parser") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestSessionsForkLeavesTheOriginalUntouched(t *testing.T) {
	t.Parallel()
	dirs, first := seedSessions(t)
	a, out, errOut := newTestApp(t, "")

	if code := a.main(context.Background(), []string{"sessions", "fork", first.ID}); code != ExitOK {
		t.Fatalf("fork exit = %d, stderr = %q", code, errOut.String())
	}

	original, err := session.Load(dirs.Sessions(), first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if original.Title != "add the parser" || len(original.GetMessages()) != 2 {
		t.Fatalf("the original changed: %+v", original)
	}

	all, err := session.List(dirs.Sessions())
	if err != nil {
		t.Fatal(err)
	}
	var fork session.Meta
	for _, candidate := range all {
		if candidate.ID != first.ID && strings.Contains(candidate.Title, "fork") {
			fork = candidate
		}
	}
	if fork.ID == "" {
		t.Fatalf("no fork was created among %d sessions", len(all))
	}
	if fork.MessageCount != 2 {
		t.Fatalf("fork carries %d messages, want the original's history", fork.MessageCount)
	}
	if !strings.Contains(out.String(), fork.ID) {
		t.Fatalf("output = %q, want the new id so it can be resumed", out.String())
	}
}

func TestSessionsExportRendersAReadableTranscript(t *testing.T) {
	t.Parallel()
	_, first := seedSessions(t)
	a, out, errOut := newTestApp(t, "")

	if code := a.main(context.Background(), []string{"sessions", "export", first.ID}); code != ExitOK {
		t.Fatalf("export exit = %d, stderr = %q", code, errOut.String())
	}
	got := out.String()
	for _, want := range []string{"# add the parser", "write a tokenizer", "internal/config/token.go"} {
		if !strings.Contains(got, want) {
			t.Fatalf("export = %q, want %q", got, want)
		}
	}
}

func TestSessionsExportJSONIsTheStoredRecord(t *testing.T) {
	t.Parallel()
	_, first := seedSessions(t)
	a, out, _ := newTestApp(t, "")

	if code := a.main(context.Background(), []string{"sessions", "export", first.ID, "--json"}); code != ExitOK {
		t.Fatal("export --json must succeed")
	}
	if !strings.HasPrefix(strings.TrimSpace(out.String()), "{") {
		t.Fatalf("export = %q, want json", out.String())
	}
	if !strings.Contains(out.String(), `"messages"`) {
		t.Fatalf("export = %q", out.String())
	}
}

func TestSessionsJSONExportIncludesArchivedAgentHistory(t *testing.T) {
	t.Parallel()
	_, first := seedSessions(t)
	first.SetRunState(&continuity.Run{ID: "earlier", Phase: "done", Tasks: []continuity.Task{{Result: "saved child result"}}})
	first.SetRunState(&continuity.Run{ID: "latest", Phase: "done"})
	if err := first.Save(); err != nil {
		t.Fatal(err)
	}
	a, out, _ := newTestApp(t, "")
	if code := a.main(context.Background(), []string{"sessions", "export", first.ID, "--json"}); code != ExitOK {
		t.Fatal("export failed")
	}
	var exported struct {
		Executions []continuity.Run `json:"executions"`
	}
	if err := json.Unmarshal(out.Bytes(), &exported); err != nil {
		t.Fatal(err)
	}
	if len(exported.Executions) != 2 || exported.Executions[0].Tasks[0].Result != "saved child result" {
		t.Fatalf("export lost archived child history: %+v", exported)
	}
}

func TestSessionsForkAndExportRetainMainAndChildCompactions(t *testing.T) {
	t.Parallel()
	dirs, source := seedSessions(t)
	mainPath, err := source.ArchiveMessages([]provider.Message{{Role: "user", Content: "original main goal"}})
	if err != nil {
		t.Fatal(err)
	}
	childPath, err := source.ArchiveMessages([]provider.Message{{Role: "tool", Content: "full child evidence"}})
	if err != nil {
		t.Fatal(err)
	}
	source.SetRunState(&continuity.Run{ID: "request", Phase: "tasks", Tasks: []continuity.Task{{Title: "child", Archives: []string{childPath}}}})
	if err := source.Save(); err != nil {
		t.Fatal(err)
	}
	a, out, _ := newTestApp(t, "")
	if err := a.forkSession(dirs.Sessions(), source.ID); err != nil {
		t.Fatal(err)
	}
	all, _ := session.List(dirs.Sessions())
	var forkID string
	for _, item := range all {
		if strings.Contains(item.Title, "(fork)") {
			forkID = item.ID
		}
	}
	if forkID == "" {
		t.Fatal("fork missing")
	}
	// Deleting the source must not remove the fork's historical evidence.
	if err := session.Delete(dirs.Sessions(), source.ID); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := a.exportSession(dirs.Sessions(), forkID, true); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"original main goal", "full child evidence", `"phase": "stopped"`} {
		if !strings.Contains(out.String(), expected) {
			t.Fatalf("fork export lost %q", expected)
		}
	}
	if strings.Contains(out.String(), childPath) || strings.Contains(out.String(), mainPath) {
		t.Fatal("fork retains archive ownership in deleted source")
	}
}

func TestSessionsSubcommandsRejectAnUnknownID(t *testing.T) {
	t.Parallel()
	seedSessions(t)
	for _, args := range [][]string{
		{"sessions", "rename", "no-such-session", "title"},
		{"sessions", "fork", "no-such-session"},
		{"sessions", "export", "no-such-session"},
	} {
		a, _, errOut := newTestApp(t, "")
		if code := a.main(context.Background(), args); code == ExitOK {
			t.Fatalf("%v succeeded against a session that does not exist", args)
		}
		if errOut.Len() == 0 {
			t.Fatalf("%v failed silently", args)
		}
	}
}

func TestResumePrefersASessionFromThisDirectory(t *testing.T) {
	dirs := isolateConnectorState(t)
	if err := dirs.EnsureData(); err != nil {
		t.Fatal(err)
	}
	here := t.TempDir()

	mine := session.New(dirs.Sessions(), "vendor/model")
	mine.CWD = here
	mine.Title = "this project"
	if err := mine.Save(); err != nil {
		t.Fatal(err)
	}
	newer := session.New(dirs.Sessions(), "vendor/model")
	newer.CWD = t.TempDir()
	newer.Title = "another project"
	if err := newer.Save(); err != nil {
		t.Fatal(err)
	}

	t.Chdir(here)
	a, _, _ := newTestApp(t, "")
	resumed, err := a.resolveSession(&options{resume: true})
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Title != "this project" {
		t.Fatalf("resumed %q, want the session started here", resumed.Title)
	}
}

func TestResumeSaysWhenItReachesIntoAnotherProject(t *testing.T) {
	dirs := isolateConnectorState(t)
	if err := dirs.EnsureData(); err != nil {
		t.Fatal(err)
	}
	elsewhere := t.TempDir()
	only := session.New(dirs.Sessions(), "vendor/model")
	only.CWD = elsewhere
	only.Title = "another project"
	if err := only.Save(); err != nil {
		t.Fatal(err)
	}

	t.Chdir(t.TempDir())
	a, out, _ := newTestApp(t, "")
	if _, err := a.resolveSession(&options{resume: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), elsewhere) {
		t.Fatalf("output = %q, want the other project named", out.String())
	}
}

func TestStatsSaysWhenItsTotalsAreIncomplete(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	if err := dirs.EnsureData(); err != nil {
		t.Fatal(err)
	}
	body := `{"kind":"call","turn":"t1","model":"vendor/model","prompt_tokens":10,"cost":0.5}` + "\n" +
		"{not json\n"
	if err := os.WriteFile(dirs.StatsFile(), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	a, out, _ := newTestApp(t, "")

	if code := runRetiredVerb(t, a, "stats"); code != ExitOK {
		t.Fatal("a damaged line must not stop stats from reporting what it can")
	}
	got := out.String()
	if !strings.Contains(got, "vendor/model") {
		t.Fatalf("output = %q, want the readable record counted", got)
	}
	if !strings.Contains(got, "incomplete") {
		t.Fatalf("output = %q, want the totals declared incomplete", got)
	}
}

func TestStatsIsSilentWhenNothingWasSkipped(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	if err := dirs.EnsureData(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dirs.StatsFile(),
		[]byte(`{"kind":"call","turn":"t1","model":"vendor/model","prompt_tokens":10,"cost":0.5}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a, out, _ := newTestApp(t, "")

	if code := runRetiredVerb(t, a, "stats"); code != ExitOK {
		t.Fatal("stats must succeed")
	}
	if strings.Contains(out.String(), "incomplete") {
		t.Fatalf("output = %q, want no warning when nothing was lost", out.String())
	}
}

// `kolk sessions` answers "which conversation here do I want to open", so it
// lists this folder's sessions — started here or anywhere beneath — and says
// how many it left out rather than hiding them.
func TestSessionsListsThisFoldersSessions(t *testing.T) {
	a, out, _ := newTestApp(t, "")
	d, err := a.resolve()
	if err != nil {
		t.Fatal(err)
	}
	dir := d.Sessions()

	here := t.TempDir()
	nested := filepath.Join(here, "internal", "cli")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	elsewhere := t.TempDir()
	for _, tc := range []struct{ title, cwd string }{
		{"in this folder", here},
		{"in a subfolder", nested},
		{"somewhere else", elsewhere},
		{"before cwd was recorded", ""},
	} {
		sess := session.New(dir, "test/model")
		sess.CWD = tc.cwd
		sess.Title = tc.title
		if err := sess.Save(); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(here)

	if err := a.runSessions(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"in this folder", "in a subfolder"} {
		if !strings.Contains(got, want) {
			t.Fatalf("listing omitted %q:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"somewhere else", "before cwd was recorded"} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("listing showed %q from outside this folder:\n%s", unwanted, got)
		}
	}
	if !strings.Contains(got, "2 sessions started in other folders") || !strings.Contains(got, "--all") {
		t.Fatalf("listing did not account for what it left out:\n%s", got)
	}

	// --all is the way back to the machine-wide list.
	out.Reset()
	if err := a.runSessions(context.Background(), []string{"--all"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"in this folder", "somewhere else", "before cwd was recorded"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("--all omitted %q:\n%s", want, out.String())
		}
	}

	// A neighbouring folder is not this one: /repo must not match /repo-two.
	sibling := here + "-two"
	if err := os.MkdirAll(sibling, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(sibling)
	out.Reset()
	if err := a.runSessions(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "in this folder") {
		t.Fatalf("a folder with a shared prefix matched:\n%s", out.String())
	}
}
