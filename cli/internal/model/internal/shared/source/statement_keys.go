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

// readStatements checks the future and annotations keys of each statement
// of a file, and takes them out of it.
func readStatements(f File) (File, []definitions.Diagnostic) {
	out := File{Path: f.Path, Imports: f.Imports}
	var ds []definitions.Diagnostic
	for _, e := range f.Entries {
		m, ok := ReadMap(f.Path, e.Node, &ds)
		if !ok {
			continue
		}
		e.Future = readFuture(f.Path, m, &ds)
		checkAnnotations(f.Path, m, &ds)
		e.Node = dropKeys(e.Node, "future", "annotations")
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
