// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/value"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/world"
)

func run(w definitions.World, strata [][]definitions.QName, g definitions.Graph) definitions.Result {
	var problems []definitions.Diagnostic
	addBuiltins(w, &g)
	for _, stratum := range strata {
		for {
			changed := false
			for _, q := range stratum {
				added, ps := applyDerivative(w, &g, w.Statements[q])
				problems = append(problems, ps...)
				changed = changed || added
			}
			if addBuiltins(w, &g) {
				changed = true
			}
			if !changed {
				break
			}
		}
	}
	res := definitions.Result{Graph: g}
	for _, q := range w.Order {
		st := w.Statements[q]
		if st.Type == definitions.RuleConstraint {
			res.Violations = append(res.Violations, findViolations(w, g, st)...)
		}
	}
	res.Violations = append(res.Violations, countViolations(w, g)...)
	res.Violations = append(res.Violations, findIDViolations(w, g)...)
	problems = append(problems, findLinkProblems(w, g)...)
	problems = append(problems, findFieldProblems(w, g)...)
	problems = append(problems, findUnionProblems(w, g)...)
	res.Problems = diag.Sort(problems)
	return res
}

// addBuiltins adds the facts that under and chains imply, and the field
// defaults that each kind brings, until nothing new appears. It reports
// whether it added anything.
func addBuiltins(w definitions.World, g *definitions.Graph) bool {
	grew := false
	for {
		changed := false
		for _, f := range slices.Clone(g.Order) {
			switch f.Type {
			case definitions.FactLink:
				e := f.Edge
				link := w.Links[e.Link]
				if link.Under != nil && Add(g, MakeLinkFact(e.From, *link.Under, e.To), definitions.Reason{Type: definitions.ReasonUnder, Premises: []definitions.Fact{f}}) {
					changed = true
				}
				if !link.Chains {
					continue
				}
				for _, next := range slices.Clone(g.Out[e.To][e.Link]) {
					if Add(g, MakeLinkFact(e.From, e.Link, next), definitions.Reason{Type: definitions.ReasonChains, Premises: []definitions.Fact{f, MakeLinkFact(e.To, e.Link, next)}}) {
						changed = true
					}
				}
			case definitions.FactKind:
				if AddDefaults(w, g, f.Node, f.Kind, definitions.Reason{Type: definitions.ReasonDefault, Premises: []definitions.Fact{f}}) {
					changed = true
				}
			default:
				// A field value implies nothing.
			}
		}
		if !changed {
			return grew
		}
		grew = true
	}
}

func addDefaults(w definitions.World, g *definitions.Graph, id string, kind definitions.QName, r definitions.Reason) bool {
	added := false
	for _, f := range world.ListFields(w, kind) {
		if f.Schema.Default == nil {
			continue
		}
		if _, ok := g.Fields[id][f.Name]; ok {
			continue
		}
		if Add(g, MakeFieldFact(id, f.Name, *f.Schema.Default), definitions.Reason{Type: r.Type, Pos: f.Pos, Premises: r.Premises}) {
			added = true
		}
	}
	return added
}

func applyDerivative(w definitions.World, g *definitions.Graph, st definitions.Statement) (bool, []definitions.Diagnostic) {
	added := false
	var problems []definitions.Diagnostic
	vars := ListBlockVars(st.Match)
	for _, m := range Find(w, *g, st.Match, nil, false) {
		reason := definitions.Reason{Type: definitions.ReasonDerivative, Derivative: st.Q, Bindings: sortBindings(m.Env, vars), Premises: m.Premises}
		for _, d := range st.Derive {
			f, ok := buildDerivedFact(*g, d, m.Env)
			if !ok {
				continue
			}
			if f.Type == definitions.FactField {
				if cur, set := g.Fields[f.Node][f.Field]; set {
					switch {
					case value.IsEqual(cur, f.Value):
						// The derivative agrees with the field's value.
					case SetDefault(g, f, reason):
						added = true
					default:
						problems = append(problems, diag.Make(d.Pos, "DV15", "derivative %s sets %s of %s to %s, but it is already %s; a field has one value", st.Q.Name, f.Field, f.Node, value.Format(f.Value), value.Format(cur)))
					}
					continue
				}
			}
			if Add(g, f, reason) {
				added = true
			}
		}
	}
	return added, problems
}

func buildDerivedFact(g definitions.Graph, d definitions.Derivation, env map[string]string) (definitions.Fact, bool) {
	switch d.Type {
	case definitions.DeriveLink:
		from, to := env[d.From], env[d.To]
		if d.Inv {
			from, to = to, from
		}
		return MakeLinkFact(from, d.Link, to), from != "" && to != ""
	case definitions.DeriveKind:
		return MakeKindFact(env[d.Node], d.Kind), env[d.Node] != ""
	case definitions.DeriveField:
		vs, _, ok := readOperandValues(g, env, d.SetTo)
		if !ok || len(vs) != 1 {
			return definitions.Fact{}, false
		}
		return MakeFieldFact(env[d.Node], d.Field, vs[0]), env[d.Node] != ""
	default:
		return definitions.Fact{}, false
	}
}

func findRows(w definitions.World, g definitions.Graph, st definitions.Statement) []map[string]string {
	var out []map[string]string
	rg := prepareRDF(w, g)
	for _, m := range find(w, g, rg, st.Match, nil, false) {
		if len(st.Unless) > 0 {
			if _, ok := evaluateConditions(w, g, rg, st.Unless, m); ok {
				continue
			}
		}
		out = append(out, m.Env)
	}
	return out
}

func findViolations(w definitions.World, g definitions.Graph, st definitions.Statement) []definitions.Violation {
	var out []definitions.Violation
	vars := ListBlockVars(st.Match)
	rg := prepareRDF(w, g)
	for _, m := range find(w, g, rg, st.Match, nil, false) {
		if len(st.Unless) > 0 {
			if _, ok := evaluateConditions(w, g, rg, st.Unless, m); ok {
				continue
			}
		}
		out = append(out, definitions.Violation{
			Constraint: st.Q,
			Pos:        st.Pos,
			Bindings:   sortBindings(m.Env, vars),
			Message:    Render(g, st.Message, m.Env),
			Premises:   m.Premises,
		})
	}
	return out
}

// countViolations reports each thing that has more or fewer of a link than
// a count on one of its kinds allows (KD17). It counts the distinct things
// at the link's other end, stated and derived together.
func countViolations(w definitions.World, g definitions.Graph) []definitions.Violation {
	var out []definitions.Violation
	for _, id := range g.Nodes {
		var seen []definitions.QName
		for _, k := range g.Kinds[id] {
			for _, s := range world.ListSupers(w, k) {
				if slices.Contains(seen, s) {
					continue
				}
				seen = append(seen, s)
				kind := w.Kinds[s]
				for _, c := range kind.Links {
					others := g.Out[id][c.Link]
					if c.Inverted {
						others = g.In[id][c.Link]
					}
					n := len(others)
					fewest, most := lang.CountRange(c)
					if n >= fewest && (most < 0 || n <= most) {
						continue
					}
					_, far := world.FindLinkEnds(w, c.Link, c.Inverted)
					from, to := id, addArticle(far.Name)
					if c.Inverted {
						from, to = to, from
					}
					v := definitions.Violation{
						Constraint: definitions.QName{Pkg: s.Pkg, Name: s.Name + "." + c.Name},
						Count:      &definitions.CountRef{Kind: s, Link: c.Link, Inverted: c.Inverted},
						Pos:        c.Pos,
						Bindings:   []definitions.Binding{{Var: "$thing", ID: id}},
						Message:    fmt.Sprintf("%s: %s needs %s, and %s has %d", world.RenderReads(w, c.Link, from, to), addArticle(s.Name), lang.CountText(c), id, n),
					}
					for _, o := range others {
						f := MakeLinkFact(id, c.Link, o)
						if c.Inverted {
							f = MakeLinkFact(o, c.Link, id)
						}
						v.Premises = append(v.Premises, f)
					}
					out = append(out, v)
				}
			}
		}
	}
	return out
}

// addArticle puts "a" or "an" before a kind's name.
func addArticle(name string) string {
	if name != "" && strings.ContainsRune("AEIOU", rune(name[0])) {
		return "an " + name
	}
	return "a " + name
}

func render(g definitions.Graph, msg string, env map[string]string) string {
	return MessageVar.ReplaceAllStringFunc(msg, func(s string) string {
		sub := MessageVar.FindStringSubmatch(s)
		id, ok := env[sub[1]]
		switch {
		case !ok:
			return s
		case sub[2] == "":
			return id
		}
		v, ok := g.Fields[id][sub[2]]
		if !ok {
			return "not set"
		}
		return value.Format(v)
	})
}

// findLinkProblems reports each link whose ends do not have the kinds the link
// joins.
func findLinkProblems(w definitions.World, g definitions.Graph) []definitions.Diagnostic {
	var out []definitions.Diagnostic
	for _, f := range g.Order {
		if f.Type != definitions.FactLink {
			continue
		}
		e := f.Edge
		link := w.Links[e.Link]
		for _, end := range []struct {
			id   string
			want definitions.QName
		}{{e.From, link.From}, {e.To, link.To}} {
			if !isThingA(w, g, end.id, end.want) {
				out = append(out, diag.Make(g.Pos[end.id], "FC5", "%s links %s to %s, but %s is not a %s", e.Link.Name, e.From, e.To, end.id, end.want.Name))
			}
		}
	}
	return out
}

// findFieldProblems reports, for each thing, every field that one of its kinds
// requires and the thing has no value for, and every field the thing has
// that none of its kinds lists.
func findFieldProblems(w definitions.World, g definitions.Graph) []definitions.Diagnostic {
	var out []definitions.Diagnostic
	for _, id := range g.Nodes {
		listed := map[string]bool{}
		for _, k := range g.Kinds[id] {
			for _, f := range world.ListFields(w, k) {
				listed[f.Name] = true
				if f.Optional || f.Schema.Default != nil {
					continue
				}
				if _, ok := g.Fields[id][f.Name]; !ok {
					out = append(out, diag.Make(g.Pos[id], "FC3", "%s needs %s, which every %s has", id, f.Name, k.Name))
				}
			}
		}
		for name := range g.Fields[id] {
			if !listed[name] {
				out = append(out, diag.Make(g.Pos[id], "FC3", "%s has %s, which none of its kinds lists", id, name))
			}
		}
	}
	return out
}

// findUnionProblems reports each thing that has more than one of the kinds a
// union lists.
func findUnionProblems(w definitions.World, g definitions.Graph) []definitions.Diagnostic {
	var out []definitions.Diagnostic
	for _, u := range world.ListUnions(w) {
		for _, id := range g.Nodes {
			var is []string
			for _, l := range u.OneOf {
				if isThingA(w, g, id, l) {
					is = append(is, l.Name)
				}
			}
			if len(is) > 1 {
				out = append(out, diag.Make(g.Pos[id], "KD11", "%s is a %s, so it must be exactly one of its kinds, but it is %s", id, u.Q.Name, strings.Join(is, " and ")))
			}
		}
	}
	return out
}

func describeFact(w definitions.World, f definitions.Fact) string {
	switch f.Type {
	case definitions.FactLink:
		return world.RenderReads(w, f.Edge.Link, f.Edge.From, f.Edge.To)
	case definitions.FactKind:
		return f.Node + " is a " + f.Kind.Name
	default:
		return f.Node + " has " + f.Field + " " + value.Format(f.Value)
	}
}

func formatBindings(bs []definitions.Binding) string {
	parts := make([]string, 0, len(bs))
	for _, b := range bs {
		parts = append(parts, b.Var+" = "+b.ID)
	}
	return strings.Join(parts, ", ")
}
