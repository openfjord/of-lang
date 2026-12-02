// SPDX-License-Identifier: Apache-2.0

package suite

import (
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/engine"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
)

// RuleCoverage is how the tests cover one rule.
type RuleCoverage struct {
	Rule string `json:"rule"`
	Type string `json:"type"`
	// For a constraint: the tests that expect it to break, and the tests
	// with facts that it looks at and lets pass.
	BrokenBy []string `json:"brokenBy,omitzero"`
	PassedBy []string `json:"passedBy,omitzero"`
	// For a derivative: the tests that expect what it derives, and the
	// tests that expect it not to be derived.
	DerivedBy    []string `json:"derivedBy,omitzero"`
	NotDerivedBy []string `json:"notDerivedBy,omitzero"`
	// For a derivative: the tests with a pattern under matches that uses
	// what it derives.
	MatchedBy []string `json:"matchedBy,omitzero"`
}

// Coverage tells, for each rule of the root package, which tests cover
// it.
func Coverage(w lang.World, outcomes []Outcome) []RuleCoverage {
	var out []RuleCoverage
	for _, q := range w.Order {
		if q.Pkg != w.Root {
			continue
		}
		st := w.Statements[q]
		c := RuleCoverage{Rule: q.Name, Type: string(st.Type)}
		for _, o := range outcomes {
			switch {
			case st.Type == lang.RuleConstraint:
				if slices.Contains(o.Rejected, q.Name) {
					c.BrokenBy = append(c.BrokenBy, o.Name)
				} else if len(o.Rejected) == 0 && o.Facts != nil && looksAt(w, *o.Facts, st) {
					c.PassedBy = append(c.PassedBy, o.Name)
				}
			default:
				if slices.ContainsFunc(o.Derived, func(f engine.Fact) bool { return derives(st, f) }) {
					c.DerivedBy = append(c.DerivedBy, o.Name)
				}
				if slices.ContainsFunc(o.NotDerived, func(f engine.Fact) bool { return derives(st, f) }) {
					c.NotDerivedBy = append(c.NotDerivedBy, o.Name)
				}
				if slices.ContainsFunc(o.Patterns, func(p lang.Statement) bool { return patternUses(st, p) }) {
					c.MatchedBy = append(c.MatchedBy, o.Name)
				}
			}
		}
		out = append(out, c)
	}
	return out
}

// looksAt says whether the match of a constraint, without its filter and
// unless, finds something in a set of facts: the constraint looks at them.
func looksAt(w lang.World, g engine.Graph, st lang.Statement) bool {
	b := st.Match
	b.Filter = nil
	return len(engine.Find(w, g, b, nil, false)) > 0
}

// derives says whether a derivative can derive a fact: one of its derive
// items adds that link, that kind or that field.
func derives(st lang.Statement, f engine.Fact) bool {
	return slices.ContainsFunc(st.Derive, func(d lang.Derivation) bool {
		switch {
		case d.Type == lang.DeriveLink && f.Type == engine.FactLink:
			return d.Link == f.Edge.Link
		case d.Type == lang.DeriveKind && f.Type == engine.FactKind:
			return d.Kind == f.Kind
		case d.Type == lang.DeriveField && f.Type == engine.FactField:
			return d.Field == f.Field
		default:
			return false
		}
	})
}

// patternUses says whether a pattern under matches uses something that a
// derivative can derive: in its match, its filter or its unless, a link, a
// kind or a field that one of the derive items adds.
func patternUses(st lang.Statement, p lang.Statement) bool {
	return blockUses(st, p.Match) || condsUse(st, p.Unless)
}

func blockUses(st lang.Statement, b lang.Block) bool {
	for _, k := range b.Kinds {
		if derivesKind(st, k.Kind) {
			return true
		}
	}
	for _, l := range b.Links {
		if slices.ContainsFunc(st.Derive, func(d lang.Derivation) bool {
			return d.Type == lang.DeriveLink && d.Link == l.Link
		}) {
			return true
		}
	}
	return condsUse(st, b.Filter)
}

func condsUse(st lang.Statement, cs []lang.Condition) bool {
	for _, c := range cs {
		switch {
		case c.Type == lang.CondIsA && derivesKind(st, c.Kind):
			return true
		case c.Field != "" && slices.ContainsFunc(st.Derive, func(d lang.Derivation) bool {
			return d.Type == lang.DeriveField && d.Field == c.Field
		}):
			return true
		case c.Block != nil && blockUses(st, *c.Block):
			return true
		case condsUse(st, c.Any):
			return true
		}
	}
	return false
}

func derivesKind(st lang.Statement, k lang.QName) bool {
	return slices.ContainsFunc(st.Derive, func(d lang.Derivation) bool {
		return d.Type == lang.DeriveKind && d.Kind == k
	})
}
