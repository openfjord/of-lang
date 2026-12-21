// SPDX-License-Identifier: Apache-2.0

package definitions

// Outcome is the result of one test.
type Outcome struct {
	Name     string    `json:"name"`
	Sort     string    `json:"sort"`
	File     string    `json:"file"`
	Says     string    `json:"says"`
	Failures []Failure `json:"failures"`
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
	// Covers, Given, When and Then are the keys of an acceptance test.
	Covers []string `json:"covers,omitzero"`
	Given  []string `json:"given,omitzero"`
	When   string   `json:"when,omitzero"`
	Then   []string `json:"then,omitzero"`
	// CoversQ holds the definitions that an acceptance test covers.
	CoversQ []QName `json:"-"`
	// Future is true when the test involves a future statement: it is
	// future, or it names one. Its failures are warnings (FU3).
	Future bool `json:"future,omitzero"`
}

// IsAcceptance reports whether the outcome is of an acceptance test, of
// which the tool only checks how it is written.
func (o Outcome) IsAcceptance() bool {
	return o.Sort == string(SortAcceptanceTest)
}

// Failure is one way a test did not get what it expects: a problem in its
// facts, which breaks a rule of the language, or an expectation that does
// not hold.
type Failure struct {
	// Pos is where the problem is, or where the test states the
	// expectation; zero when no one place tells it.
	Pos Pos `json:"pos,omitzero"`
	// Rule is the rule of the language that a problem breaks.
	Rule    string `json:"rule,omitzero"`
	Message string `json:"message"`
	// Problem says that the failure is a problem in the facts of the test,
	// not an expectation.
	Problem bool `json:"problem,omitzero"`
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
	// The acceptance tests that cover the rule.
	AcceptedBy []string `json:"acceptedBy,omitzero"`
}

// AcceptanceCoverage tells which acceptance tests cover one doc or one
// action: what the rules of a package cannot test.
type AcceptanceCoverage struct {
	Name      string   `json:"name"`
	Sort      string   `json:"sort"`
	CoveredBy []string `json:"coveredBy,omitzero"`
}
