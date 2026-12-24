package saga

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// worksAgain does one thing on each attempt at a chapter, and ends it as it is told.
type worksAgain struct {
	do   []func() error
	done int
}

func (w *worksAgain) Work(context.Context, Chapter, string) (WorkResult, error) {
	w.done++
	return WorkResult{}, w.do[w.done-1]()
}

// attemptEnds are the ways in which an attempt ends with its work still in the tree.
var attemptEnds = map[string]struct {
	err    error
	cancel bool   // while the gates run
	before string // a command
}{
	"stopped":           {err: context.Canceled},
	"failed":            {err: errors.New("the provider is busy")},
	"stopped at a gate": {cancel: true},
	"refused by a hook": {before: "printf '#!/bin/sh\\ntest -e second.txt\\n' > .git/hooks/pre-commit; chmod +x .git/hooks/pre-commit"},
}

type cancelsAt struct {
	realRunner
	command string
	cancel  func()
}

func (r cancelsAt) Run(ctx context.Context, command, dir string) (CommandResult, error) {
	if command == r.command {
		r.cancel()
	}
	if err := ctx.Err(); err != nil {
		return CommandResult{}, err
	}
	return r.realRunner.Run(ctx, command, dir)
}

func (r cancelsAt) Answer(ctx context.Context, command, dir string) (CommandResult, error) {
	if err := ctx.Err(); err != nil {
		return CommandResult{}, err
	}
	return r.realRunner.Answer(ctx, command, dir)
}

// twice has a chapter attempted, lets the person do something, and has it attempted again.
// The saga is read back from its file in between, as it is when kolk starts anew. It
// returns what was said each time.
func twice(t *testing.T, dir, end string, first, person func()) (once, again string) {
	t.Helper()
	return twiceFrom(t, dir, end, first, func() *SagaState {
		state, err := ParseSagaMarkdown(readFile(t, dir, sagaArtifactName))
		if err != nil {
			t.Fatal(err)
		}
		person()
		return state
	})
}

func twiceFrom(t *testing.T, dir, end string, first func(), between func() *SagaState) (once, again string) {
	t.Helper()
	how := attemptEnds[end]
	if how.before != "" {
		runs(t, dir, how.before)
	}
	state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
	worker := &worksAgain{do: []func() error{
		func() error { first(); return how.err },
		func() error {
			// How the next attempt finds the project, for the test to look at.
			writeFile(t, dir, ".git/found", gitOut(t, dir, "status", "--porcelain", "-uall"))
			writeFile(t, dir, "second.txt", "by the second\n")
			return nil
		},
	}}
	for i := range 2 {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var said strings.Builder
		runner := &SagaRunner{Worker: worker, Runner: cancelsAt{command: "the gate"}, Detector: noGates{}, Write: os.WriteFile, Out: &said}
		if how.cancel && i == 0 {
			runner.Detector = fixedDetector{{Name: "gate", Command: "the gate"}}
			runner.Runner = cancelsAt{command: "the gate", cancel: cancel}
		}
		err := runner.RunChapter(ctx, dir, state, 0)
		if i == 0 {
			if err == nil {
				t.Fatal("the first attempt passed")
			}
			once, state = said.String(), between()
			continue
		}
		if err != nil {
			t.Fatalf("the second attempt: %v", err)
		}
		again = said.String()
	}
	return once, again
}

// committed is what the last commit has, but for the saga's own file.
func committed(t *testing.T, dir string) string {
	t.Helper()
	names := strings.Fields(gitOut(t, dir, "show", "--format=", "--name-only", "HEAD"))
	return strings.Join(slices.DeleteFunc(names, func(name string) bool { return name == sagaArtifactName }), " ")
}

type between struct {
	person string
	files  map[string]string
	status string // of git, but for the saga's own file
	kept   string // named, because both have changed it
}

// betweenAttempts is what a person does after an attempt has ended, and how the tree is
// after the next one has passed.
var betweenAttempts = map[string]between{
	"nothing":                           {"true", nil, "", ""},
	"makes a file":                      {"echo mine > notes.txt", map[string]string{"notes.txt": "mine\n"}, "?? notes.txt", ""},
	"makes a file and stages it":        {"echo mine > notes.txt; git add notes.txt", map[string]string{"notes.txt": "mine\n"}, "A  notes.txt", ""},
	"changes a file":                    {"echo mine > user.txt", map[string]string{"user.txt": "mine\n"}, " M user.txt", ""},
	"stages one half":                   {"echo half > user.txt; git add user.txt; echo mine > user.txt", map[string]string{"user.txt": "mine\n"}, "MM user.txt", ""},
	"removes a file":                    {"rm user.txt", map[string]string{"user.txt": "<missing>"}, " D user.txt", ""},
	"makes one that is ignored":         {"echo mine > x.log", map[string]string{"x.log": "mine\n"}, "?? x.log", "x.log"},
	"changes what it changed":           {"echo mine >> tracked.txt", map[string]string{"tracked.txt": "by the first\nmine\n"}, " M tracked.txt", "tracked.txt"},
	"changes what it made":              {"echo mine >> first.txt", map[string]string{"first.txt": "by the first\nmine\n"}, "?? first.txt", "first.txt"},
	"changes what it made, in a folder": {"echo mine > made/a.txt", map[string]string{"made/a.txt": "mine\n"}, "?? made/a.txt", "made/a.txt"},
	"makes one it removed":              {"echo mine > gone.txt", map[string]string{"gone.txt": "mine\n"}, " M gone.txt", "gone.txt"},
	"removes what it made":              {"rm first.txt", nil, "", ""},
	"puts one back":                     {"git checkout -q tracked.txt", nil, "", ""},
	"stages all of it":                  {"git add -A .", nil, "", ""},
	"works in its repository":           {"echo mine > repo/mine.txt", map[string]string{"repo/mine.txt": "mine\n"}, "?? repo/", "repo/"},
	"works in its new repository":       {"echo mine > new/mine.txt", map[string]string{"new/mine.txt": "mine\n"}, "?? new/", "new/"},
	"stages what both have changed":     {"echo mine >> tracked.txt; git add tracked.txt", map[string]string{"tracked.txt": "by the first\nmine\n"}, "M  tracked.txt", "tracked.txt"},
}

// What the last attempt changed is taken back before the next one, and what the person did
// after it stays as it is, in the files and in what is staged.
func TestTheNextAttemptLeavesWhatThePersonDidSince(t *testing.T) {
	t.Parallel()
	for end := range attemptEnds {
		for name, c := range betweenAttempts {
			t.Run(end+", "+name, func(t *testing.T) { theNextAttempt(t, end, c, "") })
		}
	}
}

// So it is when the attempt has committed what it did, or some of it, or on another branch.
func TestTheNextAttemptTakesBackWhatTheLastOneCommitted(t *testing.T) {
	t.Parallel()
	for how, commits := range attemptCommits {
		for name, c := range betweenAttempts {
			end := "stopped"
			if how == "some of it" {
				end = "refused by a hook"
			}
			t.Run(how+", "+name, func(t *testing.T) { theNextAttempt(t, end, c, commits) })
		}
	}
}

var attemptCommits = map[string]string{
	"all of it":         "; git add -A -- . ':!new'; git commit -qm its",
	"some of it":        "; git add tracked.txt made; git commit -qnm its",
	"on another branch": "; git checkout -q -b other; git add -A -- . ':!new'; git commit -qm its",
	"as the last one":   "; git add -A -- . ':!new'; git commit -q --amend -m its",
}

func theNextAttempt(t *testing.T, end string, c between, commits string) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "echo there > gone.txt; echo > .gitignore; echo > SAGA.md; git add .; git commit -qm two")
	first := "echo by the first | tee tracked.txt first.txt > built.log; rm gone.txt; mkdir made; echo by the first > made/a.txt; echo '*.log' > .gitignore"
	if strings.Contains(c.person, "repo/") {
		first += "; git init -q repo; git -C repo -c user.name=t -c user.email=t@example.invalid commit -q --allow-empty -m one"
	}
	if strings.Contains(c.person, "new/") {
		first += "; git init -q new"
	}
	at := whereIsHead(t, dir)
	once, again := twice(t, dir, end, func() { runs(t, dir, first+commits) }, func() { runs(t, dir, c.person) })
	if got := gitOut(t, dir, "rev-parse", "--symbolic-full-name", "HEAD") + gitOut(t, dir, "rev-parse", "HEAD~1"); got != at {
		t.Errorf("it began at %s and the next attempt at %s", at, got)
	}
	for when, said := range map[string]string{"in the end": once, "at the second attempt": again} {
		if got := strings.Contains(said, " its"); got != (commits != "") {
			t.Errorf("%s it says %q", when, said)
		}
	}
	files := map[string]string{"tracked.txt": "committed\n", "user.txt": "committed\n", "gone.txt": "there\n", "first.txt": "<missing>", "made/a.txt": "<missing>", ".gitignore": "\n"}
	for file, want := range c.files {
		files[file] = want
	}
	for file, want := range files {
		if got := readFile(t, dir, file); got != want {
			t.Errorf("%s is %q, not %q", file, got, want)
		}
	}
	if got := committed(t, dir); got != "second.txt" {
		t.Errorf("the commit has %s", got)
	}
	for when, said := range map[string]string{"in the end": gitOut(t, dir, "status", "--porcelain", "-uall"), "at the second attempt": readFile(t, dir, ".git/found")} {
		var status []string
		for _, line := range strings.Split(said, "\n") {
			if line != "" && !strings.Contains(line, sagaArtifactName) && line != "?? built.log" {
				status = append(status, line)
			}
		}
		if got := strings.Join(status, "\n"); got != c.status {
			t.Errorf("%s git says %q, not %q", when, got, c.status)
		}
	}
	if !strings.Contains(once, "still in your files") {
		t.Errorf("it ended with %q", once)
	}
	for _, file := range []string{"tracked.txt", "first.txt", "made/a.txt", "gone.txt", "notes.txt", "user.txt", "x.log", "repo/", "new/", sagaArtifactName} {
		if named := strings.Contains(again, file); named != (file == c.kept) {
			t.Errorf("%s: %v in %q", file, named, again)
		}
	}
}

// inThePlace is what a person can have where an attempt has changed something.
var inThePlace = map[string]struct {
	first, person string
	files         map[string]string
	kept          string
}{
	"a folder":                         {"rm tracked.txt; mkdir tracked.txt; echo by > tracked.txt/x", "true", map[string]string{"tracked.txt": "committed\n"}, ""},
	"a folder with the person's file":  {"rm tracked.txt; mkdir tracked.txt; echo by > tracked.txt/x", "echo mine > tracked.txt/own.txt", map[string]string{"tracked.txt/own.txt": "mine\n", "tracked.txt/x": "<missing>"}, "tracked.txt"},
	"a folder with one git ignores":    {"rm tracked.txt; mkdir tracked.txt; echo by > tracked.txt/x", "echo mine > tracked.txt/own.log", map[string]string{"tracked.txt/own.log": "mine\n"}, "tracked.txt"},
	"a file for a folder":              {"rm -r dir; echo by > dir", "true", map[string]string{"dir/in/a.txt": "there\n"}, ""},
	"a file for a folder, changed":     {"rm -r dir; echo by > dir", "echo mine > dir", map[string]string{"dir": "mine\n"}, "dir"},
	"the person's file for a folder":   {"rm -r dir", "echo mine > dir", map[string]string{"dir": "mine\n"}, "dir/in/a.txt"},
	"the person's file further inside": {"rm -r dir/in", "echo mine > dir/in", map[string]string{"dir/in": "mine\n"}, "dir/in/a.txt"},
}

// A file goes back only to a place that is free, or that the attempt itself has taken.
func TestWhatIsInTheWayOfAFileStays(t *testing.T) {
	t.Parallel()
	for name, c := range inThePlace {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, "mkdir -p dir/in; echo there > dir/in/a.txt; echo '*.log' > .gitignore; git add .; git commit -qm two")
			_, again := twice(t, dir, "stopped", func() { runs(t, dir, c.first+"; echo by > zz.txt") }, func() { runs(t, dir, c.person) })
			if got := readFile(t, dir, "zz.txt"); got != "<missing>" {
				t.Errorf("zz.txt is %q", got)
			}
			for file, want := range c.files {
				if got := readFile(t, dir, file); got != want {
					t.Errorf("%s is %q, not %q", file, got, want)
				}
			}
			if named := strings.Contains(again, "left as it is"); named != (c.kept != "") || !strings.Contains(again, c.kept) {
				t.Errorf("it says %q", again)
			}
		})
	}
}

// What was the person's before the chapter began is theirs still, staged or not.
func TestTheNextAttemptKeepsWhatWasThereBefore(t *testing.T) {
	t.Parallel()
	const first = "echo by > made.txt; echo by >> user2.txt"
	for before, own := range theirs {
		for stages, first := range map[string]string{"": first, "stages": first + "; git add -A", "commits": first + "; git add made.txt; git commit -qm its -- made.txt"} {
			for _, where := range []string{"", "on no branch", "in a new project"} {
				for _, since := range []string{"true", "echo mine > notes.txt; git add notes.txt"} {
					if where != "" && stages != "commits" {
						continue
					}
					t.Run(strings.Join([]string{before, stages, where, since}, ", "), func(t *testing.T) {
						t.Parallel()
						dir, person := gitRepo(t), own
						switch where {
						case "on no branch":
							person = "git checkout -q --detach; " + person
						case "in a new project":
							if person = beforeTheFirst[before]; person == "" {
								t.Skip("not something that a new project can have")
							}
							person = noCommit + person
						}
						runs(t, dir, person)
						want := tree(t, dir, "notes.txt")
						is := func(commit string) string {
							result, _ := realRunner{}.Run(context.Background(), "git symbolic-ref -q HEAD; git rev-parse -q --verify "+commit, dir)
							return result.Output
						}
						at := is("HEAD")
						twice(t, dir, "stopped", func() { runs(t, dir, first) }, func() { runs(t, dir, since) })
						if got := strings.ReplaceAll(tree(t, dir, "notes.txt", "second.txt"), "\n\n", "\n"); got != want {
							t.Errorf("there was\n%s\nand is\n%s", want, got)
						}
						if got := is("HEAD~1"); got != at {
							t.Errorf("the person was at %q, and the attempt began at %q", at, got)
						}
					})
				}
			}
		}
	}
}

// Nobody knows what a killed attempt had done, so nothing of it is touched, or committed.
func TestAKilledAttemptIsLeftAsItIs(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	var atWork string
	_, again := twiceFrom(t, dir, "stopped", func() {
		runs(t, dir, "echo by the first | tee tracked.txt > first.txt")
		atWork = readFile(t, dir, sagaArtifactName)
	}, func() *SagaState {
		runs(t, dir, "echo mine > notes.txt; echo mine >> tracked.txt")
		state, err := ParseSagaMarkdown(atWork)
		if err != nil || state.Chapters[0].Status != StatusExecuting {
			t.Fatalf("%v, %+v", err, state)
		}
		return state
	})
	for file, want := range map[string]string{"tracked.txt": "by the first\nmine\n", "first.txt": "by the first\n", "notes.txt": "mine\n", "second.txt": "by the second\n"} {
		if got := readFile(t, dir, file); got != want {
			t.Errorf("%s is %q, not %q", file, got, want)
		}
		if named := strings.Contains(again, file); named != (file != "second.txt") {
			t.Errorf("%s: %v in %q", file, named, again)
		}
	}
	if got := committed(t, dir); got != "second.txt" {
		t.Errorf("the commit has %s", got)
	}
}

// Git throws away what nothing refers to, some weeks later. The saga goes on all the same.
func TestAnAttemptWhoseMarkIsGoneIsLeft(t *testing.T) {
	t.Parallel()
	for name, gone := range map[string]func(*ChapterMark){
		"the tree at its end":     func(m *ChapterMark) { m.After = strings.Repeat("a", 40) },
		"the tree when it began":  func(m *ChapterMark) { m.Snapshot = strings.Repeat("b", 40) },
		"no tree":                 func(m *ChapterMark) { m.After = "HEAD; rm -rf ." },
		"all but the word for it": func(m *ChapterMark) { *m = ChapterMark{} },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			_, again := twiceFrom(t, dir, "stopped", func() { runs(t, dir, "echo by the first | tee tracked.txt > first.txt") }, func() *SagaState {
				state, err := ParseSagaMarkdown(readFile(t, dir, sagaArtifactName))
				if err != nil {
					t.Fatal(err)
				}
				gone(state.Chapters[0].Mark)
				return state
			})
			if got := readFile(t, dir, "tracked.txt") + readFile(t, dir, "first.txt"); got != "by the first\nby the first\n" {
				t.Errorf("the files are %q", got)
			}
			if got := committed(t, dir); got != "second.txt" || !strings.Contains(again, "cannot tell") {
				t.Errorf("the commit has %s, and it says %q", got, again)
			}
		})
	}
}

// A chapter whose gates failed is taken back at once. What the person does after that is
// theirs alone, and the next attempt has nothing to say about it.
func TestNothingIsTakenBackTwice(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
	var said strings.Builder
	runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Out: &said, Detector: fixedDetector{{Name: "gate", Command: "test ! -e first.txt"}}, Worker: &worksAgain{do: []func() error{
		func() error { runs(t, dir, "echo by the first | tee tracked.txt > first.txt"); return nil },
		func() error { writeFile(t, dir, "second.txt", "by the second\n"); return nil },
	}}}
	if err := runner.RunChapter(context.Background(), dir, state, 0); err == nil {
		t.Fatal("the gate passed")
	}
	if strings.Contains(said.String(), "still in your files") {
		t.Errorf("it says %q", said.String())
	}
	runs(t, dir, "echo mine | tee tracked.txt user.txt > notes.txt")
	state, err := ParseSagaMarkdown(readFile(t, dir, sagaArtifactName))
	if err != nil {
		t.Fatal(err)
	}
	said.Reset()
	if err := runner.RunChapter(context.Background(), dir, state, 0); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, dir, "tracked.txt") + readFile(t, dir, "user.txt") + readFile(t, dir, "notes.txt"); got != "mine\nmine\nmine\n" {
		t.Errorf("the person's files are %q", got)
	}
	if strings.Contains(said.String(), "last attempt") || committed(t, dir) != "second.txt" {
		t.Errorf("it says %q, and the commit has %s", said.String(), committed(t, dir))
	}
}

// Git says nothing of what is in a closed folder, so that is opened to look at it.
func TestTheNextAttemptLooksIntoClosedFolders(t *testing.T) {
	t.Parallel()
	for _, person := range []string{"true", "chmod 755 sub; echo mine > sub/a.txt; chmod 000 sub"} {
		dir := lockedRepo(t, "sub")
		_, again := twice(t, dir, "stopped", func() { runs(t, dir, "echo by > sub/a.txt; echo by > sub/made.txt; chmod 000 sub") }, func() { runs(t, dir, person) })
		want := map[string]string{"sub/a.txt": "one\n", "sub/made.txt": "<missing>", "sub/mine.txt": "mine\n"}
		if person != "true" {
			want["sub/a.txt"] = "mine\n"
		}
		runs(t, dir, "chmod 755 sub")
		for file, text := range want {
			if got := readFile(t, dir, file); got != text {
				t.Errorf("%s: %s is %q, not %q", person, file, got, text)
			}
		}
		if first, _, _ := strings.Cut(again, "\n"); strings.Contains(first, "sub/a.txt") != (person != "true") || strings.Contains(first, "user.txt") {
			t.Errorf("%s: it says %q", person, again)
		}
	}
}

// The person keeps what an attempt did by committing it.
func TestWhatThePersonCommittedStands(t *testing.T) {
	t.Parallel()
	for i, end := range []string{"stopped", "failed", "stopped", "failed"} {
		dir := gitRepo(t)
		commits, rest := "git add tracked.txt first.txt; git commit -qm mine", ""
		if i > 1 {
			commits, rest = "git add tracked.txt; git commit -qm mine; echo mine > notes.txt", "commits it: first.txt\n"
		}
		_, again := twice(t, dir, end, func() { runs(t, dir, "echo by the first | tee tracked.txt > first.txt") }, func() { runs(t, dir, commits) })
		if strings.Contains(again, "ommit") != (rest != "") || !strings.Contains(again, rest) {
			t.Errorf("%s: it says %q", end, again)
		}
		if got := readFile(t, dir, "tracked.txt") + readFile(t, dir, "first.txt"); got != "by the first\nby the first\n" {
			t.Errorf("%s: the files are %q", end, got)
		}
		if got := committed(t, dir); got != "second.txt" || !strings.Contains(again, "its work stands") {
			t.Errorf("%s: the commit has %s, and it says %q", end, got, again)
		}
	}
}

// What the attempt has committed itself is taken back, unless the person has done something
// with those commits. Then they stand, and the rest of it stays with them.
func TestWhatThePersonDidWithItsCommits(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ first, person, says, log string }{
		"nothing":                  {"", "true", "They are not on main now, and git keeps them", "second.txt|"},
		"gives them a branch":      {"", "git branch keep", "They are not on main now, and still on keep", "second.txt|"},
		"gives them a tag":         {"", "git tag kept", "They are not on main now, and still on kept", "second.txt|"},
		"commits on top of them":   {"", "echo own > own.txt; git add own.txt; git commit -qm mine", "its work stands. Not committed, and no chapter commits it: first.txt\n", "second.txt|mine own.txt|its tracked.txt|"},
		"commits on it, elsewhere": {"git checkout -q -b other", "echo own > own.txt; git add own.txt; git commit -qm mine", "its work stands. Not committed, and no chapter commits it: first.txt\n", "second.txt|mine own.txt|its tracked.txt|"},
		"takes a new branch":       {"", "git checkout -q -b mine", "its work stands. Not committed, and no chapter commits it: first.txt\n", "second.txt|its tracked.txt|"},
		"amends the last":          {"", "git commit -q --amend -m mine", "its work stands. Not committed, and no chapter commits it: first.txt\n", "second.txt|mine tracked.txt|"},
		"pushes them":              {"", "git push -q there main 2>/dev/null", "its work stands. Not committed, and no chapter commits it: first.txt\n", "second.txt|its tracked.txt|"},
		"pushed by the attempt":    {"git push -q there main 2>/dev/null", "true", "They are not on main now, and still on there/main", "second.txt|"},
		"undoes them":              {"", "git reset -q --hard HEAD~1", "what the last attempt did was taken back\n", "second.txt|"},
		"undoes them, softly":      {"", "git reset -q --soft HEAD~1", "what the last attempt did was taken back\n", "second.txt|"},
		"goes back to main":        {"git checkout -q -b other", "git checkout -q main", "", "second.txt|"},
		"puts main there":          {"git checkout -q -b other", "git branch -f main other", "its work stands", "second.txt|its tracked.txt|"},
		"nothing, it switched":     {"git checkout -q -b other", "true", "You are back on main.\nThe chapter had made commits. They are not on main now, and still on other: ", "second.txt|"},
	} {
		for _, edit := range []string{"true", "echo mine > user.txt", "echo mine > user.txt; git add user.txt"} {
			t.Run(name+", "+edit, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, "git init -q --bare .git/there; git remote add there .git/there; "+edit)
				if strings.Contains(edit, "add") && name == "amends the last" || strings.Contains(edit, "mine") && strings.HasPrefix(name, "undoes") {
					t.Skip("this takes the person's own edit as well")
				}
				first := "echo by the first > tracked.txt; " + strings.TrimPrefix(c.first, "git push -q there main 2>/dev/null") + "; git commit -qm its -- tracked.txt; echo by the first > first.txt"
				first = strings.ReplaceAll(first, "; ;", ";")
				if strings.HasPrefix(c.first, "git push") {
					first += "; " + c.first
				}
				person := c.person
				if strings.Contains(edit, "add") {
					person = strings.ReplaceAll(person, "git commit -qm mine", "git commit -qm mine -- own.txt")
				}
				once, again := twice(t, dir, "stopped", func() { runs(t, dir, first) }, func() { runs(t, dir, person) })
				if !strings.Contains(once, "is still in your files and in commits: ") || !strings.Contains(once, "to keep them") {
					t.Errorf("it ended with %q", once)
				}
				if !strings.Contains(again, c.says) {
					t.Errorf("it says %q", again)
				}
				log := strings.NewReplacer("\n\n", " ", "\n", " ", "SAGA.md", "").Replace(gitOut(t, dir, "log", "--format=|%s", "--name-only", "--reverse"))
				commits := strings.Split(strings.TrimPrefix(log, "|"), "|")
				slices.Reverse(commits)
				got := ""
				for _, commit := range commits[:len(commits)-1] {
					got += strings.TrimPrefix(strings.Join(strings.Fields(commit), " "), "saga(chapter 1): one ") + "|"
				}
				if got != c.log {
					t.Errorf("the commits are %q, not %q", got, c.log)
				}
				stands := strings.Contains(c.says, "stands")
				if got := readFile(t, dir, "tracked.txt"); (got == "by the first\n") != stands {
					t.Errorf("tracked.txt is %q", got)
				}
				status, want := "", map[bool]string{true: "?? first.txt"}[stands]
				status = statusOf(t, dir)
				if edit != "true" {
					want = strings.TrimSuffix(map[bool]string{true: "M  user.txt\n", false: " M user.txt\n"}[strings.Contains(edit, "add")]+want, "\n")
				}
				if status != want {
					t.Errorf("git says %q, not %q", status, want)
				}
			})
		}
	}
}

// An attempt can change to another branch and commit nothing. The next one begins on the
// person's, unless they have changed to another one since.
func TestTheNextAttemptIsOnThePersonsBranch(t *testing.T) {
	t.Parallel()
	for person, want := range map[string]string{"true": "main", "git checkout -q main": "main", "git checkout -q -b mine": "mine"} {
		dir := gitRepo(t)
		_, again := twice(t, dir, "stopped", func() { runs(t, dir, "git checkout -q -b other; echo by the first > first.txt") }, func() { runs(t, dir, person) })
		if got := gitOut(t, dir, "rev-parse", "--abbrev-ref", "HEAD"); got != want+"\n" || readFile(t, dir, "first.txt") != "<missing>" {
			t.Errorf("%s: the person is on %s", person, got)
		}
		if strings.Contains(again, "You are back on main.") != (person == "true") || strings.Contains(again, "had made commits") {
			t.Errorf("%s: it says %q", person, again)
		}
	}
}

// What was killed says nothing of its commits, so they stand.
func TestTheCommitsOfAKilledAttemptStand(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	_, again := twiceFrom(t, dir, "stopped", func() {
		runs(t, dir, "echo by the first > tracked.txt; git commit -qam its; cp SAGA.md .git/killed")
	}, func() *SagaState {
		state, err := ParseSagaMarkdown(readFile(t, dir, ".git/killed"))
		if err != nil {
			t.Fatal(err)
		}
		return state
	})
	if got := readFile(t, dir, "tracked.txt"); got != "by the first\n" || !strings.Contains(again, "its work stands") {
		t.Errorf("tracked.txt is %q, and it says %q", got, again)
	}
}

// A file that kolk may not read cannot be compared, so nothing is taken back.
func TestAnAttemptWithAFileThatCannotBeReadIsLeft(t *testing.T) {
	t.Parallel()
	for _, when := range []string{"in the attempt", "since"} {
		t.Run(when, func(t *testing.T) {
			t.Parallel()
			dir := lockedRepo(t, "sub")
			first, person := "echo by > sub/a.txt; echo by > first.txt", "echo mine > closed.txt; chmod 000 closed.txt"
			if when != "since" {
				first, person = first+"; "+person, "true"
			}
			_, again := twice(t, dir, "stopped", func() { runs(t, dir, first) }, func() { runs(t, dir, person) })
			if _, err := os.Stat(filepath.Join(dir, "closed.txt")); err != nil {
				t.Error(err)
			}
			if got := readFile(t, dir, "sub/a.txt") + readFile(t, dir, "first.txt"); got != "by\nby\n" || !strings.Contains(again, "closed.txt") || !strings.Contains(again, "first.txt") {
				t.Errorf("the files are %q, and it says %q", got, again)
			}
		})
	}
}
