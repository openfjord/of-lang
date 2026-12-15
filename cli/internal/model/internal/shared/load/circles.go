// SPDX-License-Identifier: Apache-2.0

package load

import (
	"path"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
)

// fileImport is one file: import of a file of the package, to another
// file of the package.
type fileImport struct {
	to  string
	pos definitions.Pos
}

// findFileCircles reports each group of files of a package that import each
// other in a circle (FL22). It reports one circle for each group: the
// shortest circle through the first file of the group, at the import in
// that file that starts it.
func findFileCircles(files map[string]source.File, pkg definitions.LoadedPackage) []definitions.Diagnostic {
	inPkg := map[string]bool{}
	for _, f := range pkg.Files {
		inPkg[f] = true
	}
	imports := map[string][]fileImport{}
	for _, file := range pkg.Files {
		seen := map[string]bool{}
		for _, imp := range files[file].Imports {
			rel, ok := strings.CutPrefix(imp.From, "file:")
			if !ok {
				continue
			}
			to := path.Clean(path.Join(path.Dir(file), rel))
			if !inPkg[to] || seen[to] {
				continue
			}
			seen[to] = true
			imports[file] = append(imports[file], fileImport{to: to, pos: imp.Pos})
		}
	}
	var ds []definitions.Diagnostic
	for _, group := range groupsInCircles(pkg.Files, imports) {
		start := slices.Min(group)
		circle, pos := shortestCircle(start, group, imports)
		names := make([]string, len(circle))
		for i, f := range circle {
			names[i] = makeRelPath(pkg.Dir, f)
		}
		if len(circle) == 2 {
			ds = append(ds, diag.Make(pos, "FL22", "%s imports from itself", names[0]))
			continue
		}
		ds = append(ds, diag.Make(pos, "FL22", "files import each other in a circle: %s", strings.Join(names, " → ")))
	}
	return ds
}

// groupsInCircles returns the strongly connected groups of files that hold
// a circle: two files or more, or one file that imports from itself.
func groupsInCircles(files []string, imports map[string][]fileImport) [][]string {
	sorted := slices.Sorted(slices.Values(files))
	index := map[string]int{}
	low := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var groups [][]string
	var visit func(f string)
	visit = func(f string) {
		index[f] = len(index)
		low[f] = index[f]
		stack = append(stack, f)
		onStack[f] = true
		for _, imp := range imports[f] {
			if _, ok := index[imp.to]; !ok {
				visit(imp.to)
				low[f] = min(low[f], low[imp.to])
			} else if onStack[imp.to] {
				low[f] = min(low[f], index[imp.to])
			}
		}
		if low[f] != index[f] {
			return
		}
		var group []string
		for {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[top] = false
			group = append(group, top)
			if top == f {
				break
			}
		}
		selfImport := slices.ContainsFunc(imports[f], func(imp fileImport) bool { return imp.to == f })
		if len(group) > 1 || selfImport {
			groups = append(groups, group)
		}
	}
	for _, f := range sorted {
		if _, ok := index[f]; !ok {
			visit(f)
		}
	}
	slices.SortFunc(groups, func(a, b []string) int { return strings.Compare(slices.Min(a), slices.Min(b)) })
	return groups
}

// shortestCircle returns the shortest circle from start back to start
// through the files of group, with start at both ends, and the position of
// the import in start that begins it. Among circles of the same length, it
// takes the one whose files come first in order of import.
func shortestCircle(start string, group []string, imports map[string][]fileImport) ([]string, definitions.Pos) {
	inGroup := map[string]bool{}
	for _, f := range group {
		inGroup[f] = true
	}
	prev := map[string]string{}
	first := map[string]definitions.Pos{}
	queue := []string{start}
	seen := map[string]bool{}
	for len(queue) > 0 {
		f := queue[0]
		queue = queue[1:]
		for _, imp := range imports[f] {
			if !inGroup[imp.to] {
				continue
			}
			if imp.to == start {
				circle := []string{start}
				for at := f; at != start; at = prev[at] {
					circle = append(circle, at)
				}
				circle = append(circle, start)
				slices.Reverse(circle)
				pos := imp.pos
				if f != start {
					pos = first[circle[1]]
				}
				return circle, pos
			}
			if seen[imp.to] {
				continue
			}
			seen[imp.to] = true
			prev[imp.to] = f
			if f == start {
				first[imp.to] = imp.pos
			}
			queue = append(queue, imp.to)
		}
	}
	return []string{start, start}, definitions.Pos{File: start}
}
