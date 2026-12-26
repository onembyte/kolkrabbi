package saga

import (
	"slices"
	"strconv"
	"strings"
)

// An edit of the person's can also be gone from a file that is as in no commit, because the
// chapter has written in it after git checkout. Git says at which lines two texts differ. Where
// the person had changed something and the file has the old lines, their change is gone.

// lines are n of them, the first of which is at. When n is 0 it is the place behind that one.
type lines struct{ at, n int }

// meet reports whether they have a place in common, or have less than near between them. Each
// line counts for two, so that there is a place between it and the next.
func (l lines) meet(other lines, near int) bool {
	ends := func(l lines) (first, last int) {
		if l.n == 0 {
			return 2*l.at + 1, 2*l.at + 1
		}
		return 2 * l.at, 2 * (l.at + l.n - 1)
	}
	first, last := ends(l)
	from, to := ends(other)
	return first <= to+near && from <= last+near
}

// change is where two texts differ: these lines of the old one are those of the new one.
type change struct{ old, new lines }

// writtenOver are those of files, which both have changed, where a change of the person's is
// gone. What git shows differently when lines are repeated does not count: their lines have to
// be out of the file as well.
func (c commandCheckpointer) writtenOver(repoDir string, mark *ChapterMark, was string, files []string) (names []string, err error) {
	if len(files) == 0 {
		return nil, nil
	}
	since, err := c.changes("git diff-index", mark.base(), repoDir, files)
	if err != nil {
		return nil, err
	}
	for _, tree := range []string{mark.began(), was, mark.staged()} {
		if tree == "" {
			continue
		}
		theirs, err := c.changes("git diff-tree -r", tree+" "+mark.base(), repoDir, files)
		if err != nil {
			return nil, err
		}
		now, err := c.changes("git diff-index", tree, repoDir, files)
		if err != nil {
			return nil, err
		}
		for name, changes := range theirs {
			if slices.ContainsFunc(changes, func(their change) bool {
				return !slices.ContainsFunc(now[name], func(is change) bool { return is.old.meet(their.old, 1) }) &&
					slices.ContainsFunc(since[name], func(is change) bool { return is.old.meet(their.new, 0) })
			}) {
				names = append(names, name)
			}
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

// changes returns where each of the files differs. Of one without lines it knows nothing.
func (c commandCheckpointer) changes(diff, trees, repoDir string, files []string) (map[string][]change, error) {
	found := map[string][]change{}
	for part := range partsOf(files) {
		out, err := c.output(strings.Replace(diff, "git ", "git --literal-pathspecs ", 1)+" -O/dev/null --patch-with-raw -z -U0 --no-renames --no-ext-diff --no-textconv "+trees+" -- "+quoteAll(part), repoDir, "looking for changes")
		if err != nil {
			return nil, err
		}
		// First a list as in differing, and then for each of those what git shows of it. That
		// has two parts when a link is in the place of a file.
		list, shown, _ := strings.Cut(out, "\x00\x00")
		raw, parts := strings.Split(list, "\x00"), strings.Split("\n"+shown, "\ndiff --git ")[1:]
		for i := 0; i+1 < len(raw); i += 2 {
			n := 1
			if strings.HasSuffix(raw[i], " T") {
				n = 2
			}
			for _, text := range parts[:min(n, len(parts))] {
				found[raw[i+1]] = append(found[raw[i+1]], changesIn(text)...)
			}
			parts = parts[min(n, len(parts)):]
		}
	}
	return found, nil
}

// changesIn reads the lines "@@ -8,0 +9,2 @@" of what git shows of a file.
func changesIn(text string) (changes []change) {
	for _, line := range strings.Split(text, "\n") {
		if is := strings.Fields(line); strings.HasPrefix(line, "@@ -") && len(is) > 2 {
			changes = append(changes, change{linesIn(is[1]), linesIn(is[2])})
		}
	}
	return changes
}

func linesIn(text string) lines {
	at, n, many := strings.Cut(text[1:], ",")
	is := lines{n: 1}
	is.at, _ = strconv.Atoi(at)
	if many {
		is.n, _ = strconv.Atoi(n)
	}
	return is
}
