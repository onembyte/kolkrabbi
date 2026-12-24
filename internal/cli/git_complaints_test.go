package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// complainingRepo is a repository in which git warns before every answer.
func complainingRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "kept.txt"), []byte("one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "init --quiet --initial-branch=main && git config user.email t@example.invalid && git config user.name T && git add -A && git commit --quiet -m first")
	gitIn(t, dir, "config core.fsyncObjectFiles true")
	return dir
}

func gitIn(t *testing.T, dir, command string) {
	t.Helper()
	cmd := exec.Command("sh", "-c", "git "+command)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v: %s", command, err, out)
	}
}

func TestWhatGitComplainsAboutIsNoUncommittedFile(t *testing.T) {
	t.Parallel()
	dir := complainingRepo(t)
	if files := uncommittedFiles(dir)(context.Background()); len(files) != 0 {
		t.Errorf("a clean tree has %q", files)
	}
	if err := os.WriteFile(filepath.Join(dir, "kept.txt"), []byte("two\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if files := uncommittedFiles(dir)(context.Background()); !slices.Equal(files, []string{"kept.txt"}) {
		t.Errorf("the changed files are %q", files)
	}
}

// Its first complaint would be "a diff", and a model would be asked to describe it.
func TestWhatGitComplainsAboutIsNoStagedChange(t *testing.T) {
	t.Parallel()
	dir := complainingRepo(t)
	if diff, err := stagedDiff(context.Background(), dir); err != nil || diff != "" {
		t.Errorf("with nothing staged the diff is %q, %v", diff, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "kept.txt"), []byte("two\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add -A")
	diff, err := stagedDiff(context.Background(), dir)
	if err != nil || !strings.HasPrefix(diff, "diff --git ") || !strings.Contains(diff, "+two") {
		t.Errorf("the staged diff is %q, %v", diff, err)
	}
	if _, err := stagedDiff(context.Background(), t.TempDir()); err == nil {
		t.Error("a folder without a repository has a staged diff")
	}
}

// Kolk sends a model 24 KB of it at most, so it does not hold all of a large one.
func TestALargeStagedDiffIsReadInPart(t *testing.T) {
	t.Parallel()
	dir := complainingRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "kept.txt"), []byte(strings.Repeat("a line of the change\n", 200_000)), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add -A")
	diff, err := stagedDiff(context.Background(), dir)
	if err != nil || len(diff) <= maxDraftDiffBytes || len(diff) > 1<<20 {
		t.Errorf("%d bytes of the diff are read, %v", len(diff), err)
	}
}

func TestTheBranchOfAPullRequestIsWhatGitAnswered(t *testing.T) {
	t.Parallel()
	dir := complainingRepo(t)
	ask := answersIn(context.Background(), dir)
	if branch, ok := ask("git rev-parse --abbrev-ref HEAD"); !ok || branch != "main" {
		t.Errorf("the branch is %q, %v", branch, ok)
	}
	if log, ok := ask("git log --format=%h HEAD..HEAD"); !ok || log != "" {
		t.Errorf("no commits are %q, %v", log, ok)
	}
	if _, ok := ask("git rev-parse --abbrev-ref no-such-branch"); ok {
		t.Error("a branch that is not there has an answer")
	}
}

func TestTheSagaIsAnsweredWithoutTheComplaints(t *testing.T) {
	t.Parallel()
	dir := complainingRepo(t)
	runner := sagaCommandRunner{shell: shell.New()}
	result, err := runner.Answer(context.Background(), "git ls-files", dir)
	if err != nil || result.Output != "kept.txt\n" || result.Failure != "" || result.ExitCode != 0 {
		t.Errorf("the files are %+v, %v", result, err)
	}
	result, err = runner.Answer(context.Background(), "git cat-file -e no-such-commit", dir)
	if err != nil || result.Output != "" || result.Failure == "" || result.ExitCode == 0 || !strings.Contains(result.Said, "no-such-commit") {
		t.Errorf("a command that fails gives %+v, %v", result, err)
	}
	// A gate is shown to the model as a person would see it.
	result, err = runner.Run(context.Background(), "echo out; echo complaint >&2", dir)
	if err != nil || result.Output != "out\ncomplaint\n" {
		t.Errorf("a gate says %q, %v", result.Output, err)
	}
}
