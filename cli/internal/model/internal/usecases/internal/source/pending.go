// SPDX-License-Identifier: Apache-2.0

package source

import (
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/diag"
	"go.yaml.in/yaml/v3"
)

// The values the pending key can take.
const (
	markAdded   = "added"
	markRemoved = "removed"
	markUpdated = "updated"
)

func hasChange(f File) bool {
	return slices.ContainsFunc(f.Entries, func(e Entry) bool {
		m, ok := ReadMap(f.Path, e.Node, new([]definitions.Diagnostic))
		if !ok {
			return false
		}
		_, ok = Get(m, "pending")
		return ok
	})
}

func selectVersion(f File, v Version) (File, []definitions.Diagnostic) {
	out := File{Path: f.Path, Imports: f.Imports}
	var ds []definitions.Diagnostic
	for _, e := range f.Entries {
		m, ok := ReadMap(f.Path, e.Node, &ds)
		if !ok {
			continue
		}
		mark, was := readPendingMarks(f.Path, e, m, &ds)
		switch {
		case v == WithChange && mark == markRemoved, v == WithoutChange && mark == markAdded:
			continue
		case v == WithoutChange && mark == markUpdated && was != nil:
			e.Node = buildBeforeNode(e.Node, was)
		default:
			e.Node = dropKeys(e.Node, "pending", "was")
		}
		out.Entries = append(out.Entries, e)
	}
	return out, ds
}

func readPendingMarks(path string, e Entry, m Map, ds *[]definitions.Diagnostic) (string, *yaml.Node) {
	mark := ""
	if n, ok := Get(m, "pending"); ok {
		s, ok := ReadScalar(path, n, ds)
		if ok && !slices.Contains([]string{markAdded, markRemoved, markUpdated}, s) {
			*ds = append(*ds, diag.Make(Locate(path, n), "PD1", "pending is added, removed or updated, not %q", s))
		}
		mark = s
	}
	was, hasWas := Get(m, "was")
	switch {
	case mark == markUpdated && !hasWas:
		*ds = append(*ds, diag.Make(e.Pos, "PD2", "%s has pending: updated, so it needs was: with the version before the change", e.Name))
		return mark, nil
	case mark != markUpdated && hasWas:
		*ds = append(*ds, diag.Make(Locate(path, was), "PD2", "was belongs only on a statement with pending: updated"))
		return mark, nil
	case !hasWas:
		return mark, nil
	}
	wm, ok := ReadMap(path, was, ds)
	if !ok {
		return mark, nil
	}
	for _, p := range wm.Pairs {
		switch p.Key {
		case "is":
			*ds = append(*ds, diag.Make(p.Pos, "PD3", "was leaves out is: an update does not change what a statement is"))
		case "pending", "was":
			*ds = append(*ds, diag.Make(p.Pos, "PD2", "was holds the statement without pending and was"))
		}
	}
	return mark, was
}

// buildBeforeNode builds the version of an updated statement from before the
// change: its is key, then the keys under was.
func buildBeforeNode(n, was *yaml.Node) *yaml.Node {
	out := &yaml.Node{Kind: yaml.MappingNode, Tag: n.Tag, Line: n.Line, Column: n.Column}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == "is" {
			out.Content = append(out.Content, n.Content[i], n.Content[i+1])
		}
	}
	for i := 0; i+1 < len(was.Content); i += 2 {
		if !slices.Contains([]string{"is", "pending", "was"}, was.Content[i].Value) {
			out.Content = append(out.Content, was.Content[i], was.Content[i+1])
		}
	}
	return out
}

func dropKeys(n *yaml.Node, keys ...string) *yaml.Node {
	if n.Kind != yaml.MappingNode {
		return n
	}
	out := *n
	out.Content = nil
	for i := 0; i+1 < len(n.Content); i += 2 {
		if !slices.Contains(keys, n.Content[i].Value) {
			out.Content = append(out.Content, n.Content[i], n.Content[i+1])
		}
	}
	return &out
}
