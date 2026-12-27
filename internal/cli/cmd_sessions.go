package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/continuity"
	"github.com/onembyte/kolkrabbi/internal/local"
	"github.com/onembyte/kolkrabbi/internal/session"
	"github.com/onembyte/kolkrabbi/internal/stats"
)

func (a *app) runSessions(_ context.Context, args []string) error {
	d, err := a.resolve()
	if err != nil {
		return err
	}
	sdir := d.Sessions()

	// --all widens every listing back to the machine. It is accepted anywhere
	// in the arguments because it is a modifier, not a subcommand.
	everywhere := false
	filtered := args[:0:0]
	for _, arg := range args {
		if arg == "--all" {
			everywhere = true
			continue
		}
		filtered = append(filtered, arg)
	}
	args = filtered

	if len(args) > 0 {
		switch args[0] {
		case "rm":
			if len(args) < 2 {
				return usagef("usage: kolk sessions rm <id>")
			}
			if err := refuseExtra("kolk sessions rm", "<id>", args[1:], 1); err != nil {
				return err
			}
			if err := session.Delete(sdir, args[1]); err != nil {
				return err
			}
			fmt.Fprintf(a.stdout, "deleted session %s\n", args[1])
			return nil
		case "search":
			if len(args) < 2 {
				return usagef("usage: kolk sessions search <text>")
			}
			return a.searchSessions(sdir, strings.Join(args[1:], " "), everywhere)
		case "rename":
			if len(args) < 3 {
				return usagef("usage: kolk sessions rename <id> <title>")
			}
			return a.renameSession(sdir, args[1], strings.Join(args[2:], " "))
		case "fork":
			if len(args) < 2 {
				return usagef("usage: kolk sessions fork <id>")
			}
			if err := refuseExtra("kolk sessions fork", "<id>", args[1:], 1); err != nil {
				return err
			}
			return a.forkSession(sdir, args[1])
		case "export":
			if len(args) < 2 {
				return usagef("usage: kolk sessions export <id> [--json]")
			}
			asJSON := len(args) > 2 && args[2] == "--json"
			takes := 1
			if asJSON {
				takes = 2
			}
			if err := refuseExtra("kolk sessions export", "<id> [--json]", args[1:], takes); err != nil {
				return err
			}
			return a.exportSession(sdir, args[1], asJSON)
		case "clear":
			if err := refuseExtra("kolk sessions clear", "", args[1:], 0); err != nil {
				return err
			}
			if err := session.Clear(sdir); err != nil {
				return err
			}
			fmt.Fprintln(a.stdout, "all sessions deleted.")
			return nil
		default:
			return usagef("%s", usageLine("sessions"))
		}
	}

	all, err := session.List(sdir)
	if err != nil {
		return err
	}
	if len(all) == 0 {
		fmt.Fprintln(a.stdout, "no sessions yet.")
		return nil
	}
	all, elsewhere := scopeSessionsToFolder(all, everywhere)
	if len(all) == 0 {
		here, _ := os.Getwd()
		fmt.Fprintf(a.stdout, "no sessions started in %s.\n", here)
		reportSessionsElsewhere(a.stdout, elsewhere)
		return nil
	}
	wanted := make(map[string]bool, len(all))
	for _, s := range all {
		wanted[s.ID] = true
	}
	// One read for the whole listing, and only for the sessions being shown:
	// stats.jsonl holds every session's calls together, so asking per card
	// would re-read the same file once per card.
	costs, err := stats.CostForSessions(d.Data, wanted)
	if err != nil {
		costs = nil
	}
	for _, s := range all {
		fmt.Fprintf(a.stdout, "%-22s %s  %-32s msgs:%-4d %s%s%s\n",
			s.ID, s.UpdatedAt.Format("2006-01-02 15:04"), s.Model, s.MessageCount,
			sessionCost(costs, s.ID), snapshotSize(sdir, s.ID), s.Title)
	}
	a.reportBlockedSessions(sdir)
	a.warnAboutSharedCheckouts(sdir)
	reportSessionsElsewhere(a.stdout, elsewhere)
	fmt.Fprintln(a.stdout, "\nresume the latest with `kolk -r`, or a specific one with `kolk -s <id>`")
	return nil
}

// scopeSessionsToFolder keeps the sessions that belong to where you are
// standing: started in this directory, or anywhere beneath it.
//
// `kolk sessions` is the command you run to decide which conversation to open,
// and the answer is almost always one from this project. A global list makes
// the useful rows harder to find on a machine that has been used for a while,
// so the folder is the default and `--all` is the way to see everything.
//
// A session written before Session.CWD existed has no directory and cannot be
// attributed to one. Those are counted rather than shown, and named in a line
// that says how to see them: hiding them silently would lose them.
func scopeSessionsToFolder(all []session.Meta, everywhere bool) (kept []session.Meta, elsewhere int) {
	if everywhere {
		return all, 0
	}
	here, err := os.Getwd()
	if err != nil {
		// Without a working directory there is no folder to scope to, and a
		// list that silently showed nothing would be worse than a wide one.
		return all, 0
	}
	if resolved, err := filepath.EvalSymlinks(here); err == nil {
		here = resolved
	}
	for _, candidate := range all {
		if sessionIsUnder(candidate.CWD, here) {
			kept = append(kept, candidate)
			continue
		}
		elsewhere++
	}
	return kept, elsewhere
}

// sessionIsUnder reports whether a session's directory is this one or inside
// it. Comparison is on cleaned, symlink-resolved paths and on whole path
// segments, so /repo does not match /repo-two.
func sessionIsUnder(cwd, root string) bool {
	if strings.TrimSpace(cwd) == "" {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(cwd); err == nil {
		cwd = resolved
	}
	cwd = filepath.Clean(cwd)
	root = filepath.Clean(root)
	if cwd == root {
		return true
	}
	relative, err := filepath.Rel(root, cwd)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func reportSessionsElsewhere(out io.Writer, elsewhere int) {
	if elsewhere == 0 {
		return
	}
	noun := "sessions"
	if elsewhere == 1 {
		noun = "session"
	}
	fmt.Fprintf(out, "\n%d %s started in other folders (or before kolk recorded one) — `kolk sessions --all` lists every one\n", elsewhere, noun)
}

// searchSessions matches a phrase against titles and message content, which is
// how a session is actually remembered: by what was said in it, not by its id.
func (a *app) searchSessions(dir, phrase string, everywhere bool) error {
	all, err := session.List(dir)
	if err != nil {
		return err
	}
	all, elsewhere := scopeSessionsToFolder(all, everywhere)
	needle := strings.ToLower(strings.TrimSpace(phrase))
	matched := 0
	for _, candidate := range all {
		if !sessionMatches(dir, candidate, needle) {
			continue
		}
		matched++
		fmt.Fprintf(a.stdout, "%-22s %s  %-32s msgs:%-4d %s\n",
			candidate.ID, candidate.UpdatedAt.Format("2006-01-02 15:04"),
			candidate.Model, candidate.MessageCount, candidate.Title)
	}
	if matched == 0 {
		fmt.Fprintf(a.stdout, "no session matches %q\n", phrase)
	}
	reportSessionsElsewhere(a.stdout, elsewhere)
	return nil
}

// sessionMatches asks the header first and the transcript only if it must.
//
// A title is what a session is usually remembered by, and it is already in
// hand; decoding a megabyte of messages for a session whose title already
// matched is work nobody asked for (OPTIMIZATION_PLAN.md O6). A session that
// cannot be decoded simply does not match on its text.
func sessionMatches(dir string, m session.Meta, needle string) bool {
	if strings.Contains(strings.ToLower(m.Title), needle) {
		return true
	}
	if m.MessageCount == 0 {
		return false
	}
	loaded, err := session.Load(dir, m.ID)
	if err != nil {
		return false
	}
	for _, message := range loaded.Messages {
		if strings.Contains(strings.ToLower(message.Content), needle) {
			return true
		}
	}
	return false
}

func (a *app) renameSession(dir, id, title string) error {
	loaded, err := loadSession(dir, id)
	if err != nil {
		return err
	}
	loaded.SetTitle(title)
	if err := loaded.Save(); err != nil {
		return err
	}
	fmt.Fprintf(a.stdout, "renamed %s to %q\n", id, title)
	return nil
}

// forkSession copies a session's history into a new one. The original is never
// touched: forking exists precisely so an experiment cannot damage the history
// it started from.
func (a *app) forkSession(dir, id string) error {
	source, err := loadSession(dir, id)
	if err != nil {
		return err
	}
	fork := session.New(dir, source.Model)
	fork.Title = source.Title + " (fork)"
	fork.SetMessages(source.GetMessages())
	archives, err := source.CompactionHistory()
	if err != nil {
		return err
	}
	paths := make(map[string]string, len(archives))
	for _, archive := range archives {
		path, err := fork.ArchiveMessages(archive.Messages)
		if err != nil {
			return err
		}
		paths[archive.Path] = path
	}
	fork.Executions, err = source.ExecutionHistory()
	if err != nil {
		return err
	}
	for i := range fork.Executions {
		run := &fork.Executions[i]
		// A fork retains evidence, not ownership of the source's unfinished work.
		if run.Phase != "done" {
			run.Phase = "stopped"
		}
		run.LastPause = nil
		tasks := []*continuity.Task{&run.Main}
		for j := range run.Tasks {
			tasks = append(tasks, &run.Tasks[j])
		}
		for _, task := range tasks {
			for k, path := range task.Archives {
				if paths[path] == "" {
					return fmt.Errorf("task history archive is missing: %s", path)
				}
				task.Archives[k] = paths[path]
			}
		}
	}
	if err := fork.Save(); err != nil {
		return err
	}
	fmt.Fprintf(a.stdout, "forked %s into %s\n", id, fork.ID)
	fmt.Fprintf(a.stdout, "resume it with: kolk -s %s\n", fork.ID)
	return nil
}

// storedRecord is a session as it is stored, and no more: it has none of the session's methods. Go
// would write each of them once more for the type that embeds it, some 20 KB of the program.
type storedRecord session.Session

// fullExport is what --json writes: the record, and after it what is kept beside the session.
type fullExport struct {
	*storedRecord
	Compactions []session.ConversationArchive `json:"compactions,omitempty"`
	Unreadable  []string                      `json:"unreadable_compactions,omitempty"`
	Journals    []string                      `json:"unreadable_executions,omitempty"`
}

// exportSession writes a session out for a human or for another tool. Markdown
// elides tool bodies, which are the bulk of a coding session and the least
// readable part of it; --json is the stored record, unaltered.
func (a *app) exportSession(dir, id string, asJSON bool) error {
	loaded, err := loadSession(dir, id)
	if err != nil {
		return err
	}
	if asJSON {
		// Include archived child history only for the explicit full export.
		// Normal saves keep these immutable records out of the hot session file.
		history, badJournals := loaded.ExecutionHistoryReadable()
		loaded.Executions = history
		var journals []string
		for _, err := range badJournals {
			journals = append(journals, err.Error())
		}
		// Every archive that can be read, and each one that cannot, named: one
		// damaged record must not withhold all the others from the full export.
		archives, unreadable := loaded.CompactionHistoryReadable()
		var missing []string
		for _, err := range unreadable {
			missing = append(missing, err.Error())
		}
		encoded, err := json.MarshalIndent(fullExport{(*storedRecord)(loaded), archives, missing, journals}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintf(a.stdout, "%s\n", encoded)
		if len(missing) > 0 {
			fmt.Fprintf(a.stderr, "warning: %d compaction archive(s) could not be read; the export names them under unreadable_compactions\n", len(missing))
		}
		if len(journals) > 0 {
			fmt.Fprintf(a.stderr, "warning: %d task journal(s) could not be read; the export names them under unreadable_executions\n", len(journals))
		}
		return nil
	}
	fmt.Fprintf(a.stdout, "# %s\n\n", loaded.Title)
	fmt.Fprintf(a.stdout, "_%s · %s · %d messages_\n\n",
		loaded.ID, loaded.Model, len(loaded.Messages))
	// This is the conversation as it stands. What compaction replaced, of it
	// or of an agent's context, is said here with where it is, so the export
	// does not look whole.
	a.noteCompactions(loaded)
	for _, message := range loaded.Messages {
		switch {
		case message.Role == "tool":
			fmt.Fprintf(a.stdout, "> tool result elided (%d chars)\n\n", len(message.Content))
		case len(message.ToolCalls) > 0:
			names := make([]string, 0, len(message.ToolCalls))
			for _, call := range message.ToolCalls {
				names = append(names, call.Function.Name)
			}
			fmt.Fprintf(a.stdout, "**%s** ran: %s\n\n", message.Role, strings.Join(names, ", "))
		case strings.TrimSpace(message.Content) != "":
			fmt.Fprintf(a.stdout, "**%s**\n\n%s\n\n", message.Role, message.Content)
		}
	}
	return nil
}

// noteCompactions tells a Markdown export's reader what compaction set aside.
// An agent's archive is one a task's journal names; the rest shortened the
// conversation printed below.
func (a *app) noteCompactions(loaded *session.Session) {
	archives, unreadable := loaded.CompactionHistoryReadable()
	runs, badJournals := loaded.ExecutionHistoryReadable()
	if len(badJournals) > 0 {
		// Whose each archive is lives in the task journals; without them all
		// that can honestly be said is how many there are.
		if len(archives) > 0 {
			fmt.Fprintf(a.stdout, "_%d compaction archive(s); the task journals could not be read, so which were this conversation's and which an agent's is unknown; `kolk sessions export %s --json` includes them._\n\n", len(archives), loaded.ID)
		}
		if len(unreadable) > 0 {
			fmt.Fprintf(a.stdout, "_%d compaction archive(s) could not be read (%v)._\n\n", len(unreadable), unreadable[0])
		}
		return
	}
	agents := map[string]bool{}
	for _, run := range runs {
		for _, task := range run.Tasks {
			for _, path := range task.Archives {
				agents[path] = true
			}
		}
	}
	main, agent := 0, 0
	for _, archive := range archives {
		if agents[archive.Path] {
			agent++
		} else {
			main++
		}
	}
	if main > 0 {
		fmt.Fprintf(a.stdout, "_Compaction shortened this conversation %d time(s); `kolk sessions export %s --json` includes every earlier message._\n\n", main, loaded.ID)
	}
	if agent > 0 {
		fmt.Fprintf(a.stdout, "_Agents in this session compacted their context %d time(s); `kolk sessions export %s --json` includes their full history._\n\n", agent, loaded.ID)
	}
	if len(unreadable) > 0 {
		fmt.Fprintf(a.stdout, "_%d compaction archive(s) could not be read (%v); `kolk sessions export %s --json` names them and includes the rest._\n\n", len(unreadable), unreadable[0], loaded.ID)
	}
}

// loadSession reads one session by id, reporting a missing one as the ordinary
// mistake it is rather than as a filesystem error with a path in it.
func loadSession(dir, id string) (*session.Session, error) {
	loaded, err := session.Load(dir, id)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("no session %q; `kolk sessions` lists them", id)
	}
	if err != nil {
		return nil, err
	}
	return loaded, nil
}

// snapshotSize reports what this session's whole-tree snapshots are costing on
// disk, and reports nothing when there are none.
//
// A per-turn snapshot layer is the first thing to suspect when a data directory
// grows and the last thing anyone would guess, so it is worth a column. It is
// worth a column only when it exists: a row of "snap:0B" on every session
// teaches people to stop reading the line.
//
// One stat decides that, before any walking. Most sessions have no store, and a
// listing that walked a directory per session would be the second time a
// convenience made this command slow.
func snapshotSize(dir, id string) string {
	store := filepath.Join(dir, id+".ckpt", "shadow.git")
	if info, err := os.Stat(store); err != nil || !info.IsDir() {
		return ""
	}
	var total int64
	err := filepath.WalkDir(store, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil //nolint:nilerr // an unreadable entry costs its own size, not the total
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	if err != nil {
		return ""
	}
	return "snap:" + local.HumanBytes(uint64(total)) + " "
}

// warnAboutSharedCheckouts says once when live sessions overlap.
//
// Item 27 does not refuse two terminals in one repository — people do that on
// purpose. What it refuses is silence: a turn's snapshots cover the whole tree,
// so what the other session did while the turn ran counts as the turn's and goes
// with its `/undo`, and that is a thing to be told rather than to discover.
//
// It is best-effort. A listing that failed because liveness could not be read
// would trade a useful command for a warning nobody asked for.
func (a *app) warnAboutSharedCheckouts(dir string) {
	cards, err := session.Overview(dir)
	if err != nil {
		return
	}
	for _, shared := range session.SharedCheckouts(cards) {
		fmt.Fprintf(a.stdout, "\n! %d live sessions are working in the same directory (%s): %s\n",
			len(shared.Sessions), shared.Dir, strings.Join(shared.Sessions, ", "))
		fmt.Fprintln(a.stdout, "  they will edit each other's files, and an /undo in one takes back what the other did while that turn ran.")
	}
}

// reportBlockedSessions says which live sessions have stopped and are waiting
// for a person.
//
// A blocked session is not slow, it has stopped, and it stays stopped until
// somebody answers — which is why item 27 calls this the decisive field on a
// card. Only live sessions are read, and only the tail of each journal: I27.2
// made this listing cheap on purpose and a full decode per session would undo
// it.
func (a *app) reportBlockedSessions(dir string) {
	cards, err := session.Overview(dir)
	if err != nil {
		return
	}
	for _, card := range cards {
		if card.State != session.StateLive {
			continue
		}
		blocked, waiting := session.BlockedOn(dir, card.ID)
		if !waiting {
			continue
		}
		fmt.Fprintf(a.stdout, "\n… %s is waiting for you: %s\n", card.Name(), blocked.Tool)
		if detail := strings.TrimSpace(blocked.Detail); detail != "" {
			// One line is what a listing can spare.
			line, _, _ := strings.Cut(detail, "\n")
			fmt.Fprintf(a.stdout, "  %s\n", line)
		}
		fmt.Fprintf(a.stdout, "  resume it with `kolk -s %s` to answer.\n", card.ID)
	}
}

// sessionCost is what a session has spent, when anything is recorded for it.
//
// Cost is a number people act on: a session that has quietly spent four dollars
// is one somebody stops or looks into. Item 23 keeps it measured and never a
// gate, and this is the measured half.
//
// A session with no recorded calls prints nothing rather than "$0.00", because
// "nothing recorded" and "ran free" are different facts and only the second is
// worth a column. A free session that did run prints $0.00 on purpose.
func sessionCost(costs map[string]float64, id string) string {
	cost, recorded := costs[id]
	if !recorded {
		return ""
	}
	return fmt.Sprintf("$%.2f ", cost)
}
