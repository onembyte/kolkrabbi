package saga

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/engine"
)

// pausedOnce has a chapter begun by first and stopped by a limit. Then the person does
// something, and the chapter goes on with second. The saga is read back from its file in
// between. It returns what was said then.
func pausedOnce(t *testing.T, dir, first, person, second, gate string, between func(*SagaState)) (said string, err error) {
	t.Helper()
	state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
	var out strings.Builder
	runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Out: &out, Detector: fixedDetector{{Name: "gate", Command: gate}}, Saved: func() string { return "t_1" }}
	runner.Worker = &worksAgain{do: []func() error{
		func() error { runs(t, dir, first); return &engine.PausedError{} },
		func() error { runs(t, dir, second); return nil },
	}}
	if err := runner.RunChapter(context.Background(), dir, state, 0); err == nil {
		t.Fatal("the first attempt passed")
	}
	if said := out.String(); !strings.Contains(said, "/resume goes on with it; a new attempt takes it back") {
		t.Errorf("it ended with %q", said)
	}
	state, err = ParseSagaMarkdown(readFile(t, dir, sagaArtifactName))
	if err != nil {
		t.Fatal(err)
	}
	if !WaitsFor(state, "t_1") || WaitsFor(state, "t_2") || state.Strikes != 0 {
		t.Errorf("the saga is %+v", state)
	}
	runs(t, dir, person)
	if between != nil {
		between(state)
	}
	runner.GoOn, runner.Saved = "t_1", func() string { return "" }
	out.Reset()
	err = runner.RunChapter(context.Background(), dir, state, 0)
	return out.String(), err
}

// statusOf is what git says, but for the saga's own file.
func statusOf(t *testing.T, dir string) string {
	t.Helper()
	var status []string
	for _, line := range strings.Split(gitOut(t, dir, "status", "--porcelain", "-uall"), "\n") {
		if line != "" && !strings.Contains(line, sagaArtifactName) && line != "?? built.log" {
			status = append(status, line)
		}
	}
	return strings.Join(status, "\n")
}

// A chapter that goes on has what it did before it waited, and nothing that the person did
// in the meantime: not in its commit, and not when it is taken back.
func TestAChapterGoesOnWithoutWhatThePersonDid(t *testing.T) {
	t.Parallel()
	for _, gate := range []string{"true", "false"} {
		for name, c := range betweenAttempts {
			t.Run(gate+", "+name, func(t *testing.T) { goesOn(t, gate, name, c, "") })
			for how, commits := range attemptCommits {
				t.Run(gate+", "+name+", with a commit of "+how, func(t *testing.T) { goesOn(t, gate, name, c, commits) })
			}
		}
	}
}

func goesOn(t *testing.T, gate, name string, c between, commits string) {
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
	start := strings.Fields(at)[1]
	said, err := pausedOnce(t, dir, first+commits, c.person, "echo by the second > second.txt", gate, nil)
	if (err == nil) != (gate == "true") {
		t.Fatalf("it ends with %v", err)
	}
	status := c.status
	if gate == "false" {
		if got := whereIsHead(t, dir); got != at {
			t.Errorf("it began at %s, and is at %s", at, got)
		}
	}
	switch {
	case gate == "true" && commits != "":
		// What it had committed is in there, also where the person has changed it since.
		want := ".gitignore first.txt gone.txt made/a.txt second.txt tracked.txt"
		var some bool
		if some = strings.Contains(commits, "add tracked.txt made"); some {
			for _, file := range []string{c.kept, map[string]string{"removes what it made": "first.txt"}[name]} {
				if file != "" && file != "tracked.txt" && file != "made/a.txt" {
					want = strings.Replace(want, file+" ", "", 1)
				}
			}
		}
		got := strings.Join(slices.DeleteFunc(strings.Fields(gitOut(t, dir, "diff", "--name-only", start, "HEAD", "--", ":!SAGA.md")), func(name string) bool { return name == "repo" }), " ")
		if got != want {
			t.Errorf("the commits have %s, not %s", got, want)
		}
		status = strings.TrimPrefix(status, "?? x.log")
		switch file := c.kept; {
		case file == "gone.txt" && !some:
			status = "?? gone.txt"
		case file == "first.txt" && !some, file == "made/a.txt":
			status = " M " + file
		case name == "removes what it made" && !some:
			status = " D first.txt"
		case file == "repo/" && !some:
			status = " M repo"
		}
	case gate == "true":
		// All that it did, but for what the person has changed since.
		want := []string{"", ".gitignore", "first.txt", "gone.txt", "made/a.txt", "second.txt", "tracked.txt", ""}
		has := strings.Join(want, " ")
		for _, file := range []string{c.kept, map[string]string{"removes what it made": "first.txt", "puts one back": "tracked.txt"}[name]} {
			if file != "" {
				has = strings.Replace(has, " "+file+" ", " ", 1)
			}
		}
		if got := committed(t, dir); got != strings.TrimSpace(has) {
			t.Errorf("the commit has %s, not%s", got, has)
		}
		// What the chapter ignores now is in its commit.
		status = strings.TrimPrefix(status, "?? x.log")
	default:
		for file, want := range map[string]string{"tracked.txt": "committed\n", "user.txt": "committed\n", "gone.txt": "there\n", "first.txt": "<missing>", "made/a.txt": "<missing>", ".gitignore": "\n", "second.txt": "<missing>"} {
			if theirs, is := c.files[file]; is {
				want = theirs
			}
			if got := readFile(t, dir, file); got != want {
				t.Errorf("%s is %q, not %q", file, got, want)
			}
		}
	}
	if got := statusOf(t, dir); got != status {
		t.Errorf("git says %q, not %q", got, status)
	}
	for file, want := range c.files {
		if got := readFile(t, dir, file); got != want {
			t.Errorf("%s is %q, not %q", file, got, want)
		}
	}
	kept, says := c.kept, "so they count as yours: "
	if kept == "x.log" {
		kept = "" // git ignored it when the chapter went on
	}
	if named := strings.Contains(said, says); named != (kept != "") || !strings.Contains(said, strings.TrimSuffix(kept, "/")) {
		t.Errorf("it says %q", said)
	}
	if gate == "false" && strings.Contains(said, "still in your files") {
		t.Errorf("it says %q", said)
	}
	if !strings.Contains(said, "chapter 1 goes on: one") || strings.Contains(said, "taken back") {
		t.Errorf("it says %q", said)
	}
	if named := strings.Contains(said, "They are not on main now"); named != (gate == "false" && commits != "" || strings.Contains(commits, "--amend")) {
		t.Errorf("it says %q", said)
	}
}

// What the person had before the chapter, and what they do while it waits, is as they left
// it: in their files, and in what they have staged.
func TestAChapterThatGoesOnLeavesWhatThePersonStaged(t *testing.T) {
	t.Parallel()
	const first, second = "echo by > tracked.txt; echo by > made.txt; chmod 755 made.txt", "echo by > second.txt"
	for name, person := range theirs {
		for _, when := range []string{"before", "while it waits", "in a new project", "before, and they stage more"} {
			for _, gate := range []string{"true", "false"} {
				for stage, first := range map[string]string{"": first, ", and stages it": first + "; git add -A", ", and commits it": first + "; git add tracked.txt made.txt; git commit -qm its -- tracked.txt made.txt", ", and commits everything": first + "; git add -A 2>/dev/null; git commit -qm its"} {
					t.Run(name+" "+when+", "+gate+stage, func(t *testing.T) {
						t.Parallel()
						before, between := person, "true"
						switch when {
						case "before, and they stage more":
							if stage == "" || stage == ", and commits it" {
								t.Skip("the others are enough for this")
							}
							between = "echo more > more.txt; git add more.txt"
						case "while it waits":
							before, between = between, before
						case "in a new project":
							if before = beforeTheFirst[name]; before == "" {
								t.Skip("not something that a new project can have")
							}
							before = noCommit + before
						}
						dir, without := gitRepo(t), gitRepo(t)
						runs(t, dir, before)
						runs(t, without, before+";"+between)
						where := func() string {
							result, _ := realRunner{}.Run(context.Background(), "git symbolic-ref -q HEAD; git rev-parse -q --verify HEAD", dir)
							return result.Output
						}
						at := where()
						its := []string{"tracked.txt", "made.txt", "second.txt"}
						want := tree(t, without)
						if gate == "true" {
							want = tree(t, without, its...)
						}
						said, err := pausedOnce(t, dir, first, between, second, gate, nil)
						_, yours, _ := strings.Cut(said, "yours: ")
						yours, _, _ = strings.Cut(yours, "\n")
						named := map[string]string{"a file taken out of git": "user.txt", "a repository": "own/"}[name]
						if when != "while it waits" {
							named = ""
						}
						if (err == nil) != (gate == "true") || !strings.Contains(said, "goes on") || yours != named {
							t.Fatalf("it ends with %v, and says %q", err, said)
						}
						if gate == "false" {
							if got := tree(t, dir); got != want {
								t.Errorf("there was\n%s\nand is\n%s", want, got)
							}
							if got := where(); got != at {
								t.Errorf("the person was at %s and is at %s", at, got)
							}
							return
						}
						if got := committed(t, dir); got != "made.txt second.txt tracked.txt" && (!strings.Contains(stage, "commits") || got != "second.txt") {
							t.Errorf("the commit has %s", got)
						}
						if log := gitOut(t, dir, "log", "--format=", "--name-only", "-n", "2"); strings.Contains(stage, "commits") && (strings.Contains(log, "own") || strings.Contains(log, "user.txt") && gitOut(t, dir, "rev-list", "--count", "HEAD") != "2\n") {
							t.Errorf("the commits have something of the person's: %q", log)
						}
						if got := tree(t, dir, its...); got != want {
							t.Errorf("the person had\n%s\nand has\n%s", want, got)
						}
					})
				}
			}
		}
	}
}

// What the person has committed of it is theirs too, and stands.
func TestAChapterGoesOnAfterACommitOfThePerson(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, person, gate, commit, tracked, first, status string }{
		{"everything, that the chapter had staged", "git commit -qm mine", "false", "first.txt own.txt tracked.txt", "by the first\n", "by the first\n", ""},
		{"a part", "git add first.txt; git commit -qm mine", "true", "second.txt tracked.txt", "by the first\n", "by the first\n", ""},
		{"a part, taken back", "git add first.txt; git commit -qm mine", "false", "first.txt", "committed\n", "by the first\n", ""},
		{"all of it", "git add tracked.txt first.txt; git commit -qm mine", "true", "second.txt", "by the first\n", "by the first\n", ""},
		{"all of it, taken back", "git add tracked.txt first.txt; git commit -qm mine", "false", "first.txt tracked.txt", "by the first\n", "by the first\n", ""},
		{"what was staged", "echo mine > own.txt; git add own.txt tracked.txt; git commit -qm mine; echo more >> own.txt", "false", "own.txt tracked.txt", "by the first\n", "<missing>", " M own.txt"},
		{"a part, and then more of it", "git add tracked.txt; git commit -qm mine; echo more >> tracked.txt", "true", "first.txt second.txt", "by the first\nmore\n", "by the first\n", " M tracked.txt"},
	} {
		for _, edit := range []bool{false, true} {
			dir, first := gitRepo(t), "echo by the first | tee tracked.txt > first.txt"
			if edit {
				// Then the mark has a commit of its own, and not only the last one.
				runs(t, dir, "echo mine > user.txt")
				if c.name += ", with an edit from before"; strings.HasPrefix(c.name, "everything") {
					c.commit += " user.txt"
				} else {
					c.status = strings.TrimPrefix(c.status+"\n M user.txt", "\n")
				}
			}
			if strings.HasPrefix(c.name, "everything") {
				runs(t, dir, "echo mine > own.txt")
				first += "; git add -A"
			}
			said, err := pausedOnce(t, dir, first, c.person, "echo by the second > second.txt", c.gate, nil)
			if (err == nil) != (c.gate == "true") {
				t.Fatalf("%s: it ends with %v", c.name, err)
			}
			if got := committed(t, dir); got != c.commit {
				t.Errorf("%s: the commit has %s", c.name, got)
			}
			if tracked, first := readFile(t, dir, "tracked.txt"), readFile(t, dir, "first.txt"); tracked != c.tracked || first != c.first {
				t.Errorf("%s: the files are %q and %q", c.name, tracked, first)
			}
			if got := statusOf(t, dir); got != c.status || strings.Contains(said, "yours: tracked.txt") != strings.Contains(c.status, "tracked.txt") {
				t.Errorf("%s: git says %q, and it says %q", c.name, got, said)
			}
		}
	}
}

// Something of the person's can be where the chapter had changed something.
func TestAChapterGoesOnAroundWhatIsInThePlace(t *testing.T) {
	t.Parallel()
	for name, c := range inThePlace {
		for _, gate := range []string{"true", "false"} {
			t.Run(name+", "+gate, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, "mkdir -p dir/in; echo there > dir/in/a.txt; echo '*.log' > .gitignore; git add .; git commit -qm two")
				said, err := pausedOnce(t, dir, c.first+"; echo by > zz.txt", c.person, "echo by > second.txt", gate, nil)
				if (err == nil) != (gate == "true") {
					t.Fatalf("it ends with %v", err)
				}
				for file, want := range c.files {
					if got := readFile(t, dir, file); got != want && (gate == "false" || want == "mine\n") {
						t.Errorf("%s is %q, not %q", file, got, want)
					}
				}
				if got := committed(t, dir); gate == "true" && (strings.Contains(got, "own.") || !strings.Contains(got, "second.txt zz.txt") && !strings.HasPrefix(got, "second.txt tracked.txt")) {
					t.Errorf("the commit has %s", got)
				}
				if named := strings.Contains(said, "yours: "); named != (c.kept != "") || !strings.Contains(said, c.kept) {
					t.Errorf("it says %q", said)
				}
			})
		}
	}
}

// A chapter cannot go on over a conflict either. It stays as it is until that is resolved.
func TestAChapterWaitsForWhatItCannotBeginOver(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	var state *SagaState
	const theirs = "a=$(echo a | git hash-object -w --stdin); printf '100644 %s 1\tuser.txt\n100644 %s 2\tuser.txt\n' $a $a | git update-index --index-info"
	said, err := pausedOnce(t, dir, "echo by the first | tee tracked.txt > first.txt", theirs, "exit 1", "true", func(s *SagaState) { state = s })
	if err == nil || !strings.Contains(err.Error(), "Resolve them first: user.txt") || said != "" {
		t.Fatalf("it ends with %v, and says %q", err, said)
	}
	if !WaitsFor(state, "t_1") || state.Strikes != 0 {
		t.Errorf("the saga is %+v", state)
	}
	if got := readFile(t, dir, "tracked.txt") + readFile(t, dir, "first.txt"); got != "by the first\nby the first\n" {
		t.Errorf("the files are %q", got)
	}
}

// When kolk cannot tell the two apart, the chapter does not go on: it begins again.
func TestAChapterThatCannotGoOnBeginsAnew(t *testing.T) {
	t.Parallel()
	for name, gone := range map[string]func(*ChapterMark){
		"the tree at its end":    func(m *ChapterMark) { m.After = strings.Repeat("a", 40) },
		"the tree when it began": func(m *ChapterMark) { m.Snapshot = strings.Repeat("b", 40) },
		"the request":            func(m *ChapterMark) { m.Request = "t_2" },
	} {
		dir := gitRepo(t)
		said, err := pausedOnce(t, dir, "echo by the first | tee tracked.txt > first.txt", "true", "echo by the second > second.txt", "true", func(s *SagaState) { gone(s.Chapters[0].Mark) })
		if err != nil || strings.Contains(said, "goes on") {
			t.Fatalf("%s: it ends with %v, and says %q", name, err, said)
		}
		if got := committed(t, dir); got != "second.txt" {
			t.Errorf("%s: the commit has %s", name, got)
		}
		if name != "the request" != strings.Contains(said, "cannot tell") || strings.Contains(said, "taken back") != (name == "the request") {
			t.Errorf("%s: it says %q", name, said)
		}
	}
}

// A mark is read from a file that comes with the project, and nothing in it is run.
func TestNothingInAMarkIsRun(t *testing.T) {
	t.Parallel()
	for name, set := range map[string]func(*ChapterMark, string){
		"the last commit": func(m *ChapterMark, run string) { m.Head += run },
		"the branch":      func(m *ChapterMark, run string) { m.Branch += run },
	} {
		for _, run := range []string{"; touch pwned;", "$(touch pwned)", "'; touch pwned; '"} {
			dir := gitRepo(t)
			runs(t, dir, "echo own > user.txt")
			said, err := pausedOnce(t, dir, "echo by > first.txt; git add first.txt; git commit -qm its -- first.txt", "true", "echo by > second.txt", "true", func(s *SagaState) {
				mark := s.Chapters[0].Mark
				set(mark, run)
				// Whoever writes such a mark can write what goes with it as well.
				place, err := commandCheckpointer{ctx: context.Background(), runner: realRunner{}}.place(dir, mark)
				if err != nil {
					t.Fatal(err)
				}
				if place != "" {
					mark.Ended = place
				}
				if err := os.Remove(filepath.Join(dir, "pwned")); err == nil {
					t.Errorf("%s, %s: it was run", name, run)
				}
			})
			if got := readFile(t, dir, "pwned"); got != "<missing>" {
				t.Errorf("%s, %s: it was run. It ends with %v, and says %q", name, run, err, said)
			}
		}
	}
}

// What git ignored when a chapter went on stays through every attempt after that one, in a
// sparse checkout too.
func TestWhatGitIgnoredWhenAChapterWentOnStays(t *testing.T) {
	t.Parallel()
	for name, sparse := range map[string]string{"all": "", "sparse": "; git sparse-checkout init --cone; git sparse-checkout set out"} {
		dir := gitRepo(t)
		runs(t, dir, "mkdir in out; echo x > in/x; echo x > out/x; git add .; git commit -qm two"+sparse)
		var state *SagaState
		const first = "echo '*.log' > .gitignore; mkdir -p in; echo '*.tmp' > in/.gitignore; echo by > made.txt"
		said, err := pausedOnce(t, dir, first, "echo mine > own.log; echo mine > in/own.tmp; echo mine > out/own.tmp", "rm .gitignore in/.gitignore; echo by > second.log", "false", nil)
		if err == nil {
			t.Fatalf("%s: the gate passed", name)
		}
		if strings.Contains(said, "yours") {
			t.Errorf("%s: it says %q", name, said)
		}
		if state, err = ParseSagaMarkdown(readFile(t, dir, sagaArtifactName)); err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Out: &out, Detector: noGates{}, Worker: &worksAgain{do: []func() error{
			func() error { runs(t, dir, "echo by > third.txt"); return nil },
		}}}
		if err := runner.RunChapter(context.Background(), dir, state, 0); err != nil {
			t.Fatal(err)
		}
		for file, want := range map[string]string{"own.log": "mine\n", "in/own.tmp": "mine\n", "made.txt": "<missing>", "second.log": "<missing>", "out/own.tmp": "mine\n", ".gitignore": "<missing>"} {
			if got := readFile(t, dir, file); got != want {
				t.Errorf("%s: %s is %q, not %q", name, file, got, want)
			}
		}
		if got := committed(t, dir); got != "third.txt" {
			t.Errorf("%s: the commit has %s, and it says %q", name, got, out.String())
		}
		extra, _ := filepath.Glob(filepath.Join(dir, ".git", "kolk*"))
		if left := gitOut(t, dir, "ls-files", "--others", "--exclude-standard"); left != "in/own.tmp\nout/own.tmp\nown.log\n" || len(extra) > 0 {
			t.Errorf("%s: there is %q, and in the repository %q", name, left, extra)
		}
	}
}

// What the person does to a new file of theirs while a chapter waits stays, also when the
// chapter has staged that file.
func TestAChapterGoesOnAroundANewFileOfThePersons(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ before, chapter, between string }{
		"announced, and edited":           {"echo own > own.txt; git add -N own.txt", "git add -A", "echo more >> own.txt"},
		"staged and deleted, made anew":   {"echo one > own.txt; git add own.txt; rm own.txt", "true", "echo own > own.txt"},
		"not in git, staged, and edited":  {"echo own > own.txt", "git add -A", "echo more >> own.txt"},
		"not in git, staged, and removed": {"echo own > own.txt", "git add -A", "rm own.txt"},
	} {
		for _, gate := range []string{"true", "false"} {
			dir, without := gitRepo(t), gitRepo(t)
			runs(t, dir, c.before)
			runs(t, without, c.before+"; "+c.between)
			said, err := pausedOnce(t, dir, "echo by > first.txt; "+c.chapter, c.between, "echo by > second.txt", gate, nil)
			if (err == nil) != (gate == "true") || !strings.Contains(said, "goes on") {
				t.Fatalf("%s: it ends with %v, and says %q", name, err, said)
			}
			if gate == "true" {
				if got := committed(t, dir); got != "first.txt second.txt" {
					t.Errorf("%s: the commit has %s", name, got)
				}
			}
			got, want := tree(t, dir, "first.txt", "second.txt"), tree(t, without)
			if gate == "true" && strings.HasPrefix(name, "announced") {
				// It is staged, as the chapter left it.
				got, want = readFile(t, dir, "own.txt"), "own\nmore\n"
			}
			if got != want {
				t.Errorf("%s, %s: there was\n%s\nand is\n%s", name, gate, want, got)
			}
		}
	}
}
