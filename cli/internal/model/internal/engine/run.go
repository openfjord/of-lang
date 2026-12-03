// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/value"
	"github.com/openfjord/of-lang/cli/internal/model/internal/world"
)

func run(w lang.World, strata [][]lang.QName, g Graph) Result {
	var problems []diag.Diagnostic
	builtins(w, &g)
	for _, stratum := range strata {
		for {
			changed := false
			for _, q := range stratum {
				added, ps := applyDerivative(w, &g, w.Statements[q])
				problems = append(problems, ps...)
				changed = changed || added
			}
			if builtins(w, &g) {
				changed = true
			}
			if !changed {
				break
			}
		}
	}
	res := Result{Graph: g}
	for _, q := range w.Order {
		st := w.Statements[q]
		if st.Type == lang.RuleConstraint {
			res.Violations = append(res.Violations, violations(w, g, st)...)
		}
	}
	res.Violations = append(res.Violations, countViolations(w, g)...)
	res.Violations = append(res.Violations, idViolations(w, g)...)
	problems = append(problems, linkProblems(w, g)...)
	problems = append(problems, fieldProblems(w, g)...)
	problems = append(problems, unionProblems(w, g)...)
	res.Problems = diag.Sorted(problems)
	return res
}

// builtins adds the facts that under and chains imply, and the field
// defaults that each kind brings, until nothing new appears. It reports
// whether it added anything.
func builtins(w lang.World, g *Graph) bool {
	grew := false
	for {
		changed := false
		for _, f := range slices.Clone(g.Order) {
			switch f.Type {
			case FactLink:
				e := f.Edge
				link := w.Links[e.Link]
				if link.Under != nil && Add(g, LinkFact(e.From, *link.Under, e.To), Reason{Type: ReasonUnder, Premises: []Fact{f}}) {
					changed = true
				}
				if !link.Chains {
					continue
				}
				for _, next := range slices.Clone(g.out[e.To][e.Link]) {
					if Add(g, LinkFact(e.From, e.Link, next), Reason{Type: ReasonChains, Premises: []Fact{f, LinkFact(e.To, e.Link, next)}}) {
						changed = true
					}
				}
			case FactKind:
				if AddDefaults(w, g, f.Node, f.Kind, Reason{Type: ReasonDefault, Premises: []Fact{f}}) {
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

func addDefaults(w lang.World, g *Graph, id string, kind lang.QName, r Reason) bool {
	added := false
	for _, f := range world.Fields(w, kind) {
		if f.Schema.Default == nil {
			continue
		}
		if _, ok := g.Fields[id][f.Name]; ok {
			continue
		}
		if Add(g, FieldFact(id, f.Name, *f.Schema.Default), Reason{Type: r.Type, Pos: f.Pos, Premises: r.Premises}) {
			added = true
		}
	}
	return added
}

func applyDerivative(w lang.World, g *Graph, st lang.Statement) (bool, []diag.Diagnostic) {
	added := false
	var problems []diag.Diagnostic
	vars := BlockVars(st.Match)
	for _, m := range Find(w, *g, st.Match, nil, false) {
		reason := Reason{Type: ReasonDerivative, Derivative: st.Q, Bindings: sortedBindings(m.Env, vars), Premises: m.Premises}
		for _, d := range st.Derive {
			f, ok := derived(*g, d, m.Env)
			if !ok {
				continue
			}
			if f.Type == FactField {
				if cur, set := g.Fields[f.Node][f.Field]; set {
					switch {
					case value.Equal(cur, f.Value):
						// The derivative agrees with the field's value.
					case SetDefault(g, f, reason):
						added = true
					default:
						problems = append(problems, diag.New(d.Pos, "DV15", "derivative %s sets %s of %s to %s, but it is already %s; a field has one value", st.Q.Name, f.Field, f.Node, value.Format(f.Value), value.Format(cur)))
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

func derived(g Graph, d lang.Derivation, env map[string]string) (Fact, bool) {
	switch d.Type {
	case lang.DeriveLink:
		from, to := env[d.From], env[d.To]
		if d.Inv {
			from, to = to, from
		}
		return LinkFact(from, d.Link, to), from != "" && to != ""
	case lang.DeriveKind:
		return KindFact(env[d.Node], d.Kind), env[d.Node] != ""
	case lang.DeriveField:
		vs, _, ok := operandValues(g, env, d.SetTo)
		if !ok || len(vs) != 1 {
			return Fact{}, false
		}
		return FieldFact(env[d.Node], d.Field, vs[0]), env[d.Node] != ""
	default:
		return Fact{}, false
	}
}

func rows(w lang.World, g Graph, st lang.Statement) []map[string]string {
	var out []map[string]string
	for _, m := range Find(w, g, st.Match, nil, false) {
		if len(st.Unless) > 0 {
			if _, ok := allHold(w, g, st.Unless, m); ok {
				continue
			}
		}
		out = append(out, m.Env)
	}
	return out
}

func violations(w lang.World, g Graph, st lang.Statement) []Violation {
	var out []Violation
	vars := BlockVars(st.Match)
	for _, m := range Find(w, g, st.Match, nil, false) {
		if len(st.Unless) > 0 {
			if _, ok := allHold(w, g, st.Unless, m); ok {
				continue
			}
		}
		out = append(out, Violation{
			Constraint: st.Q,
			Pos:        st.Pos,
			Bindings:   sortedBindings(m.Env, vars),
			Message:    Render(g, st.Message, m.Env),
			Premises:   m.Premises,
		})
	}
	return out
}

// countViolations reports each thing that has more or fewer of a link than
// a count on one of its kinds allows (KD17). It counts the distinct things
// at the link's other end, stated and derived together.
func countViolations(w lang.World, g Graph) []Violation {
	var out []Violation
	for _, id := range g.Nodes {
		var seen []lang.QName
		for _, k := range g.Kinds[id] {
			for _, s := range world.Supers(w, k) {
				if slices.Contains(seen, s) {
					continue
				}
				seen = append(seen, s)
				kind := w.Kinds[s]
				for _, c := range kind.Links {
					others := g.out[id][c.Link]
					if c.Inverted {
						others = g.in[id][c.Link]
					}
					n := len(others)
					fewest, most := c.Range()
					if n >= fewest && (most < 0 || n <= most) {
						continue
					}
					_, far := world.LinkEnds(w, c.Link, c.Inverted)
					from, to := id, article(far.Name)
					if c.Inverted {
						from, to = to, from
					}
					v := Violation{
						Constraint: lang.QName{Pkg: s.Pkg, Name: s.Name + "." + c.Name},
						Count:      &CountRef{Kind: s, Link: c.Link, Inverted: c.Inverted},
						Pos:        c.Pos,
						Bindings:   []Binding{{Var: "$thing", ID: id}},
						Message:    fmt.Sprintf("%s: %s needs %s, and %s has %d", world.Reads(w, c.Link, from, to), article(s.Name), c.Text(), id, n),
					}
					for _, o := range others {
						f := LinkFact(id, c.Link, o)
						if c.Inverted {
							f = LinkFact(o, c.Link, id)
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

// article puts "a" or "an" before a kind's name.
func article(name string) string {
	if name != "" && strings.ContainsRune("AEIOU", rune(name[0])) {
		return "an " + name
	}
	return "a " + name
}

func render(g Graph, msg string, env map[string]string) string {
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

// linkProblems reports each link whose ends do not have the kinds the link
// joins.
func linkProblems(w lang.World, g Graph) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, f := range g.Order {
		if f.Type != FactLink {
			continue
		}
		e := f.Edge
		link := w.Links[e.Link]
		for _, end := range []struct {
			id   string
			want lang.QName
		}{{e.From, link.From}, {e.To, link.To}} {
			if !thingIsA(w, g, end.id, end.want) {
				out = append(out, diag.New(g.Pos[end.id], "FC5", "%s links %s to %s, but %s is not a %s", e.Link.Name, e.From, e.To, end.id, end.want.Name))
			}
		}
	}
	return out
}

// fieldProblems reports, for each thing, every field that one of its kinds
// requires and the thing has no value for, and every field the thing has
// that none of its kinds lists.
func fieldProblems(w lang.World, g Graph) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, id := range g.Nodes {
		listed := map[string]bool{}
		for _, k := range g.Kinds[id] {
			for _, f := range world.Fields(w, k) {
				listed[f.Name] = true
				if f.Optional || f.Schema.Default != nil {
					continue
				}
				if _, ok := g.Fields[id][f.Name]; !ok {
					out = append(out, diag.New(g.Pos[id], "FC3", "%s needs %s, which every %s has", id, f.Name, k.Name))
				}
			}
		}
		for name := range g.Fields[id] {
			if !listed[name] {
				out = append(out, diag.New(g.Pos[id], "FC3", "%s has %s, which none of its kinds lists", id, name))
			}
		}
	}
	return out
}

// unionProblems reports each thing that has more than one of the kinds a
// union lists.
func unionProblems(w lang.World, g Graph) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, u := range world.Unions(w) {
		for _, id := range g.Nodes {
			var is []string
			for _, l := range u.OneOf {
				if thingIsA(w, g, id, l) {
					is = append(is, l.Name)
				}
			}
			if len(is) > 1 {
				out = append(out, diag.New(g.Pos[id], "KD11", "%s is a %s, so it must be exactly one of its kinds, but it is %s", id, u.Q.Name, strings.Join(is, " and ")))
			}
		}
	}
	return out
}

func sentence(w lang.World, f Fact) string {
	switch f.Type {
	case FactLink:
		return world.Reads(w, f.Edge.Link, f.Edge.From, f.Edge.To)
	case FactKind:
		return f.Node + " is a " + f.Kind.Name
	default:
		return f.Node + " has " + f.Field + " " + value.Format(f.Value)
	}
}

func bindingsText(bs []Binding) string {
	parts := make([]string, 0, len(bs))
	for _, b := range bs {
		parts = append(parts, b.Var+" = "+b.ID)
	}
	return strings.Join(parts, ", ")
}
