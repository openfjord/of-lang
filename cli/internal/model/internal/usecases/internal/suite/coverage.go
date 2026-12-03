// SPDX-License-Identifier: Apache-2.0

package suite

import (
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/engine"
)

func measureCoverage(w definitions.World, outcomes []definitions.Outcome) []definitions.RuleCoverage {
	var out []definitions.RuleCoverage
	for _, q := range w.Order {
		if q.Pkg != w.Root {
			continue
		}
		st := w.Statements[q]
		c := definitions.RuleCoverage{Rule: q.Name, Type: string(st.Type)}
		for _, o := range outcomes {
			switch {
			case st.Type == definitions.RuleConstraint:
				if slices.Contains(o.Rejected, q.Name) {
					c.BrokenBy = append(c.BrokenBy, o.Name)
				} else if len(o.Rejected) == 0 && o.Facts != nil && hasMatches(w, *o.Facts, st) {
					c.PassedBy = append(c.PassedBy, o.Name)
				}
			default:
				if slices.ContainsFunc(o.Derived, func(f definitions.Fact) bool { return canDerive(st, f) }) {
					c.DerivedBy = append(c.DerivedBy, o.Name)
				}
				if slices.ContainsFunc(o.NotDerived, func(f definitions.Fact) bool { return canDerive(st, f) }) {
					c.NotDerivedBy = append(c.NotDerivedBy, o.Name)
				}
				if slices.ContainsFunc(o.Patterns, func(p definitions.Statement) bool { return hasDerivedInPattern(st, p) }) {
					c.MatchedBy = append(c.MatchedBy, o.Name)
				}
			}
		}
		out = append(out, c)
	}
	return out
}

// hasMatches reports whether a constraint's match, without its filter and
// unless, finds anything in a set of facts, which means the constraint looks
// at those facts.
func hasMatches(w definitions.World, g definitions.Graph, st definitions.Statement) bool {
	b := st.Match
	b.Filter = nil
	return len(engine.Find(w, g, b, nil, false)) > 0
}

// canDerive reports whether a derivative can derive a fact: one of its derive
// items adds that link, kind or field.
func canDerive(st definitions.Statement, f definitions.Fact) bool {
	return slices.ContainsFunc(st.Derive, func(d definitions.Derivation) bool {
		switch {
		case d.Type == definitions.DeriveLink && f.Type == definitions.FactLink:
			return d.Link == f.Edge.Link
		case d.Type == definitions.DeriveKind && f.Type == definitions.FactKind:
			return d.Kind == f.Kind
		case d.Type == definitions.DeriveField && f.Type == definitions.FactField:
			return d.Field == f.Field
		default:
			return false
		}
	})
}

// hasDerivedInPattern reports whether a pattern under matches uses something a
// derivative can derive: a link, kind or field that one of the derivative's
// derive items adds, appearing in the pattern's match, filter or unless.
func hasDerivedInPattern(st definitions.Statement, p definitions.Statement) bool {
	return hasDerivedInBlock(st, p.Match) || hasDerivedInConditions(st, p.Unless)
}

func hasDerivedInBlock(st definitions.Statement, b definitions.Block) bool {
	for _, k := range b.Kinds {
		if canDeriveKind(st, k.Kind) {
			return true
		}
	}
	for _, l := range b.Links {
		if slices.ContainsFunc(st.Derive, func(d definitions.Derivation) bool {
			return d.Type == definitions.DeriveLink && d.Link == l.Link
		}) {
			return true
		}
	}
	return hasDerivedInConditions(st, b.Filter)
}

func hasDerivedInConditions(st definitions.Statement, cs []definitions.Condition) bool {
	for _, c := range cs {
		switch {
		case c.Type == definitions.CondIsA && canDeriveKind(st, c.Kind):
			return true
		case c.Field != "" && slices.ContainsFunc(st.Derive, func(d definitions.Derivation) bool {
			return d.Type == definitions.DeriveField && d.Field == c.Field
		}):
			return true
		case c.Block != nil && hasDerivedInBlock(st, *c.Block):
			return true
		case hasDerivedInConditions(st, c.Any):
			return true
		}
	}
	return false
}

func canDeriveKind(st definitions.Statement, k definitions.QName) bool {
	return slices.ContainsFunc(st.Derive, func(d definitions.Derivation) bool {
		return d.Type == definitions.DeriveKind && d.Kind == k
	})
}
