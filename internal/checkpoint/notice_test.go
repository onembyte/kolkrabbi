package checkpoint

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// Git says more than one thing when it fails, and the reason is seldom the first line. The
// texts are git's own.
func TestTheReasonIsWhatGitFailedOn(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ said, want string }{
		"one line": {
			"checkpoint: staging the snapshot: exit status 128: fatal: Unable to create '/s/index.lock': File exists.",
			"Unable to create '/s/index.lock': File exists",
		},
		"a warning first": {
			"checkpoint: staging the snapshot: exit status 128: warning: core.fsyncObjectFiles is deprecated; use core.fsync instead\nfatal: write error: No space left on device",
			"write error: No space left on device",
		},
		"an error, and what follows from it": {
			"checkpoint: staging the snapshot: exit status 128: warning: something\nerror: insufficient permission for adding an object to repository database .git/objects\nerror: a.txt: failed to insert into database\nfatal: adding files failed",
			"insufficient permission for adding an object to repository database .git/objects",
		},
		"advice after it": {
			"checkpoint: recording the snapshot: exit status 128: fatal: Unable to create '/s/index.lock': File exists.\n\nAnother git process seems to be running in this repository, e.g.\nan editor opened by 'git commit'.",
			"Unable to create '/s/index.lock': File exists",
		},
		"nothing that git calls an error": {
			"checkpoint: staging the snapshot: exit status 1: warning: could not open directory 'data/': Permission denied",
			"staging the snapshot: exit status 1: warning: could not open directory 'data/': Permission denied",
		},
		"no words of git": {"checkpoint: /home/me is not a git repository", "/home/me is not a git repository"},
		"a file with such a name": {
			"checkpoint: staging the snapshot: exit status 128: error: open(\"fatal: x\"): Permission denied\nfatal: adding files failed",
			"open(\"fatal: x\"): Permission denied",
		},
	} {
		if got := reasonOf(errors.New(c.said)); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", name, got, c.want)
		}
	}
}

func TestTheNoticeSaysWhyTheSnapshotsStopped(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	store.EndTurn(context.Background())
	if store.Notice() != "" {
		t.Fatalf("no snapshots: %s", store.Notice())
	}
	// Git complains about the setting with every command. The lock is what it fails on.
	does(t, store.shadow.dir, "GIT_DIR=. git config core.fsyncObjectFiles true")
	write(t, store.shadow.dir, "index.lock", "")
	write(t, project, "new.txt", "new\n")
	store.BeginTurn(context.Background())

	notice := store.Notice()
	if !strings.Contains(notice, "index.lock") || !strings.Contains(notice, filepath.Base(store.dir)) {
		t.Errorf("it does not say why: %q", notice)
	}
	if !strings.Contains(notice, "not what bash changes") {
		t.Errorf("it does not say what an undo cannot do now: %q", notice)
	}
	for _, noise := range []string{"fsyncObjectFiles", "exit status", "fatal:", "..", "\n"} {
		if strings.Contains(notice, noise) {
			t.Errorf("%q is in it: %q", noise, notice)
		}
	}
}
