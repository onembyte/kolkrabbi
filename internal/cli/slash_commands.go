package cli

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/session"
	"github.com/onembyte/kolkrabbi/internal/tui"
)

// slashRun answers one slash command; arg is what followed its name. It
// reports whether the session ends here.
type slashRun func(a *app, ctx context.Context, ag *engine.Agent, arg string) (ends bool)

// stays is a command that never ends the session.
func stays(run func(a *app, ctx context.Context, ag *engine.Agent, arg string)) slashRun {
	return func(a *app, ctx context.Context, ag *engine.Agent, arg string) bool {
		run(a, ctx, ag, arg)
		return false
	}
}

// reports is a command that takes words and can fail; its failure is printed
// after label.
func reports(label string, run func(a *app, ctx context.Context, args []string) error) slashRun {
	return stays(func(a *app, ctx context.Context, _ *engine.Agent, arg string) {
		if err := run(a, ctx, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "%s: %v\n", label, err)
		}
	})
}

// thenSignIn ends the session after a command that armed a sign-in, so the
// provider CLI gets a terminal nobody else is reading; finishSession signs in
// and comes back.
func thenSignIn(run slashRun) slashRun {
	return func(a *app, ctx context.Context, ag *engine.Agent, arg string) bool {
		return run(a, ctx, ag, arg) || a.pendingLogin != nil
	}
}

// setsTier is a permission tier typed as a command of its own.
func setsTier(tier string) slashRun {
	return stays(func(a *app, _ context.Context, ag *engine.Agent, _ string) { a.setPermission(ag, tier) })
}

func slashExit(*app, context.Context, *engine.Agent, string) bool { return true }

func (a *app) slashCommit(ctx context.Context, ag *engine.Agent, _ string) {
	a.runCommitDraft(ctx, ag)
}

func (a *app) slashPullRequest(ctx context.Context, ag *engine.Agent, _ string) {
	a.runPullRequestDraft(ctx, ag)
}

func (a *app) slashDoctor(ctx context.Context, _ *engine.Agent, _ string) {
	if err := a.runDoctor(ctx, nil); err != nil {
		fmt.Fprintln(a.stdout, err)
	}
}

func (a *app) slashMCP(ctx context.Context, ag *engine.Agent, arg string) {
	if err := a.runMCP(ctx, ag, arg); err != nil {
		fmt.Fprintln(a.stdout, err)
	}
}

func (a *app) slashTheme(_ context.Context, _ *engine.Agent, arg string) {
	if arg == "" {
		fmt.Fprintf(a.stdout, "theme: %s (%s)\n", tui.ActiveTheme(), strings.Join(tui.Themes(), "|"))
		return
	}
	if err := tui.SetTheme(arg); err != nil {
		fmt.Fprintln(a.stdout, err)
		return
	}
	fmt.Fprintf(a.stdout, "theme: %s for this session; `/config set theme %s` keeps it\n", tui.ActiveTheme(), tui.ActiveTheme())
}

func (a *app) slashResume(ctx context.Context, ag *engine.Agent, arg string) {
	switch arg {
	case "":
		a.resumeNow(ctx, ag)
	case "discard":
		if ag.DiscardPending() {
			fmt.Fprintln(a.stdout, "◆ pending request abandoned; files, saved worktrees and history are retained")
		} else {
			fmt.Fprintln(a.stdout, "nothing is waiting to be abandoned")
		}
	default:
		fmt.Fprintln(a.stdout, "usage: /resume [discard]")
	}
}

func (a *app) slashHelp(context.Context, *engine.Agent, string) {
	printSlashHelp(a.stdout)
	// Listed after the built-ins and marked, so a reader can tell what came
	// from this machine's files from what kolk ships.
	for _, command := range a.markdownCommands() {
		summary := command.Description
		if summary == "" {
			summary = "from " + command.Source
		}
		fmt.Fprintf(a.stdout, "%-42s %s\n", "/"+command.Name, summary)
	}
	fmt.Fprintln(a.stdout, "\nIn the TUI, bare commands with choices open a searchable picker; type to filter, ↑/↓ navigate, Enter choose, Esc cancel.")
	fmt.Fprintln(a.stdout, "Keys: ↑ last message · Shift+Enter newline · Ctrl+C clear input (twice exits)")
}

func (a *app) slashMode(ctx context.Context, ag *engine.Agent, arg string) {
	if arg == "" {
		fmt.Fprintf(a.stdout, "mode: %s (chat|code|agent)\n", ag.Mode)
		return
	}
	// A provider CLI owns its own tool loop, so the tool set and the
	// permission mode it should run under are flags on its process — which
	// replays no argv. Mode is part of that contract, exactly like effort:
	// a change means a new process.
	//
	// Agent mode is no longer refused here. It used to be, for every plan
	// connector at once, on the grounds that the vendor schedules its own
	// subagents — but the vendor's scheduler is off (its Task tool is not
	// in the tool set), and kolk's agent mode spawns kolk's own children,
	// which kolk starts and can stop. Whether a given connector is ready
	// is the adapter's question, not this one's: both shipped plan
	// adapters accept agent mode, and any connector-specific startup
	// error surfaces from the restart below.
	if plan, ok := ag.SessionBackend().(*verifyingBackend); ok {
		if err := ag.SetMode(arg); err != nil {
			fmt.Fprintln(a.stdout, err)
			return
		}
		fmt.Fprintf(a.stdout, "mode: %s\n", ag.Mode)
		if plan.mode != ag.Mode {
			model, connector := plan.plan.Model, plan.plan.Connector
			label, err := a.switchModel(ctx, ag, model)
			if err != nil {
				fmt.Fprintf(a.stdout, "could not restart %s in %s mode: %v\n", connector, ag.Mode, err)
				fmt.Fprintf(a.stdout, "  re-run /model %s to retry\n", model)
				return
			}
			fmt.Fprintf(a.stdout, "%s restarted in %s mode (%s)\n", connector, ag.Mode, label)
		}
		a.reportAgentLane(ag)
		return
	}
	if err := ag.SetMode(arg); err != nil {
		fmt.Fprintln(a.stdout, err)
	} else {
		fmt.Fprintf(a.stdout, "mode: %s\n", ag.Mode)
		a.reportAgentLane(ag)
	}
}

func (a *app) slashEffort(ctx context.Context, ag *engine.Agent, arg string) {
	if arg == "" {
		fmt.Fprintf(a.stdout, "effort: %s (low|medium|high|max|ultra)\n", ag.Effort)
		return
	}
	if err := ag.SetEffort(arg); err != nil {
		fmt.Fprintln(a.stdout, err)
		return
	}
	if ag.Sess != nil {
		ag.Sess.SetEffort(ag.Effort)
	}
	m := ag.ModelForEffort(ag.Effort)
	fmt.Fprintf(a.stdout, "effort: %s → %s\n", ag.Effort, m)
	// A provider CLI is started with its effort and replays no argv, so a
	// new level means a new process. The restart is the dial's job, not a
	// second command the user has to remember.
	if plan, ok := ag.SessionBackend().(*verifyingBackend); ok {
		if plan.effort == ag.Effort {
			return
		}
		model, connector := plan.plan.Model, plan.plan.Connector
		label, err := a.switchModel(ctx, ag, model)
		if err != nil {
			fmt.Fprintf(a.stdout, "could not restart %s at %s effort: %v\n", connector, ag.Effort, err)
			fmt.Fprintf(a.stdout, "  re-run /model %s to retry\n", model)
			return
		}
		fmt.Fprintf(a.stdout, "%s restarted at %s effort (%s)\n", connector, ag.Effort, label)
	}
}

func (a *app) slashRate(_ context.Context, ag *engine.Agent, arg string) {
	n, err := strconv.Atoi(arg)
	if err != nil {
		fmt.Fprintln(a.stdout, "usage: /rate <1-5>")
		return
	}
	if err := ag.RateLast(n); err != nil {
		fmt.Fprintln(a.stdout, err)
	} else {
		// The one moment this machine's opinion of a model changes, so the
		// one moment the fold held for this process is wrong (O5).
		a.forgetRatings()
		fmt.Fprintf(a.stdout, "rated %d★ — see `/stats`\n", n)
	}
}

func (a *app) slashNew(ctx context.Context, ag *engine.Agent, _ string) {
	sess := session.New(a.dirs.Sessions(), ag.SessionModel())
	// The backend stays, so the connector answering for its model stays:
	// a new session on a plan is still on that plan.
	if ag.Sess != nil {
		sess.SetConnector(ag.Sess.ConnectorName())
	}
	// A nil interface when the store will not open, never a nil *Store
	// inside one: "checkpointing is not enabled" tests the interface.
	var ckpt engine.Checkpointer
	if store, err := checkpoint.Open(sess.CkptDir()); err == nil {
		// A new session in the same project gets its own store. The notice
		// is not reprinted: whatever the answer is here, the session this
		// one replaced already said it.
		store.UseShadow(ctx, projectRoot())
		ckpt = store
	}
	// In place, through the engine: goroutines still hold this agent (the
	// pause monitor, background discovery, the status line), and a
	// whole-struct overwrite raced every one of them.
	ag.ReplaceSession(sess, ckpt)
	// Rules someone scoped to the session end with it: those added with
	// /permissions for this session, and those kept at a prompt. Plan mode
	// is a mode, and /new keeps the mode: its refusals stay with the
	// instruction they enforce. What is stored for good is read again.
	a.sessionRules = nil
	a.applyRules(ag)
	// The live marker follows the session this process now runs.
	if a.sessionHold != nil {
		_ = a.sessionHold.Close()
		a.sessionHold = nil
	}
	if held, err := session.Hold(a.dirs.Sessions(), sess.ID); err == nil {
		a.sessionHold = held
	}
	fmt.Fprintf(a.stdout, "new session: %s\n", sess.ID)
	if a.inPlanMode() {
		fmt.Fprintln(a.stdout, "\033[2mplan mode is still on · /plan off to act\033[0m")
	}
}

func (a *app) slashSession(_ context.Context, ag *engine.Agent, _ string) {
	sessID := ""
	if ag.Sess != nil {
		sessID = ag.Sess.SessionID()
	}
	fmt.Fprintf(a.stdout, "id:    %s\nfile:  %s\n", sessID, a.dirs.Session(sessID))
	// Export is a command outside the session; this is where a person
	// looking for "this session" learns it exists.
	fmt.Fprintf(a.stdout, "export: kolk sessions export %s  (--json for the full record, compactions included)\n", sessID)
}

func (a *app) slashChanges(ctx context.Context, ag *engine.Agent, _ string) {
	if ag.Ckpt == nil {
		fmt.Fprintln(a.stdout, "checkpointing is not enabled.")
		return
	}
	ck, ok := ag.Ckpt.(*checkpoint.Store)
	if !ok {
		fmt.Fprintln(a.stdout, "checkpoint store not available.")
		return
	}
	a.printChanges(ctx, ck)
}

func (a *app) slashPlan(_ context.Context, ag *engine.Agent, arg string) {
	a.planMode(ag, arg)
}

func (a *app) slashDiff(ctx context.Context, ag *engine.Agent, arg string) {
	if ag.Ckpt == nil {
		fmt.Fprintln(a.stdout, "checkpointing is not enabled, so there is nothing to compare against.")
		return
	}
	store, ok := ag.Ckpt.(*checkpoint.Store)
	if !ok {
		fmt.Fprintln(a.stdout, "checkpoint store not available.")
		return
	}
	a.printSessionDiff(ctx, store, strings.TrimSpace(arg))
}

func (a *app) slashUndo(ctx context.Context, ag *engine.Agent, arg string) {
	// `/undo task <n>` takes back one writing subagent and leaves the rest
	// of the turn standing (A33.8). The bare form takes back the whole turn,
	// files and conversation together, and nothing that is not the turn's; with
	// `all` everything goes back to where the turn began.
	words := strings.Fields(arg)
	if len(words) > 0 && words[0] == "task" {
		a.undoTask(ctx, ag, strings.Join(words[1:], " "))
		return
	}
	all, understood := saysAll(words)
	if !understood {
		a.refuseWords("undo", arg)
		return
	}
	result, err := ag.Undo(ctx, all)
	if a.unknownEnd(err, "the last turn", "undo", " The conversation is as it was, too.") {
		return
	}
	if err != nil {
		fmt.Fprintf(a.stderr, "undo failed: %v\n", err)
		if done := slices.Concat(result.Files, result.Parted); len(done) > 0 {
			fmt.Fprintln(a.stderr, "some files were restored before it stopped; the conversation is unchanged.")
			for _, p := range done {
				fmt.Fprintln(a.stderr, "  "+shownName(p))
			}
		}
		return
	}
	if result.Finished && len(result.Files)+len(result.Kept) == 0 {
		fmt.Fprintln(a.stdout, "what the last undo left is as it was before the turn already.")
		return
	}
	if result.Messages == 0 && len(result.Files)+len(result.Parted)+len(result.Kept) == 0 {
		fmt.Fprintln(a.stdout, "nothing to undo.")
		return
	}
	if !result.Finished {
		fmt.Fprintf(a.stdout, "undid the last turn: %d messages", result.Messages)
	}
	switch {
	case result.Finished && len(result.Files) == 0:
		fmt.Fprintln(a.stdout, "no files restored.")
	case result.Finished:
		fmt.Fprintf(a.stdout, "put back what the last undo left, %d file(s) restored:\n", len(result.Files))
	case len(result.Files) > 0:
		fmt.Fprintf(a.stdout, ", %d file(s) restored:\n", len(result.Files))
	case len(result.Parted) > 0:
		fmt.Fprintln(a.stdout, ".")
	case len(result.Kept) > 0 || result.Unseen:
		fmt.Fprintln(a.stdout, ", no files restored.")
	default:
		fmt.Fprintln(a.stdout, ", no file changes.")
	}
	for _, p := range result.Files {
		fmt.Fprintln(a.stdout, "  "+shownName(p))
	}
	a.printLeft(result, "undo", all)
	if result.Unseen {
		a.printUnseen("that turn", "are as they were left, if there are any")
	}
}

// printUnseen says of turns that have no snapshot what nobody can know.
func (a *app) printUnseen(turns, and string) {
	fmt.Fprintf(a.stdout, "\033[2mnote: kolk has no snapshot of %s. Files that a command or another program changed then %s.\033[0m\n", turns, and)
}

func (a *app) slashRewind(ctx context.Context, ag *engine.Agent, arg string) {
	all, understood := saysAll(strings.Fields(arg))
	if !understood {
		a.refuseWords("rewind", arg)
		return
	}
	result, err := ag.Rewind(ctx, all)
	which := "the last turn"
	if result.After > 0 {
		which = "the last turn that may have changed files"
	}
	if a.unknownEnd(err, which, "rewind", "") {
		return
	}
	if err != nil {
		fmt.Fprintf(a.stderr, "rewind failed: %v\n", err)
		return
	}
	if result.Unseen {
		turns := "some turns"
		if result.Found && result.After == 0 {
			turns = "that turn"
		}
		defer a.printUnseen(turns, "are as they were left, if there are any")
	}
	if !result.Found {
		fmt.Fprintln(a.stdout, "nothing to rewind.")
		return
	}
	if len(result.Files)+len(result.Parted)+len(result.Kept) == 0 {
		fmt.Fprintln(a.stdout, "nothing to put back: the files of the last turn that changed any are as they were before it already.")
		if result.More {
			fmt.Fprintf(a.stdout, "`%s` again is for the turn before that one.\n", strings.TrimSpace("/rewind "+strings.ToLower(strings.TrimSpace(arg))))
		}
		return
	}
	if len(result.Files) > 0 {
		fmt.Fprintln(a.stdout, "restored:")
	}
	for _, p := range result.Files {
		fmt.Fprintln(a.stdout, "  "+shownName(p))
	}
	a.printLeft(result, "rewind", all)
	switch result.After {
	case 0:
		fmt.Fprintln(a.stdout, "\033[2mnote: files only — the conversation still describes these edits. /undo takes the turn out of it too.\033[0m")
	case 1:
		a.printTurnsAfter("1 turn")
	default:
		a.printTurnsAfter(fmt.Sprintf("%d turns", result.After))
	}
}

// printTurnsAfter says that the turn whose files are back is not the one that /undo
// is for.
func (a *app) printTurnsAfter(turns string) {
	fmt.Fprintf(a.stdout, "\033[2mnote: files only — the conversation still describes these edits, with %s after them. /undo takes out one turn at a time, the last one first.\033[0m\n", turns)
}

// saysAll reads what may follow /undo and /rewind: nothing, or "all".
func saysAll(words []string) (all, understood bool) {
	all = len(words) == 1 && strings.EqualFold(words[0], "all")
	return all, all || len(words) == 0
}

// printLeft names the files that have a later change still in them: first those the
// turn's own is out of, then those that were left alone, why, and what to say to
// have them back as well.
func (a *app) printLeft(result engine.UndoResult, command string, all bool) {
	if len(result.Parted) > 0 {
		fmt.Fprintln(a.stdout, "what the turn did is out of these, and what was changed after it is still there:")
	}
	for _, name := range result.Parted {
		fmt.Fprintln(a.stdout, "  "+shownName(name))
	}
	kept := maps.Clone(result.Kept)
	var lost []string
	for _, how := range []string{checkpoint.IgnoredDeleted, checkpoint.IgnoredChanged, checkpoint.IgnoredEarlier} {
		for _, name := range slices.Sorted(maps.Keys(result.Kept)) {
			if result.Kept[name] == how {
				lost = append(lost, shownName(name)+": "+how)
				delete(kept, name)
			}
		}
	}
	defer a.printLost(lost)
	if all {
		a.printKept("left as they are:", kept)
		return
	}
	a.printKept("left as they are, with what the turn did to them still in them:", kept)
	helps, mayNot := false, false
	for _, why := range kept {
		mayNot = mayNot || checkpoint.MayNot(why)
		helps = helps || why != checkpoint.RepositoryInside && !checkpoint.Settled(why) && !checkpoint.MayNot(why)
	}
	when := ""
	if mayNot && !helps {
		when = "once kolk may change them, "
	}
	if helps || mayNot {
		fmt.Fprintf(a.stdout, "\033[2mnote: %s`/%s all` puts everything back to where the turn began, your own changes too.\033[0m\n", when, command)
	}
}

// printLost names the files that no undo can put back. A build can change hundreds.
func (a *app) printLost(lost []string) {
	if len(lost) == 0 {
		return
	}
	fmt.Fprintln(a.stdout, "not put back, because git ignores them and kolk has no copy:")
	for i, line := range lost {
		if i == 10 && len(lost) > 11 {
			more := strconv.Itoa(len(lost) - i)
			if len(lost) >= checkpoint.MaxIgnored { // no more were noted
				more = "many"
			}
			fmt.Fprintf(a.stdout, "  and %s more\n", more)
			return
		}
		fmt.Fprintln(a.stdout, "  "+line)
	}
}

// printKept names the files an undo left alone, and why. When more than ten in a folder
// came from elsewhere, or may not be changed, the folder stands for them.
func (a *app) printKept(heading string, kept map[string]string) {
	if len(kept) > 0 {
		fmt.Fprintln(a.stdout, heading)
	}
	many := map[[2]string]int{} // by the folder and why
	for name, why := range kept {
		if folder, _, _ := strings.Cut(name, "/"); why == checkpoint.Elsewhere || why == checkpoint.Locked {
			many[[2]string{folder, why}]++
		}
	}
	for _, name := range slices.Sorted(maps.Keys(kept)) {
		shown := shownName(name)
		folder, _, _ := strings.Cut(name, "/")
		of := [2]string{folder, kept[name]}
		if many[of] < 0 { // said already
			continue
		}
		if many[of] > 10 {
			shown = fmt.Sprintf("%s (%d files)", shownName(folder+"/"), many[of])
			many[of] = -1
		}
		fmt.Fprintf(a.stdout, "  %s: %s\n", shown, kept[name])
	}
}

// unknownEnd answers for a turn that cannot be told from what the person did
// after it, and reports whether err was that. Taking all of it back is theirs to
// say, so the answer names what would go and how to say it.
func (a *app) unknownEnd(err error, turn, command, untouched string) bool {
	var unknown *checkpoint.UnknownEnd
	if !errors.As(err, &unknown) {
		return false
	}
	fmt.Fprintf(a.stderr, "kolk does not know when %s ended, so it cannot tell what the turn changed from what you changed. Nothing was touched.%s\n", turn, untouched)
	fmt.Fprintln(a.stderr, "not as they were when the turn began:")
	a.printInQuestion(unknown.Files)
	fmt.Fprintf(a.stderr, "`/%s all` puts every one of them back, your own changes included.\n", command)
	return true
}

func (a *app) printInQuestion(files []string) {
	for _, name := range files[:min(len(files), changesPerTurn)] {
		fmt.Fprintln(a.stderr, "  "+shownName(name))
	}
	if left := len(files) - changesPerTurn; left > 0 {
		fmt.Fprintf(a.stderr, "  and %d more\n", left)
	}
}

func (a *app) slashPermissions(_ context.Context, ag *engine.Agent, arg string) {
	if strings.TrimSpace(arg) == "" {
		a.showPermissions(ag)
		return
	}
	if looksLikeRule(arg) {
		a.editRule(ag, arg)
		return
	}
	a.setPermission(ag, strings.TrimSpace(arg))
}

func (a *app) slashSandbox(_ context.Context, ag *engine.Agent, arg string) {
	a.setSandbox(ag, arg)
}

func (a *app) slashModel(ctx context.Context, ag *engine.Agent, arg string) {
	modelRef, selectedEffort := splitModelSelection(arg)
	if modelRef == "" {
		fmt.Fprintf(a.stdout, "current model: %s\n", ag.SessionModel())
		if err := a.printPlanModelChoices(); err != nil {
			fmt.Fprintf(a.stderr, "could not list subscription models: %v\n", err)
		}
		if err := a.printSessionModelCatalog(ctx, ag, ""); err != nil {
			fmt.Fprintf(a.stderr, "could not list models: %v\n", err)
		}
		fmt.Fprintln(a.stdout, "\nswitch: /model <id|alias>  (shortcuts: /model claude-pro, /model claude-max, /model gpt-plus, /model gpt-plus-terra, /model gpt-plus-luna, /model gpt-pro, /model gpt-pro-sol, /model gpt-pro-terra, /model gpt-pro-luna)")
	} else if planModel, err := a.namedPlanModel(modelRef); err != nil {
		// A plan model the user cannot use yet is a refusal with a reason,
		// never a catalog search that ends in an OpenRouter error.
		fmt.Fprintf(a.stdout, "%v\n", err)
	} else if planModel || strings.Contains(modelRef, "/") || provider.ResolveModelAlias(modelRef) != modelRef {
		a.switchModelAndEffort(ctx, ag, modelRef, selectedEffort)
	} else {
		if err := a.printSessionModelCatalog(ctx, ag, modelRef); err != nil {
			fmt.Fprintf(a.stderr, "could not list models: %v\n", err)
		}
		fmt.Fprintf(a.stdout, "\nswitch: /model <id|alias>\n")
	}
}

// switchModelAndEffort moves the session to a model, at an effort when one was
// picked with it. A switch that fails puts the effort back.
func (a *app) switchModelAndEffort(ctx context.Context, ag *engine.Agent, modelRef, selectedEffort string) {
	previousEffort := ag.Effort
	previousSessionEffort := ""
	if ag.Sess != nil {
		previousSessionEffort = ag.Sess.SessionEffort()
	}
	if selectedEffort != "" {
		if err := ag.SetEffort(selectedEffort); err != nil {
			fmt.Fprintf(a.stdout, "%v\n", err)
			return
		}
		if ag.Sess != nil {
			ag.Sess.SetEffort(ag.Effort)
		}
	}
	label, err := a.switchModel(ctx, ag, modelRef)
	if err != nil {
		if selectedEffort != "" {
			_ = ag.SetEffort(previousEffort)
			if ag.Sess != nil {
				ag.Sess.SetEffort(previousSessionEffort)
			}
		}
		fmt.Fprintf(a.stdout, "%v\n", err)
		return
	}
	if selectedEffort != "" {
		fmt.Fprintf(a.stdout, "model set to %s at %s effort\n", label, selectedEffort)
	} else {
		fmt.Fprintf(a.stdout, "model set to %s\n", label)
	}
}

func (a *app) slashRemember(_ context.Context, _ *engine.Agent, arg string) {
	if err := a.runRemember(strings.Fields(arg)); err != nil {
		fmt.Fprintf(a.stderr, "remember error: %v\n", err)
	}
}

func (a *app) slashCompact(ctx context.Context, ag *engine.Agent, arg string) {
	switch strings.TrimSpace(arg) {
	case "":
	case "undo":
		if ag.RestoreCompaction() {
			fmt.Fprintln(a.stdout, "restored the conversation replaced by the last compaction")
		} else {
			fmt.Fprintln(a.stdout, "no compaction to undo in this session")
		}
		return
	default:
		a.refuseWords("compact", arg)
		return
	}
	target := int(float64(ag.ContextWindow) * 0.5)
	result, changed := ag.CompactNow(ctx, target)
	if !changed {
		fmt.Fprintln(a.stdout, "nothing to compact yet; the recent turns are kept as they are")
		return
	}
	fmt.Fprintf(a.stdout, "compacted %d messages (%s), freeing about %d tokens · undo with /compact undo\n",
		result.Replaced, result.Stage, result.FreedTokens)
}

func (a *app) slashAgents(context.Context, *engine.Agent, string) {
	if a.agentReport == nil {
		fmt.Fprintln(a.stdout, "the agent record lives on the session screen; run this inside a session")
		return
	}
	fmt.Fprintln(a.stdout, a.agentReport())
}

func (a *app) slashLocalia(ctx context.Context, ag *engine.Agent, arg string) {
	if err := a.runLocaliaWith(ctx, ag, strings.Fields(arg)); err != nil {
		fmt.Fprintf(a.stderr, "localia error: %v\n", err)
	}
}

func (a *app) slashKey(ctx context.Context, ag *engine.Agent, arg string) {
	if err := a.runKey(ctx, ag, strings.Fields(arg)); err != nil {
		fmt.Fprintf(a.stderr, "key error: %v\n", err)
	}
}

func (a *app) slashDash(_ context.Context, _ *engine.Agent, arg string) {
	addr, err := dashAddrFrom(strings.Fields(arg))
	if err == nil {
		err = a.startDashInSession(addr)
	}
	if err != nil {
		fmt.Fprintf(a.stderr, "dash error: %v\n", err)
	}
}

func (a *app) slashUpdate(ctx context.Context, _ *engine.Agent, _ string) (ends bool) {
	if err := a.applyUpdate(ctx, true); err != nil {
		fmt.Fprintf(a.stderr, "update failed: %v\n", err)
	}
	// End the session so the screen comes down and the terminal is restored;
	// tuiRepl performs the handover from there.
	return a.restartInto != ""
}

func (a *app) slashSaga(context.Context, *engine.Agent, string) {
	fmt.Fprintln(a.stdout, "use /saga inside your request, for example: build an ecommerce web app /saga")
}

func (a *app) slashMarkdown(ctx context.Context, ag *engine.Agent, name, arg string) {
	// A markdown command is not a built-in and cannot shadow one: this is
	// reached only after every built-in has been tried. It expands to a
	// prompt and runs as a user turn, so what the model then does is judged
	// exactly as if the person had typed it.
	if command, found := a.markdownCommand(name); found {
		if err := ag.RunTurn(ctx, command.Prompt(arg)); err != nil {
			fmt.Fprintf(a.stderr, "error: %v\n", err)
			writeAdvice(a.stderr, err)
		}
		return
	}
	fmt.Fprintln(a.stdout, "unknown command, /help for a list")
}
