package tools

import (
	"fmt"
	"path/filepath"
	"strings"
)

// resolvePath turns whatever a model produced into an absolute path and reports
// whether it lands outside the project root.
//
// Symlinks are resolved before the comparison. Checking the literal path would
// call a link that lives inside the root but points out of it "inside", which
// is a hole straight through the confinement.
//
// The target usually does not exist yet — write_file creates files — so the
// deepest existing ancestor is what gets resolved, and the remaining segments
// are appended after. An empty root disables confinement entirely.
func resolvePath(root, path string) (string, bool, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", false, fmt.Errorf("resolving %s: %w", path, err)
	}
	absolute = realPath(absolute)
	if strings.TrimSpace(root) == "" {
		return absolute, false, nil
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return "", false, fmt.Errorf("resolving the project root %s: %w", root, err)
	}
	absoluteRoot = realPath(absoluteRoot)

	return absolute, !within(absoluteRoot, absolute), nil
}

// locate is the file that a path means: where it is, how it is shown and what the
// guard is asked about. A file in a copy of the project is judged and shown by its
// name in the project.
func (o Options) locate(path string) (Request, error) {
	if o.Dir != "" && !filepath.IsAbs(path) {
		path = filepath.Join(o.Dir, path)
	}
	file, outside, err := resolvePath(o.Root, path)
	if err != nil {
		return Request{}, err
	}
	if o.Project == "" {
		return Request{Path: file, file: file, Display: describePath(o.Root, file, outside), Outside: outside}, nil
	}
	project, _, err := resolvePath("", o.Project)
	if err != nil {
		return Request{}, err
	}
	root, _, err := resolvePath("", o.Root)
	if err != nil {
		return Request{}, err
	}
	if outside && within(project, file) {
		if file, outside, err = resolvePath(root, moved(file, project, root)); err != nil {
			return Request{}, err
		}
	}
	judged := file
	if !outside {
		judged = moved(file, root, project)
	}
	return Request{Path: judged, file: file, Display: describePath(project, judged, outside), Outside: outside}, nil
}

// moved is the path that has the place in to that path has in from.
func moved(path, from, to string) string {
	relative, err := filepath.Rel(from, path)
	if err != nil {
		return path
	}
	return filepath.Join(to, relative)
}

// within answers a question rather than reporting a failure: two paths that
// cannot be related at all — different volumes on Windows — are simply not
// within one another.
func within(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

// realPath resolves symlinks as far down the path as it can, then re-attaches
// the parts that do not exist yet.
func realPath(absolute string) string {
	remainder := ""
	current := filepath.Clean(absolute)
	for {
		if resolved, err := filepath.EvalSymlinks(current); err == nil {
			return filepath.Join(resolved, remainder)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return filepath.Clean(absolute)
		}
		remainder = filepath.Join(filepath.Base(current), remainder)
		current = parent
	}
}

// describePath renders a path for a person: relative to the root when it is
// inside, absolute when it is not, so an escape is visible at a glance.
func describePath(root, absolute string, outside bool) string {
	if outside || strings.TrimSpace(root) == "" {
		return absolute
	}
	if relative, err := filepath.Rel(root, absolute); err == nil {
		return relative
	}
	return absolute
}
