// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"fmt"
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
