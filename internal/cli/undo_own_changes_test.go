package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// onDisk is what each named file of the project holds, "" for one that is not there.
func onDisk(t *testing.T, project string, want map[string]string) {
	t.Helper()
	for name, body := range want {
		got, err := os.ReadFile(filepath.Join(project, name))
		if string(got) != body || (body == "") != os.IsNotExist(err) {
			t.Errorf("%s = %q (%v), want %q", name, got, err, body)
		}
	}
}

func TestUndoAndRewindSayWhatTheyLeft(t *testing.T) {
	t.Parallel()
	const left = "what the turn did is out of these, and what was changed after it is still there:\n  parted.txt\n" +
		"left as they are, with what the turn did to them still in them:\n  both.txt: changed after the turn, in the same place\n"
	for line, want := range map[string]string{
		"/undo":       "undid the last turn: 2 messages, 1 file(s) restored:\n  kept.txt\n" + left,
		"/rewind":     "restored:\n  kept.txt\n" + left,
		"/undo all":   "undid the last turn: 2 messages, 4 file(s) restored:\n  both.txt\n  gone.txt\n  kept.txt\n  parted.txt\n",
		"/rewind all": "restored:\n  both.txt\n  gone.txt\n  kept.txt\n  parted.txt\n",
	} {
		t.Run(line, func(t *testing.T) {
			t.Parallel()
			run, store, project, ag := repositoryAgent(t)
			ag.Sess.SetMessages([]provider.Message{{Role: "user", Content: "change them"}, {Role: "assistant", Content: "done"}})
			put(t, project, "both.txt", "one\n")
			put(t, project, "parted.txt", "1\n2\n3\n")
			store.BeginTurn(context.Background())
			kolkEdits(t, store, project, "kept.txt", "by kolk\n")
			put(t, project, "both.txt", "by a command\n")
			put(t, project, "parted.txt", "by a command\n2\n3\n")
			store.EndTurn(context.Background())
			put(t, project, "parted.txt", "by a command\n2\nMINE\n")
			put(t, project, "both.txt", "by a command\nMINE\n")
			put(t, project, "gone.txt", "MINE\n")

			stdout, stderr, _ := run(line)
			if !strings.HasPrefix(stdout, want) || stderr != "" {
				t.Errorf("%s = %q\nwant %q\nstderr %q", line, stdout, want, stderr)
			}
			if note := "files only"; strings.Contains(stdout, note) != strings.HasPrefix(line, "/rewind") {
				t.Errorf("%s = %q: the note about the conversation belongs to /rewind", line, stdout)
			}
			if strings.HasSuffix(line, " all") {
				onDisk(t, project, map[string]string{"kept.txt": "one\n", "both.txt": "one\n", "gone.txt": "last words\n", "parted.txt": "1\n2\n3\n"})
			} else {
				onDisk(t, project, map[string]string{"kept.txt": "one\n", "both.txt": "by a command\nMINE\n", "gone.txt": "MINE\n", "parted.txt": "1\n2\nMINE\n"})
			}
		})
	}
}

// When every file changed again there is nothing to restore, and still something
// to say.
func TestUndoThatRestoresNothingSaysWhatItLeft(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]string{
		"/undo":   "undid the last turn: 0 messages, no files restored.\nleft as they are, with what the turn did to them still in them:\n  kept.txt: changed after the turn, in the same place\n",
		"/rewind": "left as they are, with what the turn did to them still in them:\n  kept.txt: changed after the turn, in the same place\n",
	} {
		run, store, project, _ := repositoryAgent(t)
		store.BeginTurn(context.Background())
		kolkEdits(t, store, project, "kept.txt", "by kolk\n")
		store.EndTurn(context.Background())
		put(t, project, "kept.txt", "MINE\n")
		if stdout, stderr, _ := run(line); !strings.HasPrefix(stdout, want) || stderr != "" {
			t.Errorf("%s = %q, want %q; stderr %q", line, stdout, want, stderr)
		}
		onDisk(t, project, map[string]string{"kept.txt": "MINE\n"})
	}
}

// A turn can be out of the project with no file as it was.
func TestUndoThatOnlyTakesFilesApartSaysSo(t *testing.T) {
	t.Parallel()
	const parted = "what the turn did is out of these, and what was changed after it is still there:\n  parted.txt\n"
	for line, want := range map[string]string{"/undo": "undid the last turn: 0 messages.\n" + parted, "/rewind": parted} {
		run, store, project, _ := repositoryAgent(t)
		put(t, project, "parted.txt", "1\n2\n3\n")
		store.BeginTurn(context.Background())
		put(t, project, "parted.txt", "by a command\n2\n3\n")
		store.EndTurn(context.Background())
		put(t, project, "parted.txt", "by a command\n2\nMINE\n")
		stdout, stderr, _ := run(line)
		if !strings.HasPrefix(stdout, want) || strings.Contains(stdout, "left as") || stderr != "" {
			t.Errorf("%s = %q, want %q; stderr %q", line, stdout, want, stderr)
		}
		onDisk(t, project, map[string]string{"parted.txt": "1\n2\nMINE\n"})
	}
}

func twoTurns() []provider.Message {
	return []provider.Message{
		{Role: "user", Content: "first"}, {Role: "assistant", Content: "done"},
		{Role: "user", Content: "second"}, {Role: "assistant", Content: "done"},
	}
}

func lastSaid(ag *engine.Agent) string {
	messages := ag.Sess.GetMessages()
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			return messages[i].Content
		}
	}
	return ""
}

// The way on that an undo names after it left files is for those files, and not
// for the turn before.
func TestUndoAllFinishesTheUndoBeforeIt(t *testing.T) {
	t.Parallel()
	run, store, project, ag := repositoryAgent(t)
	ag.Sess.SetMessages(twoTurns())
	for _, name := range []string{"early.txt", "kept.txt"} {
		store.BeginTurn(context.Background())
		kolkEdits(t, store, project, name, "by kolk\n")
		store.EndTurn(context.Background())
	}
	put(t, project, "kept.txt", "MINE\n")
	for _, step := range []struct{ line, want, said, kept string }{
		{"/undo", "undid the last turn: 2 messages, no files restored.\nleft as they are, with what the turn did to them still in them:\n" +
			"  kept.txt: changed after the turn, in the same place\n" +
			"\033[2mnote: `/undo all` puts everything back to where the turn began, your own changes too.\033[0m\n", "first", "MINE\n"},
		{"/undo all", "put back what the last undo left, 1 file(s) restored:\n  kept.txt\n", "first", "one\n"},
	} {
		if stdout, stderr, _ := run(step.line); stdout != step.want || stderr != "" {
			t.Errorf("%s = %q, want %q; stderr %q", step.line, stdout, step.want, stderr)
		}
		if said := lastSaid(ag); said != step.said {
			t.Errorf("after %s the conversation ends with %q, want %q", step.line, said, step.said)
		}
		onDisk(t, project, map[string]string{"early.txt": "by kolk\n", "kept.txt": step.kept})
	}
	if stdout, _, _ := run("/undo all"); stdout != "undid the last turn: 2 messages, 1 file(s) restored:\n  early.txt\n" || lastSaid(ag) != "" {
		t.Errorf("one more /undo all = %q, and the conversation ends with %q", stdout, lastSaid(ag))
	}
}

func TestUndoAllSaysWhenNothingWasLeftToPutBack(t *testing.T) {
	t.Parallel()
	run, store, project, ag := repositoryAgent(t)
	ag.Sess.SetMessages(twoTurns())
	store.BeginTurn(context.Background())
	kolkEdits(t, store, project, "kept.txt", "by kolk\n")
	store.EndTurn(context.Background())
	put(t, project, "kept.txt", "MINE\n")
	run("/undo")
	put(t, project, "kept.txt", "one\n")
	if stdout, stderr, _ := run("/undo all"); stdout != "what the last undo left is as it was before the turn already.\n" || stderr != "" || lastSaid(ag) != "first" {
		t.Errorf("/undo all = %q, stderr %q, and the conversation ends with %q", stdout, stderr, lastSaid(ag))
	}
}

// A rewind goes past the turns that only talked, and says what the conversation has
// after the one whose files are back.
func TestRewindAfterAQuestion(t *testing.T) {
	t.Parallel()
	for command, note := range map[string]string{"/rewind": "1 turn", "/rewind all": "2 turns"} {
		run, store, project, ag := repositoryAgent(t)
		ag.Sess.SetMessages(twoTurns())
		store.BeginTurn(context.Background())
		put(t, project, "kept.txt", "by the turn\n")
		store.EndTurn(context.Background())
		for range strings.Count(command, " ") + 1 {
			store.BeginTurn(context.Background())
			store.EndTurn(context.Background())
		}
		want := "restored:\n  kept.txt\n\033[2mnote: files only — the conversation still describes these edits, with " + note +
			" after them. /undo takes out one turn at a time, the last one first.\033[0m\n"
		if stdout, stderr, _ := run(command); stdout != want || stderr != "" {
			t.Errorf("%s = %q, want %q; stderr %q", command, stdout, want, stderr)
		}
		onDisk(t, project, map[string]string{"kept.txt": "one\n"})
		if stdout, _, _ := run(command); stdout != "nothing to rewind.\n" {
			t.Errorf("%s again = %q", command, stdout)
		}
	}
}

// When the files of the turn are back already it says so, and where the next one goes.
func TestRewindOfWhatIsBackAlready(t *testing.T) {
	t.Parallel()
	const none = "nothing to put back: the files of the last turn that changed any are as they were before it already.\n"
	for _, command := range []string{"/rewind", "/rewind all"} {
		run, store, project, _ := repositoryAgent(t)
		for _, name := range []string{"early.txt", "late.txt"} {
			store.BeginTurn(context.Background())
			put(t, project, name, "by the turn\n")
			store.EndTurn(context.Background())
		}
		for _, step := range []struct{ gone, want string }{
			{"late.txt", none + "`" + command + "` again is for the turn before that one.\n"},
			{"early.txt", none},
			{"", "nothing to rewind.\n"},
		} {
			if step.gone != "" {
				if err := os.Remove(filepath.Join(project, step.gone)); err != nil {
					t.Fatal(err)
				}
			}
			if stdout, stderr, _ := run(command); stdout != step.want || stderr != "" {
				t.Errorf("%s with %s gone = %q, want %q; stderr %q", command, step.gone, stdout, step.want, stderr)
			}
		}
	}
}

func TestRewindAfterAQuestionAsksBeforeItGuesses(t *testing.T) {
	t.Parallel()
	run, before, project, ag := repositoryAgent(t)
	before.BeginTurn(context.Background())
	put(t, project, "kept.txt", "by the turn\n")
	store, err := checkpoint.Open(storeBeside(project))
	if err != nil {
		t.Fatal(err)
	}
	store.UseShadow(context.Background(), project)
	ag.Ckpt = store
	store.BeginTurn(context.Background())
	store.EndTurn(context.Background())
	want := "kolk does not know when the last turn that may have changed files ended, so it cannot tell what the turn changed from what you changed. Nothing was touched.\n" +
		"not as they were when the turn began:\n  kept.txt\n`/rewind all` puts every one of them back, your own changes included.\n"
	if stdout, stderr, _ := run("/rewind"); stdout != "" || stderr != want {
		t.Errorf("stdout %q, stderr %q\nwant %q", stdout, stderr, want)
	}
	onDisk(t, project, map[string]string{"kept.txt": "by the turn\n"})
}

// A repository inside the project is not put back, not by "all" either, so nothing
// says that it was, or that "all" would.
func TestUndoSaysWhatItLeavesOfARepositoryInside(t *testing.T) {
	t.Parallel()
	const left = "left as they are, with what the turn did to them still in them:\n  nested: a folder with a repository of its own\n"
	const leftOfAll = "left as they are:\n  nested: a folder with a repository of its own\n"
	const files = "\033[2mnote: files only — the conversation still describes these edits. /undo takes the turn out of it too.\033[0m\n"
	for name, c := range map[string]struct {
		change bool
		steps  [][2]string
	}{
		"undo": {true, [][2]string{
			{"/undo", "undid the last turn: 2 messages, 1 file(s) restored:\n  kept.txt\n" + left},
			{"/undo all", "no files restored.\n" + leftOfAll}}},
		"undo all":           {true, [][2]string{{"/undo all", "undid the last turn: 2 messages, 1 file(s) restored:\n  kept.txt\n" + leftOfAll}}},
		"rewind":             {true, [][2]string{{"/rewind", "restored:\n  kept.txt\n" + left + files}}},
		"rewind all":         {true, [][2]string{{"/rewind all", "restored:\n  kept.txt\n" + leftOfAll + files}}},
		"nothing but it":     {false, [][2]string{{"/undo", "undid the last turn: 2 messages, no files restored.\n" + left}}},
		"nothing but it all": {false, [][2]string{{"/undo all", "undid the last turn: 2 messages, no files restored.\n" + leftOfAll}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			run, store, project, ag := repositoryAgent(t)
			ag.Sess.SetMessages(twoTurns())
			store.BeginTurn(context.Background())
			if c.change {
				put(t, project, "kept.txt", "by a command\n")
			}
			if out, err := exec.Command("git", "init", "--quiet", filepath.Join(project, "nested")).CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			store.EndTurn(context.Background())
			for _, step := range c.steps {
				if stdout, stderr, _ := run(step[0]); stdout != step[1] || stderr != "" {
					t.Errorf("%s = %q\nwant %q; stderr %q", step[0], stdout, step[1], stderr)
				}
			}
		})
	}
}

// Nothing has a copy of a file that git ignores and a command changed. "all" would not
// bring it back either, so it is not recommended for that.
func TestUndoNamesTheIgnoredFilesItCannotPutBack(t *testing.T) {
	t.Parallel()
	const lost = "not put back, because git ignores them and kolk has no copy:\n"
	const files = "\033[2mnote: files only — the conversation still describes these edits. /undo takes the turn out of it too.\033[0m\n"
	for name, c := range map[string]struct{ before, during, command, want string }{
		"alone":                        {"", "rm .env", "/undo", "undid the last turn: 2 messages, no files restored.\n" + lost + "  .env: deleted\n"},
		"with another":                 {"", "rm .env; echo two > kept.txt", "/undo", "undid the last turn: 2 messages, 1 file(s) restored:\n  kept.txt\n" + lost + "  .env: deleted\n"},
		"all":                          {"", "echo x > .env; echo two > kept.txt", "/undo all", "undid the last turn: 2 messages, 1 file(s) restored:\n  kept.txt\n" + lost + "  .env: changed\n"},
		"rewind":                       {"", "rm .env; echo two > kept.txt", "/rewind", "restored:\n  kept.txt\n" + lost + "  .env: deleted\n" + files},
		"many":                         {"for i in 0 1 2 3 4 5 6 7 8 9 a b; do echo x > .env.$i; done", "rm .env*", "/undo", "undid the last turn: 2 messages, no files restored.\n" + lost + "  .env: deleted\n  .env.0: deleted\n  .env.1: deleted\n  .env.2: deleted\n  .env.3: deleted\n  .env.4: deleted\n  .env.5: deleted\n  .env.6: deleted\n  .env.7: deleted\n  .env.8: deleted\n  and 3 more\n"},
		"very many":                    {"for i in $(seq 100 250); do echo x > .env.$i; done", "rm .env*", "/undo", "undid the last turn: 2 messages, no files restored.\n" + lost + "  .env: deleted\n  .env.100: deleted\n  .env.101: deleted\n  .env.102: deleted\n  .env.103: deleted\n  .env.104: deleted\n  .env.105: deleted\n  .env.106: deleted\n  .env.107: deleted\n  .env.108: deleted\n  and many more\n"},
		"moved":                        {"", "mv .env old; echo two > kept.txt", "/undo", "undid the last turn: 2 messages, 2 file(s) restored:\n  .env\n  kept.txt\n"},
		"moved, all":                   {"", "mv .env old; echo two > kept.txt", "/undo all", "undid the last turn: 2 messages, 2 file(s) restored:\n  .env\n  kept.txt\n"},
		"a folder whose name is taken": {"mkdir .envs; echo x > .envs/a", "mv .envs old; mkdir .envs; echo y > .envs/b", "/undo", "undid the last turn: 2 messages, no files restored.\nleft as they are, with what the turn did to them still in them:\n  old/: what .envs/ was before the turn, and there is another one now\n"},
		"deleted first":                {"for i in 0 1 2 3 4 5 6 7 8 9; do echo x > .env.$i; echo x > z.env; done", "for i in 0 1 2 3 4 5 6 7 8 9; do echo y > .env.$i; done; rm z.env", "/undo", "undid the last turn: 2 messages, no files restored.\n" + lost + "  z.env: deleted\n  .env.0: changed\n  .env.1: changed\n  .env.2: changed\n  .env.3: changed\n  .env.4: changed\n  .env.5: changed\n  .env.6: changed\n  .env.7: changed\n  .env.8: changed\n  .env.9: changed\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			run, store, project, ag := repositoryAgent(t)
			ag.Sess.SetMessages(twoTurns())
			put(t, project, ".gitignore", ".env*\nz.env\n")
			put(t, project, ".env", "KEY=original\n")
			sh := func(command string) {
				cmd := exec.Command("sh", "-c", command)
				cmd.Dir = project
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v: %s", err, out)
				}
			}
			sh(c.before)
			store.BeginTurn(context.Background())
			sh(c.during)
			store.EndTurn(context.Background())
			if stdout, stderr, _ := run(c.command); stdout != c.want || stderr != "" {
				t.Errorf("%s = %q\nwant %q; stderr %q", c.command, stdout, c.want, stderr)
			}
		})
	}
}

// What a command brought into the project is not removed, and is named: one by one, or
// by the folder when there are many.
func TestUndoNamesWhatCameFromElsewhere(t *testing.T) {
	t.Parallel()
	const why = "last written before that work began, so it may be the only copy\n"
	const all = "\033[2mnote: `/undo all` puts everything back to where the turn began, your own changes too.\033[0m\n"
	const left = "left as they are, with what the turn did to them still in them:\n"
	for name, c := range map[string]struct{ during, command, want string }{
		"one":                  {"mv ../down/1.txt one.txt; echo two > kept.txt", "/undo", "undid the last turn: 2 messages, 1 file(s) restored:\n  kept.txt\n" + left + "  one.txt: " + why},
		"all":                  {"mv ../down/1.txt one.txt; echo two > kept.txt", "/undo all", "undid the last turn: 2 messages, 1 file(s) restored:\n  kept.txt\nleft as they are:\n  one.txt: " + why},
		"over one":             {"mv ../down/1.txt kept.txt", "/undo", "undid the last turn: 2 messages, no files restored.\n" + left + "  kept.txt: what is there now was " + why + all},
		"ten":                  {"mkdir in; for i in 0 1 2 3 4 5 6 7 8 9; do mv ../down/$i.txt in; done", "/undo", "undid the last turn: 2 messages, no files restored.\n" + left + "  in/0.txt: " + why + "  in/1.txt: " + why + "  in/2.txt: " + why + "  in/3.txt: " + why + "  in/4.txt: " + why + "  in/5.txt: " + why + "  in/6.txt: " + why + "  in/7.txt: " + why + "  in/8.txt: " + why + "  in/9.txt: " + why},
		"ten and a repository": {"mkdir in; for i in 0 1 2 3 4 5 6 7 8 9; do mv ../down/$i.txt in; done; git init -q in/repo; echo x > in/repo/x", "/undo", "undid the last turn: 2 messages, no files restored.\n" + left + "  in/0.txt: " + why + "  in/1.txt: " + why + "  in/2.txt: " + why + "  in/3.txt: " + why + "  in/4.txt: " + why + "  in/5.txt: " + why + "  in/6.txt: " + why + "  in/7.txt: " + why + "  in/8.txt: " + why + "  in/9.txt: " + why + "  in/repo: a folder with a repository of its own\n"},
		"many":                 {"mkdir in; mv ../down in/deep; cp -p in/deep/1.txt in; cp -p in/deep/2.txt .; echo x > in/made", "/undo", "undid the last turn: 2 messages, 1 file(s) restored:\n  in/made\n" + left + "  2.txt: " + why + "  in/ (13 files): " + why},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			run, store, project, ag := repositoryAgent(t)
			ag.Sess.SetMessages(twoTurns())
			sh := func(command string) {
				cmd := exec.Command("sh", "-c", command)
				cmd.Dir = project
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v: %s", err, out)
				}
			}
			sh("mkdir ../down; for i in 0 1 2 3 4 5 6 7 8 9 a b; do echo number $i > ../down/$i.txt; done")
			store.BeginTurn(context.Background())
			sh(c.during)
			store.EndTurn(context.Background())
			if stdout, stderr, _ := run(c.command); stdout != c.want || stderr != "" {
				t.Errorf("%s = %q\nwant %q; stderr %q", c.command, stdout, c.want, stderr)
			}
		})
	}
}

// What kolk may not change is named, by its folder when it is much, and with what to do
// about it. An undo of all that left something cannot do more by itself.
func TestUndoNamesWhatItMayNotChange(t *testing.T) {
	t.Parallel()
	const why = ": kolk may not change it, or the folder it is in\n"
	const left = "left as they are, with what the turn did to them still in them:\n"
	const all = "`/undo all` puts everything back to where the turn began, your own changes too.\033[0m\n"
	many := map[string]string{"out/link": checkpoint.RepositoryInside}
	for i := range 12 {
		many["out/"+strconv.Itoa(i)] = checkpoint.Locked
	}
	for name, c := range map[string]struct {
		kept map[string]string
		all  bool
		want string
	}{
		"two":     {map[string]string{"out/1": checkpoint.Locked, "out/2": checkpoint.Locked}, false, left + "  out/1" + why + "  out/2" + why + "\033[2mnote: once kolk may change them, " + all},
		"all":     {map[string]string{"out/1": checkpoint.Locked}, true, "left as they are:\n  out/1" + why},
		"many":    {many, false, left + "  out/ (12 files)" + why + "  out/link: " + checkpoint.RepositoryInside + "\n\033[2mnote: once kolk may change them, " + all},
		"another": {map[string]string{"out/1": checkpoint.Locked, "a": checkpoint.Closed}, false, left + "  a: " + checkpoint.Closed + "\n  out/1" + why + "\033[2mnote: " + all},
		"moved":   {map[string]string{"a": "what out/1 was before the turn, and kolk may not put it back"}, false, left + "  a: what out/1 was before the turn, and kolk may not put it back\n\033[2mnote: once kolk may change them, " + all},
	} {
		var out bytes.Buffer
		(&app{stdout: &out}).printLeft(engine.UndoResult{Kept: c.kept}, "undo", c.all)
		if out.String() != c.want {
			t.Errorf("%s: %q\nwant %q", name, out.String(), c.want)
		}
	}
}

// What /rewind says to do next is about the same turn.
func TestUndoAfterRewindTakesTheSameTurnOut(t *testing.T) {
	t.Parallel()
	run, store, project, ag := repositoryAgent(t)
	ag.Sess.SetMessages(twoTurns())
	for _, name := range []string{"early.txt", "kept.txt"} {
		store.BeginTurn(context.Background())
		kolkEdits(t, store, project, name, "by kolk\n")
		store.EndTurn(context.Background())
	}
	if stdout, _, _ := run("/rewind"); !strings.HasPrefix(stdout, "restored:\n  kept.txt\n") || lastSaid(ag) != "second" {
		t.Errorf("/rewind = %q, and the conversation ends with %q", stdout, lastSaid(ag))
	}
	if stdout, _, _ := run("/undo"); stdout != "undid the last turn: 2 messages, no file changes.\n" || lastSaid(ag) != "first" {
		t.Errorf("/undo = %q, and the conversation ends with %q", stdout, lastSaid(ag))
	}
	onDisk(t, project, map[string]string{"early.txt": "by kolk\n", "kept.txt": "one\n"})
}

// A file whose text git has removed, or a disk has damaged, stays as it is and is named, and
// nothing is said to bring it back.
func TestUndoNamesWhatIsLost(t *testing.T) {
	t.Parallel()
	const left = "  kept.txt: what it was before the turn is gone or damaged\n"
	damage := func(at string) error {
		whole, err := os.ReadFile(at)
		return errors.Join(err, os.Chmod(at, 0o600), os.WriteFile(at, whole[:max(0, len(whole)-6)], 0o600))
	}
	for command, want := range map[string]string{
		"/undo":        "restored:\n  gone.txt\nleft as they are, with what the turn did to them still in them:\n" + left,
		"/undo all":    "restored:\n  gone.txt\nleft as they are:\n" + left,
		"/undo task 1": "restored:\n  gone.txt\n" + "left as they are, with what the subagent did to them still in them:\n" + left,
	} {
		for how, loses := range map[string]func(at string) error{"removed": os.Remove, "damaged": damage} {
			t.Run(command+", "+how, func(t *testing.T) {
				t.Parallel()
				run, store, project, _ := repositoryAgent(t)
				store.BeginTurn(context.Background())
				task := store.BeginTask(context.Background(), "one")
				put(t, project, "kept.txt", "by a command\n")
				put(t, project, "gone.txt", "by a command\n")
				store.EndTask(context.Background(), task)
				store.EndTurn(context.Background())
				if err := loses(objectOf(t, project, "one\n")); err != nil {
					t.Fatal(err)
				}
				stdout, stderr, _ := run(command)
				if !strings.HasSuffix(stdout, want) || stderr != "" {
					t.Errorf("%q, want %q; stderr %q", stdout, want, stderr)
				}
				onDisk(t, project, map[string]string{"kept.txt": "by a command\n", "gone.txt": "last words\n"})
			})
		}
	}
}

// objectOf is where the snapshots beside a project have a text.
func objectOf(t *testing.T, project, text string) string {
	t.Helper()
	cmd := exec.Command("git", "hash-object", "--stdin")
	cmd.Stdin = strings.NewReader(text)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	blob := strings.TrimSpace(string(out))
	return filepath.Join(storeBeside(project), "shadow.git", "objects", blob[:2], blob[2:])
}

// stopsAt has git fail when it is to give back one file, and returns what ends that.
func stopsAt(t *testing.T, store, name string) (again func()) {
	t.Helper()
	at := filepath.Join(store, "info", "attributes")
	had, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{"smudge": "false", "clean": "cat", "required": "true"} {
		if out, err := exec.Command("git", "--git-dir="+store, "config", "filter.broken."+key, value).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	write := func(text string) {
		if err := os.WriteFile(at, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(string(had) + "\n" + name + " filter=broken\n")
	return func() { write(string(had)) }
}

// An undo that stops half-way names all it has changed by then.
func TestAnUndoThatStopsSaysWhatItDid(t *testing.T) {
	t.Parallel()
	run, store, project, _ := repositoryAgent(t)
	files := []string{"both.txt", "last.txt"}
	for _, name := range files {
		put(t, project, name, name+"\n2\n3\n")
	}
	store.BeginTurn(context.Background())
	kolkEdits(t, store, project, "kept.txt", "by kolk\n")
	for _, name := range files {
		put(t, project, name, "by a command: "+name+"\n2\n3\n")
	}
	store.EndTurn(context.Background())
	store.ResumeTurn(context.Background())
	for _, name := range files {
		put(t, project, name, "by another: "+name+"\n2\n3\n")
	}
	store.EndTurn(context.Background())
	for _, name := range files {
		put(t, project, name, "by another: "+name+"\n2\nMINE\n")
	}
	stopsAt(t, filepath.Join(storeBeside(project), "shadow.git"), "last.txt")
	stdout, stderr, _ := run("/undo")
	if stdout != "" || !strings.HasPrefix(stderr, "undo failed: ") || !strings.Contains(stderr, "last.txt") ||
		!strings.HasSuffix(stderr, "some files were restored before it stopped; the conversation is unchanged.\n  kept.txt\n  both.txt\n") {
		t.Errorf("/undo = %q, stderr %q", stdout, stderr)
	}
}

// kolk can be killed in the middle of a turn, and a session from an older version
// never said where its turns ended.
func TestUndoAsksBeforeItGuesses(t *testing.T) {
	t.Parallel()
	for command, unchanged := range map[string]string{"undo": " The conversation is as it was, too.", "rewind": ""} {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			run, before, project, ag := repositoryAgent(t)
			ag.Sess.SetMessages([]provider.Message{{Role: "user", Content: "change them"}, {Role: "assistant", Content: "done"}})
			before.BeginTurn(context.Background())
			kolkEdits(t, before, project, "kept.txt", "by kolk\n")
			put(t, project, "a\x1b[2J.txt", "MINE\n")
			store, err := checkpoint.Open(storeBeside(project))
			if err != nil {
				t.Fatal(err)
			}
			store.UseShadow(context.Background(), project)
			ag.Ckpt = store

			stdout, stderr, _ := run("/" + command)
			want := "kolk does not know when the last turn ended, so it cannot tell what the turn changed from what you changed. Nothing was touched." + unchanged + "\n" +
				"not as they were when the turn began:\n  a\\x1b[2J.txt\n  kept.txt\n" +
				"`/" + command + " all` puts every one of them back, your own changes included.\n"
			if stdout != "" || stderr != want {
				t.Errorf("stdout %q, stderr %q\nwant %q", stdout, stderr, want)
			}
			onDisk(t, project, map[string]string{"kept.txt": "by kolk\n"})
			if got := len(ag.Sess.GetMessages()); got != 2 {
				t.Errorf("the conversation has %d messages, want the 2 it had", got)
			}
			if stdout, stderr, _ = run("/" + command + " all"); !strings.Contains(stdout, "  kept.txt\n") || stderr != "" {
				t.Errorf("all: %q, stderr %q", stdout, stderr)
			}
			onDisk(t, project, map[string]string{"kept.txt": "one\n", "a\x1b[2J.txt": ""})
		})
	}
}

// A long list is cut, and says so.
func TestTheRefusalToGuessListsOnlySoMany(t *testing.T) {
	t.Parallel()
	run, _, project, ag := repositoryAgent(t)
	store := ag.Ckpt.(*checkpoint.Store)
	store.BeginTurn(context.Background())
	for i := range changesPerTurn + 7 {
		put(t, project, "made-"+strings.Repeat("x", i+1)+".txt", "x\n")
	}
	_, stderr, _ := run("/undo")
	if got := strings.Count(stderr, "made-"); got != changesPerTurn || !strings.Contains(stderr, "\n  and 7 more\n") {
		t.Errorf("%d names in %q", got, stderr)
	}
}

func TestUndoTaskAsksBeforeItGuesses(t *testing.T) {
	t.Parallel()
	run, before, project, ag := repositoryAgent(t)
	before.BeginTurn(context.Background())
	task := before.BeginTask(context.Background(), "one")
	put(t, project, "kept.txt", "by the task\n")
	before.EndTask(context.Background(), task)
	store, err := checkpoint.Open(storeBeside(project))
	if err != nil {
		t.Fatal(err)
	}
	store.UseShadow(context.Background(), project)
	ag.Ckpt = store
	stdout, stderr, _ := run("/undo task 1")
	want := "kolk does not know when the turn of subagent 1 ended, so it cannot tell what the subagent changed from what you changed. Nothing was touched.\n" +
		"changed by the subagent:\n  kept.txt\n" +
		"`/undo all` puts back everything since the last turn began, your own changes included.\n"
	if stdout != "" || stderr != want {
		t.Errorf("stdout %q, stderr %q\nwant %q", stdout, stderr, want)
	}
	onDisk(t, project, map[string]string{"kept.txt": "by the task\n"})
}

func TestUndoTaskSaysWhatItKept(t *testing.T) {
	t.Parallel()
	run, store, project, ag := repositoryAgent(t)
	store.BeginTurn(context.Background())
	task := store.BeginTask(context.Background(), "one")
	put(t, project, "kept.txt", "by the task\n")
	store.EndTask(context.Background(), task)
	store.EndTurn(context.Background())
	put(t, project, "kept.txt", "MINE\n")
	told := len(ag.Sess.GetMessages())
	want := "nothing of subagent 1 (one) was taken back.\nleft as they are, with what the subagent did to them still in them:\n" +
		"  kept.txt: changed again later, by another subagent or after the turn\n"
	if stdout, stderr, _ := run("/undo task 1"); stdout != want || stderr != "" {
		t.Errorf("stdout %q, want %q; stderr %q", stdout, want, stderr)
	}
	onDisk(t, project, map[string]string{"kept.txt": "MINE\n"})
	if now := ag.Sess.GetMessages(); len(now) != told {
		t.Errorf("nothing was taken back, and the model was told %q", now[len(now)-1].Content)
	}
}

// A subagent that takes .env out of the ignore rules has not made .env.
func TestUndoTaskLeavesAFileThatWasIgnored(t *testing.T) {
	t.Parallel()
	run, store, project, _ := repositoryAgent(t)
	put(t, project, ".gitignore", ".env\n")
	put(t, project, ".env", "KEY=MINE\n")
	store.BeginTurn(context.Background())
	task := store.BeginTask(context.Background(), "one")
	put(t, project, ".gitignore", "\n")
	put(t, project, "[A].txt", "by the task\n")
	store.EndTask(context.Background(), task)
	store.EndTurn(context.Background())
	want := "took back subagent 1 (one), 2 file(s) restored:\n  .gitignore\n  [A].txt\n"
	if stdout, stderr, _ := run("/undo task 1"); stdout != want || stderr != "" {
		t.Errorf("stdout %q, want %q; stderr %q", stdout, want, stderr)
	}
	onDisk(t, project, map[string]string{".env": "KEY=MINE\n", ".gitignore": ".env\n"})
}

func TestUndoTaskSaysThatNothingIsLeftToTakeBack(t *testing.T) {
	t.Parallel()
	run, store, project, _ := repositoryAgent(t)
	store.BeginTurn(context.Background())
	task := store.BeginTask(context.Background(), "one")
	put(t, project, "kept.txt", "by the task\n")
	put(t, project, "made.txt", "by the task\n")
	store.EndTask(context.Background(), task)
	idle := store.BeginTask(context.Background(), "two")
	store.EndTask(context.Background(), idle)
	store.EndTurn(context.Background())
	put(t, project, "kept.txt", "one\n")
	if err := os.Remove(filepath.Join(project, "made.txt")); err != nil {
		t.Fatal(err)
	}
	for command, want := range map[string]string{
		"/undo task 1": "every file subagent 1 (one) changed is as it was before already; nothing to take back.\n",
		"/undo task 2": "subagent 2 (two) changed no files; nothing to take back.\n",
	} {
		if stdout, stderr, _ := run(command); stdout != want || stderr != "" {
			t.Errorf("%s: stdout %q, want %q; stderr %q", command, stdout, want, stderr)
		}
	}
}

// One that stops half-way says what is back by then, to the model as well.
func TestUndoTaskThatStopsSaysWhatItDid(t *testing.T) {
	t.Parallel()
	run, store, project, ag := repositoryAgent(t)
	put(t, project, "b.txt", "before the task\n")
	store.BeginTurn(context.Background())
	task := store.BeginTask(context.Background(), "one")
	put(t, project, "a.txt", "by the task\n")
	put(t, project, "b.txt", "by the task\n")
	store.EndTask(context.Background(), task)
	store.EndTurn(context.Background())
	again := stopsAt(t, filepath.Join(storeBeside(project), "shadow.git"), "b.txt")
	stdout, stderr, _ := run("/undo task 1")
	again()
	if stdout != "restored before it stopped:\n  a.txt\n" || !strings.HasPrefix(stderr, "undo failed: checkpoint: restoring the snapshot: ") {
		t.Errorf("stdout %q, stderr %q", stdout, stderr)
	}
	told := ag.Sess.GetMessages()
	if len(told) == 0 || !strings.Contains(told[len(told)-1].Content, "Its changes to a.txt are gone") {
		t.Errorf("the model was told %+v", told)
	}
	want := "took back subagent 1 (one), 1 file(s) restored:\n  b.txt\n"
	if stdout, stderr, _ := run("/undo task 1"); stdout != want || stderr != "" {
		t.Errorf("again: stdout %q, want %q; stderr %q", stdout, want, stderr)
	}
}

// The way on that a refusal names can be found without it.
func TestTheUndoMenuOffersAll(t *testing.T) {
	t.Parallel()
	for _, row := range tuiCommandMenu("/undo") {
		if row.Command == "/undo all" && strings.Contains(row.Name, "your own changes") {
			return
		}
	}
	t.Error("the /undo menu does not offer `/undo all`, or does not say what it takes with it")
}
