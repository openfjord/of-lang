// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/openfjord/of-lang/cli/internal/model"
)

// describePass tells what a test that passed showed.
func describePass(o model.Outcome) string {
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

func (r reporter) printTests(outcomes []model.Outcome) error {
	outcomes = r.shortenFailurePaths(outcomes)
	if r.json {
		return writeJSON(r.out, map[string]any{"tests": defaultToEmpty(outcomes)})
	}
	var rows [][]string
	var more [][]string
	failed, acceptance, warned := 0, 0, 0
	for _, o := range outcomes {
		if o.IsAcceptance() {
			// The tool only checks how an acceptance test is written. It
			// neither passes nor fails, so only the total tells of it.
			acceptance++
			continue
		}
		if o.HasPassed() {
			rows = append(rows, []string{"✓ " + o.Name, describePass(o)})
			more = append(more, nil)
			continue
		}
		mark := "✗ "
		if o.Future {
			// A test that involves a future statement only warns (FU3).
			mark = "! "
			warned++
		} else {
			failed++
		}
		texts := make([]string, 0, len(o.Failures))
		for _, f := range o.Failures {
			texts = append(texts, formatFailure(f))
		}
		rows = append(rows, []string{mark + o.Name, texts[0]})
		more = append(more, texts[1:])
	}
	lines := alignRows(rows, 3)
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
	summary := fmt.Sprintf("%d passed, %d failed", len(outcomes)-failed-acceptance-warned, failed)
	if warned > 0 {
		summary += fmt.Sprintf(", %d failed with a warning", warned)
	}
	if acceptance > 0 {
		summary += ", " + pluralize(acceptance, "acceptance test", "") + " checked"
	}
	all = append(all, summary)
	return writeLines(r.out, all)
}

func (r reporter) printCoverage(cs []model.RuleCoverage, acc []model.AcceptanceCoverage) error {
	if r.json {
		out := map[string]any{"rules": defaultToEmpty(cs)}
		if len(acc) > 0 {
			out["acceptance"] = acc
		}
		return writeJSON(r.out, out)
	}
	rows := make([][]string, 0, len(cs))
	for _, c := range cs {
		var text string
		switch {
		case c.Type == string(model.RuleConstraint) && len(c.BrokenBy)+len(c.PassedBy) > 0:
			text = "broken by " + pluralize(len(c.BrokenBy), "test", "none") + ", passed by " + pluralize(len(c.PassedBy), "test", "none")
		case c.Type == string(model.RuleDerivative) && len(c.DerivedBy)+len(c.NotDerivedBy) > 0:
			text = "derived by " + pluralize(len(c.DerivedBy), "test", "none") + ", not derived by " + pluralize(len(c.NotDerivedBy), "test", "none")
			if len(c.MatchedBy) > 0 {
				text += ", matched by " + pluralize(len(c.MatchedBy), "test", "none")
			}
		case c.Type == string(model.RuleDerivative) && len(c.MatchedBy) > 0:
			text = "matched by " + pluralize(len(c.MatchedBy), "test", "none")
		case len(c.AcceptedBy) > 0:
			text = ""
		default:
			text = "no tests"
		}
		if n := len(c.AcceptedBy); n > 0 {
			accepted := "covered by " + pluralize(n, "acceptance test", "none")
			if text == "" {
				text = accepted
			} else {
				text += ", " + accepted
			}
		}
		rows = append(rows, []string{c.Rule, text})
	}
	for _, a := range acc {
		text := "no acceptance tests"
		if len(a.CoveredBy) > 0 {
			text = "covered by " + pluralize(len(a.CoveredBy), "acceptance test", "none")
		}
		rows = append(rows, []string{a.Name + " (" + strings.ToLower(a.Sort) + ")", text})
	}
	if len(rows) == 0 {
		return writeLines(r.out, []string{"no rules"})
	}
	return writeLines(r.out, alignRows(rows, 3))
}

// formatFailure writes a failure of a test: a problem as compilers write it,
// after "problem:", and an expectation as its message.
func formatFailure(f model.Failure) string {
	if f.Problem {
		return "problem: " + formatDiagnostic(model.Diagnostic{Pos: f.Pos, Rule: f.Rule, Message: f.Message})
	}
	return f.Message
}

// shortenFailurePaths shortens the paths of the failures of tests to the
// working folder.
func (r reporter) shortenFailurePaths(outcomes []model.Outcome) []model.Outcome {
	out := slices.Clone(outcomes)
	for i := range out {
		fs := slices.Clone(out[i].Failures)
		for j := range fs {
			fs[j].Pos.File = r.shortenPath(fs[j].Pos.File)
		}
		out[i].Failures = fs
	}
	return out
}
