// SPDX-License-Identifier: Apache-2.0

// Package facts reads a file of facts or a test file: the facts of an
// example, or the tests with the facts that each one holds. Every fact is
// checked against its kind.
package facts

import (
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/source"
	"github.com/openfjord/of-lang/cli/internal/model/internal/value"
	"github.com/openfjord/of-lang/cli/internal/model/internal/world"
)

// File is one file once read. A file of facts has Graph and Facts; a test
// file has Tests.
type File struct {
	Path  string
	Scope map[string]lang.Ref
	Graph engine.Graph
	Facts int
	Tests []Test
	// Unused holds the problems of names that the file imports and does not
	// use (FL20). They are also among the problems that Read returns, but
	// they do not change what the facts say, so the rules can still run.
	Unused []diag.Diagnostic
}

// Blocking returns the problems of a file that keep the rules from running
// over its facts: all of them except the imports that it does not use.
func Blocking(f File, ds []diag.Diagnostic) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, d := range ds {
		if !slices.Contains(f.Unused, d) {
			out = append(out, d)
		}
	}
	return out
}

// Test is one Test statement, with the facts that belong to it alone.
type Test struct {
	Entry source.Entry
	Graph engine.Graph
	Facts int
}

// InTests says whether a path is in the tests/ folder of a package.
func InTests(pkg lang.Package, path string) bool {
	return source.Within(pkg.Dir+"/tests", path)
}

// InExamples says whether a path is in the examples/ folder of a package.
func InExamples(pkg lang.Package, path string) bool {
	return source.Within(pkg.Dir+"/examples", path)
}

// Read reads a file against the root package of a loaded world, as the same
// version of a pending change. A file in tests/ holds tests;
// any other file holds facts. The error is for a file that cannot be read at
// all.
func Read(l load.Loaded, path string) (File, []diag.Diagnostic, error) {
	data, err := l.Source.ReadFile(path)
	if err != nil {
		return File{}, nil, fmt.Errorf("read %s: %w", path, err)
	}
	f, ds := Parse(l, source.Content{Path: path, Data: data})
	return f, ds, nil
}

// Parse reads a file of facts or of tests that the caller gives whole, as
// Read does.
func Parse(l load.Loaded, c source.Content) (File, []diag.Diagnostic) {
	path := c.Path
	raw, ds := source.Parse(path, c.Data)
	unused := source.UnusedImports(raw)
	ds = append(ds, unused...)
	sf, sds := source.Select(raw, l.Version)
	ds = append(ds, sds...)
	pkg := l.World.Packages[l.World.Root]
	scope, sds := load.Scope(l.Source, l.World.Packages, pkg, sf)
	ds = append(ds, sds...)
	out := File{Path: path, Scope: scope, Graph: engine.NewGraph(), Unused: unused}
	inTests := InTests(pkg, path)
	var links []factLink
	for _, e := range sf.Entries {
		if other, ok := definitionNamed(pkg, e.Name); ok {
			ds = append(ds, diag.New(e.Pos, "%s is the name of the definition %s in package %s, also when case is ignored; statements in a test file or a file of facts need their own names (FL8)", e.Name, other, pkg.Name))
			continue
		}
		sort := lang.Sort(e.Is)
		switch {
		case sort == lang.SortFact && inTests:
			ds = append(ds, diag.New(e.Pos, "%s is a Fact; in tests/, a fact goes under facts: of the test that uses it, and a file of facts goes in examples/ (FL4)", e.Name))
		case sort == lang.SortFact:
			m, ok := source.AsMap(path, e.Node, &ds)
			if !ok {
				continue
			}
			allow(m, []string{"is", "kind", "fields", "links"}, "a fact has is, kind, fields and links", "FL2", &ds)
			out.Facts++
			links = append(links, readFact(l.World, scope, path, &out.Graph, e.Name, e.Pos, m, &ds)...)
		case sort == lang.SortTest && !inTests:
			ds = append(ds, diag.New(e.Pos, "%s is a %s; those belong in tests/, and a file of facts holds only facts (FL4)", e.Name, sort))
		case sort == lang.SortTest:
			out.Tests = append(out.Tests, readTest(l.World, pkg, scope, path, e, &ds))
		case inTests && e.Is == "Question":
			ds = append(ds, diag.New(e.Pos, "%s says is: Question; a statement in tests/ is a Test, and a test pins what a pattern finds with expect: matches: (FL4)", e.Name))
		case inTests:
			ds = append(ds, diag.New(e.Pos, "%s says is: %s; a statement in tests/ is a Test (FL4)", e.Name, e.Is))
		default:
			ds = append(ds, diag.New(e.Pos, "%s says is: %s; a file of facts holds only facts (FL4)", e.Name, e.Is))
		}
	}
	addLinks(&out.Graph, links, "a fact in this file", &ds)
	return out, ds
}

// readTest reads the facts that a test holds under facts. Each is a mapping
// with a name, and needs no is.
func readTest(w lang.World, pkg lang.Package, scope map[string]lang.Ref, path string, e source.Entry, ds *[]diag.Diagnostic) Test {
	t := Test{Entry: e, Graph: engine.NewGraph()}
	m, ok := source.AsMap(path, e.Node, ds)
	if !ok {
		return t
	}
	n, ok := source.Get(m, "facts")
	if !ok {
		return t
	}
	t.Graph, t.Facts = readList(w, pkg, scope, path, e.Name, "facts", n, ds)
	return t
}

func readList(w lang.World, pkg lang.Package, scope map[string]lang.Ref, path, owner, key string, n *yaml.Node, ds *[]diag.Diagnostic) (engine.Graph, int) {
	g := engine.NewGraph()
	count := 0
	pos := source.PosOf(path, n)
	if n.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.New(pos, "%s of %s is a list of facts, each with name, kind, fields and links (TS19)", key, owner))
		return g, 0
	}
	var links []factLink
	seen := map[string]bool{}
	for _, item := range n.Content {
		fm, ok := source.AsMap(path, item, ds)
		if !ok {
			continue
		}
		if p, ok := pair(fm, "is"); ok {
			*ds = append(*ds, diag.New(p.Pos, "a fact under %s needs no is:; everything under %s is a fact (TS19)", key, key))
		}
		allow(fm, []string{"is", "name", "kind", "fields", "links"}, "a fact of "+owner+" has name, kind, fields and links", "TS19", ds)
		name, ok := source.GetScalar(fm, "name", ds)
		if !ok || name == "" {
			*ds = append(*ds, diag.New(fm.Pos, "a fact under %s needs name: (TS19)", key))
			continue
		}
		if seen[name] {
			*ds = append(*ds, diag.New(fm.Pos, "%s is already a fact of %s (TS19)", name, owner))
			continue
		}
		seen[name] = true
		if other, ok := definitionNamed(pkg, name); ok {
			*ds = append(*ds, diag.New(fm.Pos, "%s is the name of the definition %s in package %s, also when case is ignored; facts need their own names (FL8)", name, other, pkg.Name))
			continue
		}
		count++
		links = append(links, readFact(w, scope, path, &g, name, fm.Pos, fm, ds)...)
	}
	addLinks(&g, links, "a fact of "+owner, ds)
	return g, count
}

func allow(m source.Map, allowed []string, what, rule string, ds *[]diag.Diagnostic) {
	for _, p := range m.Pairs {
		if !slices.Contains(allowed, p.Key) {
			*ds = append(*ds, diag.New(p.Pos, "%s is not allowed here; %s (%s)", p.Key, what, rule))
		}
	}
}

func pair(m source.Map, key string) (source.Pair, bool) {
	for _, p := range m.Pairs {
		if p.Key == key {
			return p, true
		}
	}
	return source.Pair{}, false
}

// addLinks adds the links of a set of facts once all of them are known. A
// link must point to a fact of the same set.
func addLinks(g *engine.Graph, links []factLink, where string, ds *[]diag.Diagnostic) {
	for _, fl := range links {
		if !engine.HasNode(*g, fl.to) {
			*ds = append(*ds, diag.New(fl.pos, "%s is not %s (FC5)", fl.to, where))
			continue
		}
		from, to := fl.from, fl.to
		if fl.ref.Inverted {
			from, to = to, from
		}
		engine.Add(g, engine.LinkFact(from, fl.ref.Q, to), engine.Reason{Type: engine.ReasonStated, Pos: fl.pos})
	}
}

// definitionNamed finds a definition of the package with a name, ignoring
// case.
func definitionNamed(pkg lang.Package, name string) (string, bool) {
	for other := range pkg.Defs {
		if strings.EqualFold(other, name) {
			return other, true
		}
	}
	return "", false
}

type factLink struct {
	from string
	ref  lang.Ref
	to   string
	pos  diag.Pos
}

// readFact records a fact's kind and fields in a graph, and returns its links
// to add once every fact of the same set is known.
func readFact(w lang.World, scope map[string]lang.Ref, path string, g *engine.Graph, id string, pos diag.Pos, m source.Map, ds *[]diag.Diagnostic) []factLink {
	// The id is known even when the kind is not, so links to it report
	// nothing more.
	engine.AddNode(g, id, pos)
	kindName, ok := source.GetScalar(m, "kind", ds)
	if !ok {
		*ds = append(*ds, diag.New(pos, "fact %s needs kind: (FC1)", id))
		return nil
	}
	kref, ok := load.Resolve(scope, kindName, lang.SortKind, pos, "FC1", ds)
	if !ok {
		return nil
	}
	if world.IsUnion(w, kref.Q) {
		*ds = append(*ds, diag.New(pos, "%s is a union; a fact names one of its listed kinds (KD10)", kindName))
		return nil
	}
	if kref.Q == lang.IdentityKind {
		*ds = append(*ds, diag.New(pos, "fact %s names Identity; a fact names a kind that extends it (ID3)", id))
		return nil
	}
	engine.Add(g, engine.KindFact(id, kref.Q), engine.Reason{Type: engine.ReasonStated, Pos: pos})
	if n, ok := source.Get(m, "fields"); ok {
		if fm, ok := source.AsMap(path, n, ds); ok {
			for _, p := range fm.Pairs {
				f, _, ok := world.Field(w, kref.Q, p.Key)
				if !ok {
					*ds = append(*ds, diag.New(p.Pos, "%s is not a field of %s (FC2)", p.Key, kindName))
					continue
				}
				v, ok := load.Value(path, p.Value, ds)
				if !ok {
					continue
				}
				for _, msg := range value.Validate(w, f.Schema, v) {
					*ds = append(*ds, diag.New(p.Pos, "%s: %s (FC4)", p.Key, msg))
				}
				engine.Add(g, engine.FieldFact(id, p.Key, v), engine.Reason{Type: engine.ReasonStated, Pos: p.Pos})
			}
		}
	}
	engine.AddDefaults(w, g, id, kref.Q, engine.Reason{Type: engine.ReasonDefault})
	n, ok := source.Get(m, "links")
	if !ok {
		return nil
	}
	lm, ok := source.AsMap(path, n, ds)
	if !ok {
		return nil
	}
	var links []factLink
	for _, p := range lm.Pairs {
		ref, ok := scope[p.Key]
		if !ok || ref.Sort != lang.SortLink {
			*ds = append(*ds, diag.New(p.Pos, "%s is not a link that this file imports (FC2)", p.Key))
			continue
		}
		start, _ := world.LinkEnds(w, ref.Q, ref.Inverted)
		if !world.IsA(w, kref.Q, start) {
			*ds = append(*ds, diag.New(p.Pos, "%s starts at a %s, so a %s cannot have it (FC2)", p.Key, start.Name, kindName))
			continue
		}
		targets, ok := source.Strings(path, p.Value, ds)
		if !ok {
			continue
		}
		for _, t := range targets {
			links = append(links, factLink{from: id, ref: ref, to: t, pos: p.Pos})
		}
	}
	return links
}
