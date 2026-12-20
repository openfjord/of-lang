// SPDX-License-Identifier: Apache-2.0

package check

import (
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"go.yaml.in/yaml/v3"
)

// FindOrphans reports each kind, value type and actor of the root package
// that nothing connects to the rest of the package (PK21), and each doc that
// nothing connects (DC5). A
// definition is connected when a different definition of the package refers
// to it, when the manifest exports it or opens it in openFor, or, for a doc,
// when an acceptance test covers it. Facts and tests connect nothing else. A
// future definition is never reported.
func FindOrphans(l load.Loaded) []definitions.Diagnostic {
	w := l.World
	root := w.Root
	pkg := w.Packages[root]
	used := map[definitions.QName]bool{}
	mark := func(q definitions.QName) {
		if q.Pkg == root {
			used[q] = true
		}
	}
	var markSchema func(s definitions.Schema)
	markSchema = func(s definitions.Schema) {
		if s.HasRef {
			mark(s.Ref)
		}
		if s.Items != nil {
			markSchema(*s.Items)
		}
		for _, p := range s.Properties {
			markSchema(p.Schema)
		}
		for _, o := range s.OneOf {
			markSchema(o)
		}
	}
	for _, k := range w.Kinds {
		if k.Q.Pkg != root {
			continue
		}
		if k.Extends != nil {
			mark(*k.Extends)
			mark(k.Q)
		}
		for _, q := range k.OneOf {
			mark(q)
			mark(k.Q)
		}
		for _, f := range k.Fields {
			markSchema(f.Schema)
		}
		for _, d := range k.Docs {
			mark(d)
		}
	}
	for _, lk := range w.Links {
		if lk.Q.Pkg == root {
			mark(lk.From)
			mark(lk.To)
		}
	}
	for _, vt := range w.ValueTypes {
		if vt.Q.Pkg != root {
			continue
		}
		// A value type that names itself does not connect itself.
		own := used[vt.Q]
		markSchema(vt.Schema)
		if !own {
			delete(used, vt.Q)
		}
	}
	for _, q := range w.Order {
		if q.Pkg == root {
			markStatement(w.Statements[q], mark)
		}
	}
	for _, a := range w.Actions {
		if a.Q.Pkg != root {
			continue
		}
		mark(a.Target)
		for _, ac := range a.Actors {
			mark(ac.Actor)
		}
		for _, d := range a.Docs {
			mark(d)
		}
	}
	ex := pkg.Manifest.Exports
	for _, list := range [][]string{ex.Kinds, ex.ValueTypes, ex.Actors} {
		for _, n := range list {
			mark(definitions.QName{Pkg: root, Name: n})
		}
	}
	for _, p := range pkg.Manifest.OpenFor {
		if p.Extend != "" {
			mark(definitions.QName{Pkg: root, Name: p.Extend})
		}
	}
	for _, q := range listCoveredDocs(l) {
		mark(q)
	}
	future := map[string]bool{}
	for _, path := range pkg.Files {
		for _, e := range l.Files[path].Entries {
			if e.Future {
				future[e.Name] = true
			}
		}
	}
	var ds []definitions.Diagnostic
	report := func(q definitions.QName, pos definitions.Pos, sort, referrers string) {
		if used[q] || future[q.Name] {
			return
		}
		ds = append(ds, diag.Make(pos, "PK21", "%s %s connects to nothing in the package: %s refers to it; connect it, or mark it future: true", sort, q.Name, referrers))
	}
	for _, k := range sortByPos(w.Kinds, func(k definitions.Kind) definitions.Pos { return k.Pos }) {
		if k.Q.Pkg == root {
			report(k.Q, k.Pos, "kind", "no link, union, extends, rule or action")
		}
	}
	for _, vt := range sortByPos(w.ValueTypes, func(v definitions.ValueType) definitions.Pos { return v.Pos }) {
		if vt.Q.Pkg == root {
			report(vt.Q, vt.Pos, "value type", "no field")
		}
	}
	for _, a := range sortByPos(w.Actors, func(a definitions.Actor) definitions.Pos { return a.Pos }) {
		if a.Q.Pkg == root {
			report(a.Q, a.Pos, "actor", "no link or action")
		}
	}
	ds = append(ds, findLoneDocs(l, used)...)
	return ds
}

// findLoneDocs reports each doc of the root package that nothing connects
// (DC5): no kind, action or acceptance test lists one of its names, and no
// different doc of defs/, nor the README, refers to it.
func findLoneDocs(l load.Loaded, used map[definitions.QName]bool) []definitions.Diagnostic {
	w := l.World
	pkg := w.Packages[w.Root]
	connected := map[string]bool{}
	for q, d := range w.Docs {
		if q.Pkg == w.Root && used[q] {
			connected[d.Path] = true
		}
	}
	referrers := pkg.Docs
	if pkg.Readme != "" {
		referrers = append(slices.Clone(pkg.Docs), pkg.Readme)
	}
	for _, doc := range referrers {
		for _, target := range listDocTargets(l.Source, doc) {
			if target != doc {
				connected[target] = true
			}
		}
	}
	var ds []definitions.Diagnostic
	for _, doc := range pkg.Docs {
		if !connected[doc] {
			ds = append(ds, diag.Make(definitions.Pos{File: doc, Line: 1, Column: 1}, "DC5", "this doc connects to nothing: no kind, action or acceptance test lists one of its names, and no other doc refers to it"))
		}
	}
	return ds
}

// markStatement marks each kind that a rule names: in its match, its
// conditions, its nested blocks, and what it derives.
func markStatement(st definitions.Statement, mark func(definitions.QName)) {
	markBlock(st.Match, mark)
	markConditions(st.Unless, mark)
	for _, d := range st.Derive {
		if d.Type == definitions.DeriveKind {
			mark(d.Kind)
		}
	}
}

func markBlock(b definitions.Block, mark func(definitions.QName)) {
	for _, k := range b.Kinds {
		mark(k.Kind)
	}
	for _, li := range b.Links {
		mark(li.From.Kind)
		mark(li.To.Kind)
	}
	markConditions(b.Filter, mark)
}

func markConditions(cs []definitions.Condition, mark func(definitions.QName)) {
	for _, c := range cs {
		if c.Type == definitions.CondIsA {
			mark(c.Kind)
		}
		if c.Block != nil {
			markBlock(*c.Block, mark)
		}
		markConditions(c.Any, mark)
	}
}

// listCoveredDocs lists the docs of the root package that an acceptance test
// in tests/ covers. Each name resolves through the scope of its test file. A
// test file that cannot be read covers nothing; the test command reports its
// problems.
func listCoveredDocs(l load.Loaded) []definitions.QName {
	pkg := l.World.Packages[l.World.Root]
	var out []definitions.QName
	for _, path := range pkg.Tests {
		data, err := l.Source.ReadFile(path)
		if err != nil {
			continue
		}
		raw, _ := source.Parse(path, data)
		f, _ := source.ReadStatements(raw)
		var scope map[string]lang.Ref
		for _, e := range f.Entries {
			if e.Is != string(definitions.SortAcceptanceTest) || e.Node == nil || e.Node.Kind != yaml.MappingNode {
				continue
			}
			if scope == nil {
				scope, _ = load.ResolveScope(l.Source, l.World.Packages, pkg, f)
			}
			for i := 0; i+1 < len(e.Node.Content); i += 2 {
				if e.Node.Content[i].Value != "covers" {
					continue
				}
				for _, item := range e.Node.Content[i+1].Content {
					if ref, ok := scope[item.Value]; ok && !ref.Broken && ref.Sort == definitions.SortDoc {
						out = append(out, ref.Q)
					}
				}
			}
		}
	}
	return out
}
