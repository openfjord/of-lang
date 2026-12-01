// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/openfjord/of-lang/cli/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model"
	"github.com/openfjord/of-lang/cli/internal/suite"
	"github.com/openfjord/of-lang/cli/internal/value"
)

// reporter writes results as text for people or JSON for tools.
type reporter struct {
	out  io.Writer
	json bool
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	return nil
}

func writeLines(w io.Writer, lines []string) error {
	if len(lines) == 0 {
		return nil
	}
	if _, err := io.WriteString(w, strings.Join(lines, "\n")+"\n"); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}

func (r reporter) diagnostics(ds []diag.Diagnostic) error {
	if r.json {
		if ds == nil {
			ds = []diag.Diagnostic{}
		}
		return writeJSON(r.out, map[string]any{"problems": ds})
	}
	lines := make([]string, 0, len(ds)+1)
	for _, d := range ds {
		lines = append(lines, diag.Format(d))
	}
	if len(ds) == 0 {
		lines = append(lines, "ok")
	}
	return writeLines(r.out, lines)
}

type jsonFact struct {
	Type     string `json:"type"`
	Sentence string `json:"sentence"`
	From     string `json:"from,omitzero"`
	Link     string `json:"link,omitzero"`
	To       string `json:"to,omitzero"`
	Node     string `json:"node,omitzero"`
	Kind     string `json:"kind,omitzero"`
	Field    string `json:"field,omitzero"`
	Value    any    `json:"value,omitzero"`
}

func factJSON(w model.World, f engine.Fact) jsonFact {
	j := jsonFact{Type: string(f.Type), Sentence: engine.Sentence(w, f)}
	switch f.Type {
	case engine.FactLink:
		j.From, j.Link, j.To = f.Edge.From, f.Edge.Link.Name, f.Edge.To
	case engine.FactKind:
		j.Node, j.Kind = f.Node, f.Kind.Name
	default:
		j.Node, j.Field, j.Value = f.Node, f.Field, value.Plain(f.Value)
	}
	return j
}

func reasonText(r engine.Reason) string {
	if r.Type == engine.ReasonDerivative {
		return "derivative " + r.Derivative.Name
	}
	return string(r.Type)
}

// derivedFacts lists the facts the run added, in the order it added them.
// Defaults of a stated thing's fields count as stated.
func derivedFacts(g engine.Graph) []engine.Fact {
	var out []engine.Fact
	for _, f := range g.Order {
		if !engine.Stated(g.Reasons[engine.Key(f)]) {
			out = append(out, f)
		}
	}
	return out
}

type jsonViolation struct {
	Constraint string           `json:"constraint"`
	Message    string           `json:"message"`
	Bindings   []engine.Binding `json:"bindings"`
}

func violationJSON(v engine.Violation) jsonViolation {
	return jsonViolation{Constraint: v.Constraint.Name, Message: v.Message, Bindings: v.Bindings}
}

func (r reporter) result(w model.World, res engine.Result) error {
	derived := derivedFacts(res.Graph)
	if r.json {
		out := struct {
			Derived  []jsonFact        `json:"derived"`
			Rejected []jsonViolation   `json:"rejected"`
			Problems []diag.Diagnostic `json:"problems"`
		}{Derived: []jsonFact{}, Rejected: []jsonViolation{}, Problems: relative(res.Problems)}
		for _, f := range derived {
			j := factJSON(w, f)
			out.Derived = append(out.Derived, j)
		}
		for _, v := range res.Violations {
			out.Rejected = append(out.Rejected, violationJSON(v))
		}
		if out.Problems == nil {
			out.Problems = []diag.Diagnostic{}
		}
		return writeJSON(r.out, out)
	}
	lines := []string{"derived:"}
	if len(derived) == 0 {
		lines = append(lines, "  nothing")
	}
	for _, f := range derived {
		lines = append(lines, fmt.Sprintf("  %s  (%s)", engine.Sentence(w, f), reasonText(res.Graph.Reasons[engine.Key(f)])))
	}
	lines = append(lines, "rejected:")
	if len(res.Violations) == 0 {
		lines = append(lines, "  nothing")
	}
	for _, v := range res.Violations {
		lines = append(lines, "  "+violationText(w, v))
	}
	if len(res.Problems) > 0 {
		lines = append(lines, "problems:")
		for _, d := range relative(res.Problems) {
			lines = append(lines, "  "+diag.Format(d))
		}
	}
	return writeLines(r.out, lines)
}

func (r reporter) notHeld(w model.World, f engine.Fact) error {
	if r.json {
		return writeJSON(r.out, map[string]any{"fact": factJSON(w, f), "holds": false})
	}
	return writeLines(r.out, []string{"does not hold: " + engine.Sentence(w, f)})
}

type jsonExplanation struct {
	Fact       jsonFact          `json:"fact"`
	Reason     string            `json:"reason"`
	At         string            `json:"at,omitzero"`
	Derivative string            `json:"derivative,omitzero"`
	Says       string            `json:"says,omitzero"`
	Bindings   []engine.Binding  `json:"bindings,omitzero"`
	Because    []jsonExplanation `json:"because,omitzero"`
}

func explain(w model.World, g engine.Graph, f engine.Fact, seen []string) jsonExplanation {
	k := engine.Key(f)
	r := g.Reasons[k]
	j := jsonExplanation{Fact: factJSON(w, f), Reason: string(r.Type)}
	if engine.Stated(r) && r.Pos.File != "" {
		j.At = fmt.Sprintf("%s:%d:%d", relPath(r.Pos.File), r.Pos.Line, r.Pos.Column)
	}
	if r.Type == engine.ReasonDerivative {
		j.Derivative, j.Says, j.Bindings = r.Derivative.Name, w.Statements[r.Derivative].Says, r.Bindings
	}
	if slices.Contains(seen, k) {
		return j
	}
	seen = append(seen, k)
	for _, p := range r.Premises {
		j.Because = append(j.Because, explain(w, g, p, seen))
	}
	return j
}

func (r reporter) explanation(w model.World, g engine.Graph, f engine.Fact) error {
	e := explain(w, g, f, nil)
	if r.json {
		return writeJSON(r.out, e)
	}
	var lines []string
	var walk func(e jsonExplanation, depth int, top bool)
	walk = func(e jsonExplanation, depth int, top bool) {
		pad := strings.Repeat("  ", depth)
		lines = append(lines, pad+e.Fact.Sentence)
		by := ""
		switch {
		case e.Derivative != "":
			by = "by " + e.Derivative
		case e.Reason == string(engine.ReasonUnder), e.Reason == string(engine.ReasonChains):
			by = "by " + e.Reason
		case e.Reason == string(engine.ReasonDefault):
			by = "by the default of its field"
		case top && e.At != "":
			lines = append(lines, pad+"  written at "+e.At)
		}
		if by == "" {
			return
		}
		if len(e.Because) == 0 {
			lines = append(lines, pad+"  "+by)
			return
		}
		lines = append(lines, pad+"  "+by+", because:")
		for _, c := range e.Because {
			walk(c, depth+2, false)
		}
	}
	walk(e, 0, true)
	return writeLines(r.out, lines)
}

func violationKey(v engine.Violation) string {
	return v.Constraint.Name + "\x00" + engine.BindingsText(v.Bindings)
}

func (r reporter) diff(w model.World, a, b engine.Result) error {
	type change struct {
		Added   []string `json:"added"`
		Removed []string `json:"removed"`
	}
	factChanges := func(stated bool) change {
		c := change{Added: []string{}, Removed: []string{}}
		pick := func(res engine.Result) map[string]string {
			out := map[string]string{}
			for _, f := range res.Graph.Order {
				k := engine.Key(f)
				if engine.Stated(res.Graph.Reasons[k]) == stated {
					// A field's key names the field, not its value; a changed
					// value is a removal and an addition.
					out[k+"\x00"+value.Format(f.Value)] = engine.Sentence(w, f)
				}
			}
			return out
		}
		before, after := pick(a), pick(b)
		for k, s := range after {
			if _, ok := before[k]; !ok {
				c.Added = append(c.Added, s)
			}
		}
		for k, s := range before {
			if _, ok := after[k]; !ok {
				c.Removed = append(c.Removed, s)
			}
		}
		slices.Sort(c.Added)
		slices.Sort(c.Removed)
		return c
	}
	rejected := change{Added: []string{}, Removed: []string{}}
	vs := func(res engine.Result) map[string]string {
		out := map[string]string{}
		for _, v := range res.Violations {
			out[violationKey(v)] = v.Constraint.Name + ": " + v.Message
		}
		return out
	}
	before, after := vs(a), vs(b)
	for k, s := range after {
		if _, ok := before[k]; !ok {
			rejected.Added = append(rejected.Added, s)
		}
	}
	for k, s := range before {
		if _, ok := after[k]; !ok {
			rejected.Removed = append(rejected.Removed, s)
		}
	}
	slices.Sort(rejected.Added)
	slices.Sort(rejected.Removed)
	out := struct {
		Stated   change `json:"stated"`
		Derived  change `json:"derived"`
		Rejected change `json:"rejected"`
	}{factChanges(true), factChanges(false), rejected}
	if r.json {
		return writeJSON(r.out, out)
	}
	var lines []string
	for _, sec := range []struct {
		name string
		c    change
	}{{"stated", out.Stated}, {"derived", out.Derived}, {"rejected", out.Rejected}} {
		lines = append(lines, sec.name+":")
		if len(sec.c.Added)+len(sec.c.Removed) == 0 {
			lines = append(lines, "  no change")
		}
		for _, s := range sec.c.Added {
			lines = append(lines, "  + "+s)
		}
		for _, s := range sec.c.Removed {
			lines = append(lines, "  - "+s)
		}
	}
	return writeLines(r.out, lines)
}

// table lines up rows of cells: each column but the last is as wide as its
// widest cell, or as the column's minimum in mins, and then gap spaces.
func table(rows [][]string, gap int, mins ...int) []string {
	var widths []int
	for _, row := range rows {
		for i, cell := range row {
			for len(widths) <= i {
				w := 0
				if len(widths) < len(mins) {
					w = mins[len(widths)]
				}
				widths = append(widths, w)
			}
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		var b strings.Builder
		for i, cell := range row {
			b.WriteString(cell)
			if i < len(row)-1 {
				b.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell)+gap))
			}
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	return out
}

// plural counts things: "1 test", "2 tests", or "none" for zero when none is
// set.
func plural(n int, one string, none string) string {
	switch {
	case n == 0 && none != "":
		return none
	case n == 1:
		return "1 " + one
	default:
		return fmt.Sprintf("%d %ss", n, one)
	}
}

// joinAnd joins words with commas and a last "and".
func joinAnd(words []string) string {
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	default:
		return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
	}
}

// passText tells what a test that passed showed.
func passText(o suite.Outcome) string {
	var words []string
	if len(o.Derived)+len(o.NotDerived) > 0 || o.Terms {
		words = append(words, "derived")
	}
	if o.Matches > 0 {
		words = append(words, "matched")
	}
	switch {
	case len(o.Rejected) > 0 && len(words) > 0:
		return "rejected by " + joinAnd(o.Rejected) + ", and " + joinAnd(words) + " as expected"
	case len(o.Rejected) > 0:
		return "rejected by " + joinAnd(o.Rejected) + ", as expected"
	case len(words) > 0:
		return joinAnd(words) + " as expected"
	default:
		return "nothing rejected, as expected"
	}
}

func (r reporter) tests(outcomes []suite.Outcome) error {
	if r.json {
		if outcomes == nil {
			outcomes = []suite.Outcome{}
		}
		return writeJSON(r.out, map[string]any{"tests": outcomes})
	}
	var rows [][]string
	var more [][]string
	failed := 0
	for _, o := range outcomes {
		if suite.Passed(o) {
			rows = append(rows, []string{"✓ " + o.Name, passText(o)})
			more = append(more, nil)
			continue
		}
		failed++
		rows = append(rows, []string{"✗ " + o.Name, o.Failures[0]})
		more = append(more, o.Failures[1:])
	}
	lines := table(rows, 3)
	width := 0
	for _, row := range rows {
		width = max(width, utf8.RuneCountInString(row[0]))
	}
	var all []string
	for i, line := range lines {
		all = append(all, line)
		for _, f := range more[i] {
			all = append(all, strings.Repeat(" ", width+3)+f)
		}
	}
	all = append(all, fmt.Sprintf("%d passed, %d failed", len(outcomes)-failed, failed))
	return writeLines(r.out, all)
}

// ruleCoverage is how the tests cover one rule.
type ruleCoverage struct {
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

// coverageOf tells, for each rule of the root package, which tests cover
// it.
func coverageOf(w model.World, outcomes []suite.Outcome) []ruleCoverage {
	var out []ruleCoverage
	for _, q := range w.Order {
		if q.Pkg != w.Root {
			continue
		}
		st := w.Statements[q]
		c := ruleCoverage{Rule: q.Name, Type: string(st.Type)}
		for _, o := range outcomes {
			switch {
			case st.Type == model.RuleConstraint:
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
				if slices.ContainsFunc(o.Patterns, func(p model.Statement) bool { return patternUses(st, p) }) {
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
func looksAt(w model.World, g engine.Graph, st model.Statement) bool {
	b := st.Match
	b.Filter = nil
	return len(engine.Find(w, g, b, nil, false)) > 0
}

// derives says whether a derivative can derive a fact: one of its derive
// items adds that link, that kind or that field.
func derives(st model.Statement, f engine.Fact) bool {
	return slices.ContainsFunc(st.Derive, func(d model.Derivation) bool {
		switch {
		case d.Type == model.DeriveLink && f.Type == engine.FactLink:
			return d.Link == f.Edge.Link
		case d.Type == model.DeriveKind && f.Type == engine.FactKind:
			return d.Kind == f.Kind
		case d.Type == model.DeriveField && f.Type == engine.FactField:
			return d.Field == f.Field
		default:
			return false
		}
	})
}

// patternUses says whether a pattern under matches uses something that a
// derivative can derive: in its match, its filter or its unless, a link, a
// kind or a field that one of the derive items adds.
func patternUses(st model.Statement, p model.Statement) bool {
	return blockUses(st, p.Match) || condsUse(st, p.Unless)
}

func blockUses(st model.Statement, b model.Block) bool {
	for _, k := range b.Kinds {
		if derivesKind(st, k.Kind) {
			return true
		}
	}
	for _, l := range b.Links {
		if slices.ContainsFunc(st.Derive, func(d model.Derivation) bool {
			return d.Type == model.DeriveLink && d.Link == l.Link
		}) {
			return true
		}
	}
	return condsUse(st, b.Filter)
}

func condsUse(st model.Statement, cs []model.Condition) bool {
	for _, c := range cs {
		switch {
		case c.Type == model.CondIsA && derivesKind(st, c.Kind):
			return true
		case c.Field != "" && slices.ContainsFunc(st.Derive, func(d model.Derivation) bool {
			return d.Type == model.DeriveField && d.Field == c.Field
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

func derivesKind(st model.Statement, k model.QName) bool {
	return slices.ContainsFunc(st.Derive, func(d model.Derivation) bool {
		return d.Type == model.DeriveKind && d.Kind == k
	})
}

func (r reporter) coverage(w model.World, _ [][]model.QName, outcomes []suite.Outcome) error {
	cs := coverageOf(w, outcomes)
	if r.json {
		if cs == nil {
			cs = []ruleCoverage{}
		}
		return writeJSON(r.out, map[string]any{"rules": cs})
	}
	rows := make([][]string, 0, len(cs))
	for _, c := range cs {
		var text string
		switch {
		case c.Type == string(model.RuleConstraint) && len(c.BrokenBy)+len(c.PassedBy) > 0:
			text = "broken by " + plural(len(c.BrokenBy), "test", "none") + ", passed by " + plural(len(c.PassedBy), "test", "none")
		case c.Type == string(model.RuleDerivative) && len(c.DerivedBy)+len(c.NotDerivedBy) > 0:
			text = "derived by " + plural(len(c.DerivedBy), "test", "none") + ", not derived by " + plural(len(c.NotDerivedBy), "test", "none")
			if len(c.MatchedBy) > 0 {
				text += ", matched by " + plural(len(c.MatchedBy), "test", "none")
			}
		case c.Type == string(model.RuleDerivative) && len(c.MatchedBy) > 0:
			text = "matched by " + plural(len(c.MatchedBy), "test", "none")
		default:
			text = "no tests"
		}
		rows = append(rows, []string{c.Rule, text})
	}
	if len(rows) == 0 {
		return writeLines(r.out, []string{"no rules"})
	}
	return writeLines(r.out, table(rows, 3))
}

// violationText tells what breaks a rule: the constraint and its message,
// or the thing that has the wrong number of a link.
func violationText(w model.World, v engine.Violation) string {
	if v.Count == nil {
		return v.Constraint.Name + ": " + v.Message
	}
	i := slices.IndexFunc(w.Kinds[v.Count.Kind].Links, func(c model.LinkCount) bool {
		return c.Link == v.Count.Link && c.Inverted == v.Count.Inverted
	})
	thing := ""
	if len(v.Bindings) > 0 {
		thing = v.Bindings[0].ID
	}
	if i < 0 {
		return thing + ": " + v.Message
	}
	c := w.Kinds[v.Count.Kind].Links[i]
	return fmt.Sprintf("%s must have %s %s, and has %d", thing, c.Text(), c.Name, len(v.Premises))
}
