// SPDX-License-Identifier: Apache-2.0

package definitions

// Outcome is the result of one test.
type Outcome struct {
	Name     string   `json:"name"`
	Sort     string   `json:"sort"`
	File     string   `json:"file"`
	Says     string   `json:"says"`
	Failures []string `json:"failures"`
	// Rejected names the constraints and counts the test expects to be
	// broken, with a count written as Kind.link.
	Rejected []string `json:"rejected,omitzero"`
	// Derived holds the facts the test expects to hold, and NotDerived the
	// facts it expects not to hold. Neither includes terms.
	Derived    []Fact `json:"-"`
	NotDerived []Fact `json:"-"`
	// Terms reports whether the test expects any terms.
	Terms bool `json:"-"`
	// Matches counts the patterns under matches.
	Matches int `json:"-"`
	// Patterns holds the patterns under matches.
	Patterns []Statement `json:"-"`
	// Facts holds the test's facts.
	Facts *Graph `json:"-"`
}

// HasPassed reports whether the test passed: it passed when nothing failed.
func (o Outcome) HasPassed() bool {
	return len(o.Failures) == 0
}

// RuleCoverage describes how the tests cover one rule.
type RuleCoverage struct {
	Rule string `json:"rule"`
	Type string `json:"type"`
	// For a constraint: the tests that expect it to be broken, and the tests
	// whose facts it looks at and lets pass.
	BrokenBy []string `json:"brokenBy,omitzero"`
	PassedBy []string `json:"passedBy,omitzero"`
	// For a derivative: the tests that expect a fact it derives, and the
	// tests that expect such a fact not to be derived.
	DerivedBy    []string `json:"derivedBy,omitzero"`
	NotDerivedBy []string `json:"notDerivedBy,omitzero"`
	// For a derivative: the tests with a pattern under matches that uses
	// something it derives.
	MatchedBy []string `json:"matchedBy,omitzero"`
}
