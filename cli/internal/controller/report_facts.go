// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model"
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

func encodeFact(w model.World, f model.Fact) jsonFact {
	j := jsonFact{Type: string(f.Type), Sentence: model.DescribeFact(w, f)}
	switch f.Type {
	case model.FactLink:
		j.From, j.Link, j.To = f.Edge.From, f.Edge.Link.Name, f.Edge.To
	case model.FactKind:
		j.Node, j.Kind = f.Node, f.Kind.Name
	default:
		j.Node, j.Field, j.Value = f.Node, f.Field, f.Value.ConvertToPlain()
	}
	return j
}

func describeReason(r model.Reason) string {
	if r.Type == model.ReasonDerivative {
		return "derivative " + r.Derivative.Name
	}
	return string(r.Type)
}

// listDerivedFacts lists the facts the run added, in the order it added them.
// Defaults of a stated thing's fields count as stated.
func listDerivedFacts(g model.Graph) []model.Fact {
	var out []model.Fact
	for _, f := range g.Order {
		if !g.Reasons[f.Identify()].IsStated() {
			out = append(out, f)
		}
	}
	return out
}

type jsonViolation struct {
	Constraint string          `json:"constraint"`
	Message    string          `json:"message"`
	Bindings   []model.Binding `json:"bindings"`
	Warning    bool            `json:"warning,omitzero"`
}

func (r reporter) printResult(w model.World, res model.Result) error {
	derived := listDerivedFacts(res.Graph)
	if r.json {
		out := struct {
			Derived  []jsonFact         `json:"derived"`
			Rejected []jsonViolation    `json:"rejected"`
			Problems []model.Diagnostic `json:"problems"`
		}{Derived: []jsonFact{}, Rejected: []jsonViolation{}, Problems: defaultToEmpty(r.shortenDiagnosticPaths(res.Problems))}
		for _, f := range derived {
			out.Derived = append(out.Derived, encodeFact(w, f))
		}
		for _, v := range res.Violations {
			out.Rejected = append(out.Rejected, jsonViolation{Constraint: v.Constraint.Name, Message: v.Message, Bindings: v.Bindings, Warning: v.Warning})
		}
		return writeJSON(r.out, out)
	}
	lines := []string{"derived:"}
	if len(derived) == 0 {
		lines = append(lines, "  nothing")
	}
	for _, f := range derived {
		lines = append(lines, fmt.Sprintf("  %s  (%s)", model.DescribeFact(w, f), describeReason(res.Graph.Reasons[f.Identify()])))
	}
	lines = append(lines, "rejected:")
	if len(res.Violations) == 0 {
		lines = append(lines, "  nothing")
	}
	for _, v := range res.Violations {
		line := fmt.Sprintf("  %s: %s", v.Constraint.Name, v.Message)
		if v.Warning {
			line = "  warning: " + strings.TrimPrefix(line, "  ")
		}
		lines = append(lines, line)
	}
	if len(res.Problems) > 0 {
		lines = append(lines, "problems:")
		for _, d := range r.shortenDiagnosticPaths(res.Problems) {
			lines = append(lines, "  "+formatDiagnostic(d))
		}
	}
	return writeLines(r.out, lines)
}

type jsonChange struct {
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
}

func (r reporter) printComparison(c model.CompareFactsResult) error {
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

// findReasonMark returns what show writes after a fact that the file does not
// state.
func findReasonMark(t model.ReasonType) string {
	switch t {
	case model.ReasonStated:
		return ""
	case model.ReasonDefault:
		return "(default)"
	default:
		return "(derived)"
	}
}

// appendMark puts the mark of a reason six spaces after a column of text.
func appendMark(text string, reason model.ReasonType, width int) string {
	mark := findReasonMark(reason)
	if mark == "" {
		return text
	}
	return text + strings.Repeat(" ", width-len(text)+6) + mark
}

type jsonShown struct {
	jsonFact
	Reason string `json:"reason"`
}

func (r reporter) show(t model.ShowThingResult) error {
	if r.json {
		out := struct {
			ID    string      `json:"id"`
			Facts []jsonShown `json:"facts"`
		}{ID: t.ID, Facts: []jsonShown{}}
		for _, l := range slices.Concat(t.Kinds, t.Fields, t.Links) {
			out.Facts = append(out.Facts, jsonShown{encodeFact(t.World, l.Fact), string(l.Reason)})
		}
		return writeJSON(r.out, out)
	}
	var lines []string
	for i, k := range t.Kinds {
		if i == 0 || k.Reason != model.ReasonStated {
			lines = append(lines, appendMark(k.Text, k.Reason, len(k.Text)))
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
		lines = append(lines, "  "+appendMark(l.Text, l.Reason, width))
	}
	return writeLines(r.out, lines)
}

func (r reporter) printNotHeld(w model.World, f model.Fact) error {
	if r.json {
		return writeJSON(r.out, map[string]any{"fact": encodeFact(w, f), "holds": false})
	}
	return writeLines(r.out, []string{"does not hold: " + model.DescribeFact(w, f)})
}

type jsonExplanation struct {
	Fact       jsonFact          `json:"fact"`
	Reason     string            `json:"reason"`
	At         string            `json:"at,omitzero"`
	Derivative string            `json:"derivative,omitzero"`
	Says       string            `json:"says,omitzero"`
	Bindings   []model.Binding   `json:"bindings,omitzero"`
	Because    []jsonExplanation `json:"because,omitzero"`
}

func (r reporter) encodeExplanation(w model.World, e model.Explanation) jsonExplanation {
	j := jsonExplanation{Fact: encodeFact(w, e.Fact), Reason: string(e.Reason), Derivative: e.Derivative, Says: e.Says, Bindings: e.Bindings}
	if e.At.File != "" {
		j.At = fmt.Sprintf("%s:%d:%d", r.shortenPath(e.At.File), e.At.Line, e.At.Column)
	}
	for _, c := range e.Because {
		j.Because = append(j.Because, r.encodeExplanation(w, c))
	}
	return j
}

func (r reporter) printExplanation(w model.World, x model.Explanation) error {
	e := r.encodeExplanation(w, x)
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
		case e.Reason == string(model.ReasonUnder), e.Reason == string(model.ReasonChains):
			by = "by " + e.Reason
		case e.Reason == string(model.ReasonDefault):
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
