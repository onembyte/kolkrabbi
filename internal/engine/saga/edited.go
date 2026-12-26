package saga

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/engine"
)

// A chapter can be at work for an hour, and people have SAGA.md open. kolk writes that file
// from what it knows, so it looks first at what somebody has written there in the meantime.

// takeEdits has that in the state: notes, criteria and chapters. The goal, the limits and what
// is met stay as they are, because a chapter could give itself more money. What only was taken
// out stays too: kolk cannot tell a person from a chapter that has written the file anew.
func (r *SagaRunner) takeEdits(ctx context.Context, repoDir string, state *SagaState) {
	path := filepath.Join(repoDir, sagaArtifactName)
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return
	}
	body, err := os.ReadFile(path)
	ours := FormatSagaMarkdown(state)
	if err != nil || string(body) == r.looked || strings.HasPrefix(ours, string(body)) {
		return // it may be half written
	}
	r.looked = string(body)
	now, err := ParseSagaMarkdown(string(body))
	if err != nil || now.Goal == "" {
		return
	}
	was, err := ParseSagaMarkdown(ours)
	if err != nil {
		return
	}
	added, kept := linesNotIn(now.theirs(), was.theirs()), was.keeps(now)
	if len(added)+len(kept) == 0 || r.isOld(ctx, repoDir, state) {
		return
	}
	if len(added) > 0 {
		state.take(now)
		if gone := linesNotIn(was.theirs(), state.theirs()); len(gone) > 0 {
			r.say("%s: these lines were taken out while the saga was at work: %s", sagaArtifactName, engine.SomeNames(gone))
		}
	}
	if len(kept) > 0 {
		r.say("%s was changed while the saga was at work. That does not count for %s; change it between two chapters.", sagaArtifactName, strings.Join(kept, " and "))
	}
}

// isOld reports whether SAGA.md is as in a commit from before the chapter: that was git, with
// a checkout or a stash, and nobody has written it.
func (r *SagaRunner) isOld(ctx context.Context, repoDir string, state *SagaState) bool {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), noteTime)
	defer cancel()
	c, head := commandCheckpointer{ctx: ctx, runner: r.Runner}, "HEAD"
	for _, ch := range state.Chapters {
		if ch.Number == state.ActiveChapter && ch.Status != StatusDone && ch.Mark != nil && isHex(ch.Mark.Head) {
			head = ch.Mark.Head // it may have made commits since, with an edit in them
		}
	}
	text, err := c.output("git hash-object -- "+sagaArtifactName, repoDir, "reading SAGA.md")
	if text = strings.TrimSpace(text); err != nil || !isHex(text) {
		return false
	}
	before, err := c.output("git rev-list --objects "+head+" -- "+sagaArtifactName, repoDir, "reading SAGA.md")
	return err == nil && strings.Contains(before, text)
}

// theirs are the lines that a person can have written, and the names of the chapters.
func (s *SagaState) theirs() (lines []string) {
	for _, section := range slices.Sorted(maps.Keys(s.notes)) {
		lines = append(append(lines, s.notes[section].below...), s.notes[section].after...)
	}
	for _, c := range s.Criteria {
		lines = append(append(lines, c.Description), c.below...)
	}
	for _, ch := range s.Chapters {
		lines = append(append(lines, fmt.Sprintf("Chapter %d: %s", ch.Number, strings.TrimSpace(ch.Title))), ch.below...)
	}
	return lines
}

// linesNotIn are the lines that are in one more often than in the other.
func linesNotIn(one, other []string) (lines []string) {
	there := map[string]int{"": len(one)}
	for _, line := range other {
		there[line]++
	}
	for _, line := range one {
		if there[line]--; there[line] < 0 {
			lines = append(lines, line)
		}
	}
	return lines
}

// keeps names what is different in now and stays as it is.
func (s *SagaState) keeps(now *SagaState) (names []string) {
	if now.Goal != s.Goal {
		name := "the goal"
		if lines := linesNotIn(strings.Split(now.Goal, "\n"), strings.Split(s.Goal, "\n")); len(lines) > 0 {
			name += " (" + engine.SomeNames(lines) + ")"
		}
		names = append(names, name)
	}
	// Every wake begins with a saga in progress. When it ends one, that is still in the file.
	if now.Status != "" && now.Status != SagaStatusInProgress {
		names = append(names, "the status")
	}
	if now.MaxChapters != s.MaxChapters || now.CostLimit != s.CostLimit || now.MaxStrikes != 0 && now.MaxStrikes != s.MaxStrikes {
		names = append(names, "the limits")
	}
	met := s.met()
	if slices.ContainsFunc(now.Criteria, func(c AcceptanceCriterion) bool { return c.Done != met[c.Description] }) {
		names = append(names, "the criteria that are met")
	}
	for _, ch := range now.Chapters {
		is, there := s.chapter(ch)
		if there && is.isNew() && ch.Status != StatusPending || !there && ch.Status.known() && !ch.isNew() {
			names = append(names, fmt.Sprintf("chapter %d (%s) as %s", ch.Number, ch.Title, ch.Status))
		}
	}
	return names
}

// chapter is the one with the number and the title of another.
func (s *SagaState) chapter(other Chapter) (*Chapter, bool) {
	for i := range s.Chapters {
		if s.Chapters[i].Number == other.Number && strings.TrimSpace(s.Chapters[i].Title) == other.Title {
			return &s.Chapters[i], true
		}
	}
	return nil, false
}

func (s *SagaState) met() map[string]bool {
	met := map[string]bool{}
	for _, c := range s.Criteria {
		met[c.Description] = c.Done
	}
	return met
}

// take has what a person has written, from the file as it is now.
func (s *SagaState) take(now *SagaState) {
	s.notes = now.notes
	met, there, criteria := s.met(), now.met(), now.Criteria
	for i, c := range criteria {
		criteria[i].Done = met[c.Description]
	}
	for _, c := range s.Criteria {
		if _, is := there[c.Description]; !is {
			criteria = append(criteria, c)
		}
	}
	s.Criteria = criteria
	for _, ch := range now.Chapters {
		if is, there := s.chapter(ch); there {
			is.below = ch.below
			continue
		}
		if ch.Status.known() && !ch.isNew() {
			continue // only kolk says that of a chapter
		}
		i := slices.IndexFunc(s.Chapters, func(is Chapter) bool { return is.Number == ch.Number })
		if i >= 0 && s.Chapters[i].isNew() {
			s.Chapters[i].Title, s.Chapters[i].Status, s.Chapters[i].below = ch.Title, ch.Status, ch.below
		} else {
			s.Chapters = append(s.Chapters, Chapter{Number: s.nextNumber(), Title: ch.Title, Status: ch.Status, below: ch.below})
		}
	}
}

// isNew reports whether nobody has worked on it.
func (c Chapter) isNew() bool { return c.Status == StatusPending && c.Mark == nil }

func (s *SagaState) nextNumber() int {
	last := 0
	for _, ch := range s.Chapters {
		last = max(last, ch.Number)
	}
	return last + 1
}
