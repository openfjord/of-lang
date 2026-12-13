// SPDX-License-Identifier: Apache-2.0

// Package facts reads a file of facts or a test file: either an example's
// facts, or tests, each with its own facts. Every fact is checked against
// its kind.
package facts

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/future"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/value"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/world"
	"go.yaml.in/yaml/v3"
)

// File is a file after it has been read. A file of facts has Graph and
// Facts; a test file has Tests.
type File struct {
	Path  string
	Scope map[string]lang.Ref
	Graph definitions.Graph
	Facts int
	Tests []Test
	// Acceptance holds the AcceptanceTest statements of a test file.
	Acceptance []source.Entry
	// Unused holds the problems for names the file imports but does not use
	// (FL20). Read returns them among its other problems, but they do not
	// change what the facts say, so the rules can still run.
	Unused []definitions.Diagnostic
	// Futures holds the future statements of the world, and the statements
	// of this file that involve one.
	Futures future.Set
}

// FilterBlocking returns the problems in a file that keep the rules from
// running over its facts: all of them except unused imports and warnings.
func FilterBlocking(f File, ds []definitions.Diagnostic) []definitions.Diagnostic {
	var out []definitions.Diagnostic
	for _, d := range ds {
		if !d.Warning && !slices.Contains(f.Unused, d) {
			out = append(out, d)
		}
	}
	return out
}

// Test is one Test statement, with the facts that belong only to it.
type Test struct {
	Entry source.Entry
	Graph definitions.Graph
	Facts int
	// Listed is true when facts is not an empty list: it lists facts, even
	// facts with problems, or it is not a list. Such a test is not a test of
	// terms; its facts have the problems.
	Listed bool
}

// IsInTests reports whether a path is in a package's tests/ folder.
func IsInTests(pkg definitions.LoadedPackage, path string) bool {
	return source.IsWithin(pkg.Dir+"/tests", path)
}

// IsInExamples reports whether a path is in a package's examples/ folder.
func IsInExamples(pkg definitions.LoadedPackage, path string) bool {
	return source.IsWithin(pkg.Dir+"/examples", path)
}

// Read reads a file against a loaded world's root package, in the same
// version (with or without the pending change) that the world was loaded
// as. A file in tests/ holds tests; any other file holds facts. Read returns
// an error only when the file cannot be read at all.
func Read(l load.Loaded, path string) (File, []definitions.Diagnostic, error) {
	data, err := l.Source.ReadFile(path)
	if err != nil {
		return File{}, nil, fmt.Errorf("read %s: %w", path, err)
	}
	f, ds := Parse(l, definitions.Content{Path: path, Data: data})
	return f, ds, nil
}

// Parse reads a file of facts or a test file whose whole contents the
// caller passes in, as Read does.
func Parse(l load.Loaded, c definitions.Content) (File, []definitions.Diagnostic) {
	path := c.Path
	raw, ds := source.Parse(path, c.Data)
	sf, sds := source.Select(raw, l.Version)
	ds = append(ds, sds...)
	pkg := l.World.Packages[l.World.Root]
	scope, sds := load.ResolveScope(l.Source, l.World.Packages, pkg, sf)
	ds = append(ds, sds...)
	unused := load.DropUnusedOfFailed(source.FindUnusedImports(raw), sds, sf)
	ds = append(ds, unused...)
	out := File{Path: path, Scope: scope, Graph: engine.MakeGraph(), Unused: unused}
	inTests := IsInTests(pkg, path)
	var links []factLink
	for _, e := range sf.Entries {
		if other, ok := findDefinitionNamed(pkg, e.Name); ok {
			ds = append(ds, diag.Make(e.Pos, "FL8", "%s is the name of the definition %s in package %s, also when case is ignored; statements in a test file or a file of facts need their own names", e.Name, other, pkg.Name))
			continue
		}
		sort := definitions.Sort(e.Is)
		switch {
		case sort == definitions.SortFact && inTests:
			ds = append(ds, diag.Make(e.Pos, "FL4", "%s is a Fact; in tests/, a fact goes under facts: of the test that uses it, and a file of facts goes in examples/", e.Name))
		case sort == definitions.SortFact:
			m, ok := source.ReadMap(path, e.Node, &ds)
			if !ok {
				continue
			}
			reportUnknownKeys(m, []string{"is", "kind", "fields", "links"}, "a fact has is, kind, fields and links", "FL2", &ds)
			out.Facts++
			links = append(links, readFact(l.World, scope, path, &out.Graph, e.Name, e.Pos, m, &ds)...)
		case (sort == definitions.SortTest || sort == definitions.SortAcceptanceTest) && !inTests:
			ds = append(ds, diag.Make(e.Pos, "FL4", "%s is a %s; those belong in tests/, and a file of facts holds only facts", e.Name, sort))
		case sort == definitions.SortAcceptanceTest:
			out.Acceptance = append(out.Acceptance, e)
		case sort == definitions.SortTest:
			out.Tests = append(out.Tests, readTest(l.World, pkg, scope, path, e, &ds))
		case inTests && e.Is == "Question":
			ds = append(ds, diag.Make(e.Pos, "FL4", "%s says is: Question; a statement in tests/ is a Test, and a test pins what a pattern finds with expect: matches:", e.Name))
		case inTests:
			ds = append(ds, diag.Make(e.Pos, "FL4", "%s says is: %s; a statement in tests/ is a Test or an AcceptanceTest", e.Name, e.Is))
		default:
			ds = append(ds, diag.Make(e.Pos, "FL4", "%s says is: %s; a file of facts holds only facts", e.Name, e.Is))
		}
	}
	addLinks(&out.Graph, links, "a fact in this file", &ds)
	out.Futures = l.Futures.Extend(sf)
	out.Unused = out.Futures.Mark(out.Unused)
	return out, out.Futures.Mark(ds)
}

// readTest reads the facts listed under a test's facts: key. Each fact is a
// mapping with a name and needs no is: key.
func readTest(w definitions.World, pkg definitions.LoadedPackage, scope map[string]lang.Ref, path string, e source.Entry, ds *[]definitions.Diagnostic) Test {
	t := Test{Entry: e, Graph: engine.MakeGraph()}
	m, ok := source.ReadMap(path, e.Node, ds)
	if !ok {
		return t
	}
	n, ok := source.Get(m, "facts")
	if !ok {
		return t
	}
	t.Graph, t.Facts = readList(w, pkg, scope, path, e.Name, "facts", n, ds)
	t.Listed = n.Kind != yaml.SequenceNode || len(n.Content) > 0
	return t
}

func readList(w definitions.World, pkg definitions.LoadedPackage, scope map[string]lang.Ref, path, owner, key string, n *yaml.Node, ds *[]definitions.Diagnostic) (definitions.Graph, int) {
	g := engine.MakeGraph()
	count := 0
	pos := source.Locate(path, n)
	if n.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.Make(pos, "TS19", "%s of %s is a list of facts, each with name, kind, fields and links", key, owner))
		return g, 0
	}
	var links []factLink
	seen := map[string]bool{}
	for _, item := range n.Content {
		fm, ok := source.ReadMap(path, item, ds)
		if !ok {
			continue
		}
		if p, ok := findPair(fm, "is"); ok {
			*ds = append(*ds, diag.Make(p.Pos, "TS19", "a fact under %s needs no is:; everything under %s is a fact", key, key))
		}
		reportUnknownKeys(fm, []string{"is", "name", "kind", "fields", "links"}, "a fact of "+owner+" has name, kind, fields and links", "TS19", ds)
		name, ok := source.GetScalar(fm, "name", ds)
		if !ok || name == "" {
			*ds = append(*ds, diag.Make(fm.Pos, "TS19", "a fact under %s needs name:", key))
			continue
		}
		if seen[name] {
			*ds = append(*ds, diag.Make(fm.Pos, "TS19", "%s is already a fact of %s", name, owner))
			continue
		}
		seen[name] = true
		if other, ok := findDefinitionNamed(pkg, name); ok {
			*ds = append(*ds, diag.Make(fm.Pos, "FL8", "%s is the name of the definition %s in package %s, also when case is ignored; facts need their own names", name, other, pkg.Name))
			continue
		}
		count++
		links = append(links, readFact(w, scope, path, &g, name, fm.Pos, fm, ds)...)
	}
	addLinks(&g, links, "a fact of "+owner, ds)
	return g, count
}

func reportUnknownKeys(m source.Map, allowed []string, what, rule string, ds *[]definitions.Diagnostic) {
	for _, p := range m.Pairs {
		if !slices.Contains(allowed, p.Key) {
			*ds = append(*ds, diag.Make(p.Pos, rule, "%s is not allowed here; %s", p.Key, what))
		}
	}
}

func findPair(m source.Map, key string) (source.Pair, bool) {
	for _, p := range m.Pairs {
		if p.Key == key {
			return p, true
		}
	}
	return source.Pair{}, false
}

// addLinks adds the links of a set of facts once every fact in the set is
// known. A link must point to a fact in the same set.
func addLinks(g *definitions.Graph, links []factLink, where string, ds *[]definitions.Diagnostic) {
	for _, fl := range links {
		if !engine.HasNode(*g, fl.to) {
			*ds = append(*ds, diag.Make(fl.pos, "FC5", "%s is not %s", fl.to, where))
			continue
		}
		from, to := fl.from, fl.to
		if fl.ref.Inverted {
			from, to = to, from
		}
		engine.Add(g, engine.MakeLinkFact(from, fl.ref.Q, to), definitions.Reason{Type: definitions.ReasonStated, Pos: fl.pos})
	}
}

// findDefinitionNamed finds the package's definition with a given name,
// ignoring case.
func findDefinitionNamed(pkg definitions.LoadedPackage, name string) (string, bool) {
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
	pos  definitions.Pos
}

// readFact records a fact's kind and fields in a graph, and returns its
// links, to be added once every fact in the same set is known.
func readFact(w definitions.World, scope map[string]lang.Ref, path string, g *definitions.Graph, id string, pos definitions.Pos, m source.Map, ds *[]definitions.Diagnostic) []factLink {
	// Add the id even when the kind is unknown, so links to it raise no
	// further problems.
	engine.AddNode(g, id, pos)
	kindName, ok := source.GetScalar(m, "kind", ds)
	if !ok {
		*ds = append(*ds, diag.Make(pos, "FC1", "fact %s needs kind:", id))
		return nil
	}
	kref, ok := load.Resolve(scope, kindName, definitions.SortKind, pos, "FC1", ds)
	if !ok {
		return nil
	}
	if world.IsUnion(w, kref.Q) {
		*ds = append(*ds, diag.Make(pos, "KD10", "%s is a union; a fact names one of its listed kinds", kindName))
		return nil
	}
	if world.HasNoFactsOfItsOwn(w, kref.Q) {
		*ds = append(*ds, diag.Make(pos, "KD25", "%s has no facts of its own; a fact names a kind that extends it", kindName))
		return nil
	}
	engine.Add(g, engine.MakeKindFact(id, kref.Q), definitions.Reason{Type: definitions.ReasonStated, Pos: pos})
	if n, ok := source.Get(m, "fields"); ok {
		if fm, ok := source.ReadMap(path, n, ds); ok {
			for _, p := range fm.Pairs {
				f, _, ok := world.FindField(w, kref.Q, p.Key)
				if !ok {
					*ds = append(*ds, diag.Make(p.Pos, "FC2", "%s is not a field of %s", p.Key, kindName))
					continue
				}
				v, ok := load.ReadValue(path, p.Value, ds)
				if !ok {
					continue
				}
				for _, msg := range value.Validate(w, f.Schema, v) {
					*ds = append(*ds, diag.Make(p.Pos, "FC4", "%s: %s", p.Key, msg))
				}
				engine.Add(g, engine.MakeFieldFact(id, p.Key, v), definitions.Reason{Type: definitions.ReasonStated, Pos: p.Pos})
			}
		}
	}
	engine.AddDefaults(w, g, id, kref.Q, definitions.Reason{Type: definitions.ReasonDefault})
	n, ok := source.Get(m, "links")
	if !ok {
		return nil
	}
	lm, ok := source.ReadMap(path, n, ds)
	if !ok {
		return nil
	}
	var links []factLink
	for _, p := range lm.Pairs {
		ref, ok := scope[p.Key]
		if ref.Broken {
			continue
		}
		if !ok || ref.Sort != definitions.SortLink {
			*ds = append(*ds, diag.Make(p.Pos, "FC2", "%s is not a link that this file imports", p.Key))
			continue
		}
		if world.TouchesActor(w, ref.Q) {
			*ds = append(*ds, diag.Make(p.Pos, "AT4", "%s starts or ends at an actor, and no fact links to an actor", p.Key))
			continue
		}
		start, _ := world.FindLinkEnds(w, ref.Q, ref.Inverted)
		if !world.IsA(w, kref.Q, start) {
			*ds = append(*ds, diag.Make(p.Pos, "FC2", "%s starts at a %s, so a %s cannot have it", p.Key, start.Name, kindName))
			continue
		}
		targets, ok := source.ReadStrings(path, p.Value, ds)
		if !ok {
			continue
		}
		for _, t := range targets {
			links = append(links, factLink{from: id, ref: ref, to: t, pos: p.Pos})
		}
	}
	return links
}
