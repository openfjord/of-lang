// SPDX-License-Identifier: Apache-2.0

package source

import (
	"regexp"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"go.yaml.in/yaml/v3"
)

// The keys a pending object can have: the sort of change it marks.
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
		mark, was := readPending(f.Path, m, &ds)
		e.Future = readFuture(f.Path, m, &ds)
		checkAnnotations(f.Path, m, &ds)
		switch {
		case v == WithChange && mark == markRemoved, v == WithoutChange && mark == markAdded:
			continue
		case v == WithoutChange && mark == markUpdated && was != nil:
			e.Node = buildBeforeNode(e.Node, was)
		default:
			e.Node = dropKeys(e.Node, "pending", "future", "annotations")
		}
		out.Entries = append(out.Entries, e)
	}
	return out, ds
}

// readFuture reads a statement's future key (FU1): only true is valid.
func readFuture(path string, m Map, ds *[]definitions.Diagnostic) bool {
	n, ok := Get(m, "future")
	if !ok {
		return false
	}
	if n.Kind != yaml.ScalarNode || n.Value != "true" {
		*ds = append(*ds, diag.Make(Locate(path, n), "FU1", "future takes only true"))
		return false
	}
	return true
}

// An annotation key: an optional prefix, a domain, and a slash, in front of
// a name (AN2).
var (
	annotationName   = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9._-]{0,61}[A-Za-z0-9])?$`)
	annotationPrefix = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)
)

// checkAnnotations checks the shape of a statement's annotations: an object
// of strings (AN1), whose keys are names with an optional prefix (AN2). The
// language reads nothing else in them (AN3).
func checkAnnotations(path string, m Map, ds *[]definitions.Diagnostic) {
	n, ok := Get(m, "annotations")
	if !ok {
		return
	}
	if n.Kind != yaml.MappingNode {
		*ds = append(*ds, diag.Make(Locate(path, n), "AN1", "annotations is an object of keys and strings"))
		return
	}
	am, ok := ReadMap(path, n, ds)
	if !ok {
		return
	}
	for _, p := range am.Pairs {
		if !validAnnotationKey(p.Key) {
			*ds = append(*ds, diag.Make(p.Pos, "AN2", "%q is not an annotation key: a name, with an optional domain and / in front of it", p.Key))
		}
		if p.Value.Kind != yaml.ScalarNode || p.Value.Tag != "!!str" {
			*ds = append(*ds, diag.Make(Locate(path, p.Value), "AN1", "annotation %s takes only a string: put the value in quotes", p.Key))
		}
	}
}

func validAnnotationKey(k string) bool {
	prefix, name, found := strings.Cut(k, "/")
	if !found {
		return annotationName.MatchString(k)
	}
	return len(prefix) <= 253 && annotationPrefix.MatchString(prefix) &&
		!strings.Contains(name, "/") && annotationName.MatchString(name)
}

// readPending reads a statement's pending object: the sort of change it
// marks, and for an update, the statement as it was before the change.
func readPending(path string, m Map, ds *[]definitions.Diagnostic) (string, *yaml.Node) {
	n, ok := Get(m, "pending")
	if !ok {
		return "", nil
	}
	if n.Kind != yaml.MappingNode {
		*ds = append(*ds, diag.Make(Locate(path, n), "PD1", "pending is an object with one key, such as pending: { added: true }"))
		return "", nil
	}
	pm, ok := ReadMap(path, n, ds)
	if !ok {
		return "", nil
	}
	if len(pm.Pairs) != 1 {
		*ds = append(*ds, diag.Make(pm.Pos, "PD1", "pending has one key: added, removed or updated"))
		return "", nil
	}
	p := pm.Pairs[0]
	switch p.Key {
	case markAdded, markRemoved:
		if p.Value.Kind != yaml.ScalarNode || p.Value.Value != "true" {
			*ds = append(*ds, diag.Make(Locate(path, p.Value), "PD1", "pending: { %s: true } takes only true", p.Key))
			return "", nil
		}
		return p.Key, nil
	case markUpdated:
		return p.Key, readBefore(path, p.Value, ds)
	default:
		*ds = append(*ds, diag.Make(p.Pos, "PD1", "pending is added, removed or updated, not %q", p.Key))
		return "", nil
	}
}

// readBefore checks the statement as it was before an update, and returns it.
func readBefore(path string, n *yaml.Node, ds *[]definitions.Diagnostic) *yaml.Node {
	if n.Kind != yaml.MappingNode {
		*ds = append(*ds, diag.Make(Locate(path, n), "PD2", "pending: updated: holds the whole statement as it was before the change"))
		return nil
	}
	wm, ok := ReadMap(path, n, ds)
	if !ok {
		return nil
	}
	changesIs := false
	for _, p := range wm.Pairs {
		switch p.Key {
		case "is":
			*ds = append(*ds, diag.Make(p.Pos, "PD3", "pending: updated: leaves out is: an update does not change what a statement is"))
			changesIs = true
		case "pending":
			*ds = append(*ds, diag.Make(p.Pos, "PD2", "pending: updated: holds the statement without pending"))
		}
	}
	if changesIs {
		// The statement before the change is of a different sort, so its
		// keys are not checked against this one.
		return nil
	}
	return n
}

// buildBeforeNode builds the version of an updated statement from before the
// change: its is key, then the keys under pending: updated.
func buildBeforeNode(n, was *yaml.Node) *yaml.Node {
	out := &yaml.Node{Kind: yaml.MappingNode, Tag: n.Tag, Line: n.Line, Column: n.Column}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == "is" {
			out.Content = append(out.Content, n.Content[i], n.Content[i+1])
		}
	}
	for i := 0; i+1 < len(was.Content); i += 2 {
		if !slices.Contains([]string{"is", "pending", "future", "annotations"}, was.Content[i].Value) {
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
