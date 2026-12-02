// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model"
	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/engine"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/value"
)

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

func factJSON(w lang.World, f engine.Fact) jsonFact {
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

func (r reporter) result(w lang.World, res engine.Result) error {
	derived := derivedFacts(res.Graph)
	if r.json {
		out := struct {
			Derived  []jsonFact        `json:"derived"`
			Rejected []jsonViolation   `json:"rejected"`
			Problems []diag.Diagnostic `json:"problems"`
		}{Derived: []jsonFact{}, Rejected: []jsonViolation{}, Problems: orEmpty(r.relative(res.Problems))}
		for _, f := range derived {
			out.Derived = append(out.Derived, factJSON(w, f))
		}
		for _, v := range res.Violations {
			out.Rejected = append(out.Rejected, jsonViolation{Constraint: v.Constraint.Name, Message: v.Message, Bindings: v.Bindings})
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
		lines = append(lines, fmt.Sprintf("  %s: %s", v.Constraint.Name, v.Message))
	}
	if len(res.Problems) > 0 {
		lines = append(lines, "problems:")
		for _, d := range r.relative(res.Problems) {
			lines = append(lines, "  "+diag.Format(d))
		}
	}
	return writeLines(r.out, lines)
}

type jsonChange struct {
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
}

func (r reporter) comparison(c model.Comparison) error {
	if r.json {
		return writeJSON(r.out, struct {
			Stated   jsonChange `json:"stated"`
			Derived  jsonChange `json:"derived"`
			Rejected jsonChange `json:"rejected"`
		}{jsonChange(c.Stated), jsonChange(c.Derived), jsonChange(c.Rejected)})
	}
	var lines []string
	for _, sec := range []struct {
		name string
		c    model.Change
	}{{"stated", c.Stated}, {"derived", c.Derived}, {"rejected", c.Rejected}} {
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

// reasonMark is what show writes after a fact that the file does not state.
func reasonMark(t engine.ReasonType) string {
	switch t {
	case engine.ReasonStated:
		return ""
	case engine.ReasonDefault:
		return "(default)"
	default:
		return "(derived)"
	}
}

// withMark puts the mark of a reason six spaces after a column of text.
func withMark(text string, reason engine.ReasonType, width int) string {
	mark := reasonMark(reason)
	if mark == "" {
		return text
	}
	return text + strings.Repeat(" ", width-len(text)+6) + mark
}

type jsonShown struct {
	jsonFact
	Reason string `json:"reason"`
}

func (r reporter) show(t model.ThingFacts) error {
	if r.json {
		out := struct {
			ID    string      `json:"id"`
			Facts []jsonShown `json:"facts"`
		}{ID: t.ID, Facts: []jsonShown{}}
		for _, l := range slices.Concat(t.Kinds, t.Fields, t.Links) {
			out.Facts = append(out.Facts, jsonShown{factJSON(t.World, l.Fact), string(l.Reason)})
		}
		return writeJSON(r.out, out)
	}
	var lines []string
	for i, k := range t.Kinds {
		if i == 0 || k.Reason != engine.ReasonStated {
			lines = append(lines, withMark(k.Text, k.Reason, len(k.Text)))
		}
	}
	if len(t.Kinds) == 0 {
		lines = append(lines, t.ID)
	}
	width := 0
	for _, l := range slices.Concat(t.Fields, t.Links) {
		width = max(width, len(l.Text))
	}
	for _, l := range slices.Concat(t.Fields, t.Links) {
		lines = append(lines, "  "+withMark(l.Text, l.Reason, width))
	}
	return writeLines(r.out, lines)
}

func (r reporter) notHeld(w lang.World, f engine.Fact) error {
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

func (r reporter) explanationJSON(w lang.World, e model.Explanation) jsonExplanation {
	j := jsonExplanation{Fact: factJSON(w, e.Fact), Reason: string(e.Reason), Derivative: e.Derivative, Says: e.Says, Bindings: e.Bindings}
	if e.At.File != "" {
		j.At = fmt.Sprintf("%s:%d:%d", r.relPath(e.At.File), e.At.Line, e.At.Column)
	}
	for _, c := range e.Because {
		j.Because = append(j.Because, r.explanationJSON(w, c))
	}
	return j
}

func (r reporter) explanation(w lang.World, x model.Explanation) error {
	e := r.explanationJSON(w, x)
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
