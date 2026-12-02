// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/suite"
)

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
		return writeJSON(r.out, map[string]any{"tests": orEmpty(outcomes)})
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

func (r reporter) coverage(cs []suite.RuleCoverage) error {
	if r.json {
		return writeJSON(r.out, map[string]any{"rules": orEmpty(cs)})
	}
	rows := make([][]string, 0, len(cs))
	for _, c := range cs {
		var text string
		switch {
		case c.Type == string(lang.RuleConstraint) && len(c.BrokenBy)+len(c.PassedBy) > 0:
			text = "broken by " + plural(len(c.BrokenBy), "test", "none") + ", passed by " + plural(len(c.PassedBy), "test", "none")
		case c.Type == string(lang.RuleDerivative) && len(c.DerivedBy)+len(c.NotDerivedBy) > 0:
			text = "derived by " + plural(len(c.DerivedBy), "test", "none") + ", not derived by " + plural(len(c.NotDerivedBy), "test", "none")
			if len(c.MatchedBy) > 0 {
				text += ", matched by " + plural(len(c.MatchedBy), "test", "none")
			}
		case c.Type == string(lang.RuleDerivative) && len(c.MatchedBy) > 0:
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
