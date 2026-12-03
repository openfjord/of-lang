// SPDX-License-Identifier: Apache-2.0

// Package definitions holds the model's types, and nothing else: the parts
// its use cases' answers are built from, and its errors (this file), its
// dependencies (dependencies.go), the language's definitions (language.go),
// facts and how they were reached (facts.go), diagnostics (diagnostics.go),
// the packages the caller passes in (packages.go), and test results
// (tests.go). What each use case takes and returns lives beside the use case.
// Each type is plain data. Its only methods compute a value from its own
// fields, such as its text, and error types carry the method Go requires.
package definitions

import "fmt"

// NotFoundError is the error returned when the facts have no such thing.
// OnlyIn names a file in examples/ that has the thing but that the rules
// reject.
type NotFoundError struct {
	ID     string
	Path   string
	OnlyIn string
}

func (e NotFoundError) Error() string {
	switch {
	case e.Path != "":
		return fmt.Sprintf("%s is not a fact in %s", e.ID, e.Path)
	case e.OnlyIn != "":
		return fmt.Sprintf("%s is only in %s, which the rules reject", e.ID, e.OnlyIn)
	default:
		return e.ID + " is not a fact in the files of facts in examples/"
	}
}

// KindSummary is one kind in the package, with its definition as written.
type KindSummary struct {
	Name       string
	Definition string
}

// KindNode is a kind in the tree of kinds, with the kinds that extend it.
type KindNode struct {
	Name       string
	ExtendedBy []KindNode
}

// Union is a kind that is exactly one of the kinds it lists.
type Union struct {
	Name  string
	OneOf []string
}

// RuleRowType says what a row in the list of rules is.
type RuleRowType string

// The kinds of row in the list of rules.
const (
	RuleRowConstraint RuleRowType = "constraint"
	RuleRowCount      RuleRowType = "count"
	RuleRowID         RuleRowType = "id"
)

// RuleRow is a constraint rule, a link count, or a kind's id.
type RuleRow struct {
	Type RuleRowType
	// Name is a constraint rule's name, Kind.link for a count, or Kind.id
	// for an id.
	Name  string
	Says  string
	Kind  string
	Link  string
	Count string
	ID    string
}

// FieldInfo is one of a kind's fields, either its own or one from a kind it
// extends.
type FieldInfo struct {
	Name     string
	Type     string
	Optional bool
	Default  *Value
}

// CountInfo is one of a kind's link counts, with its link read as a sentence
// about a thing of each kind.
type CountInfo struct {
	Link     string
	Count    string
	Sentence string
}

// KindInfo describes one kind, as explain shows it.
type KindInfo struct {
	Name        string
	Definition  string
	Extends     string
	OneOf       []string
	Examples    []string
	NotExamples []string
	// ID is the form its things' ids take; IDFrom names the kind that
	// declares that form, when it is a broader kind.
	ID     string
	IDFrom string
	// Identity reports whether its things can perform actions; IsIdentity
	// reports whether it is the kind Identity itself.
	Identity   bool
	IsIdentity bool
	Fields     []FieldInfo
	Links      []CountInfo
}

// Limit is a keyword that limits a value type, with what it allows.
type Limit struct {
	Key  string
	Text string
}

// ValueTypeInfo describes one value type, as explain shows it.
type ValueTypeInfo struct {
	Name       string
	Definition string
	Limits     []Limit
}

// ActionInfo describes one action, as explain shows it.
type ActionInfo struct {
	Name        string
	Definition  string
	ActsOn      string
	Takes       []string
	By          []string
	Examples    []string
	NotExamples []string
}

// Dependency is a package that the package depends on, with the names the
// package's files use from it.
type Dependency struct {
	Package string
	Range   string
	Uses    []string
}

// Change lists what one file of facts adds and removes compared with
// another.
type Change struct {
	Added   []string
	Removed []string
}

// FactLine is one fact about a thing, written as a line of text, with the
// reason it holds.
type FactLine struct {
	Fact   Fact
	Text   string
	Reason ReasonType
}

// Explanation describes why a fact holds, with the facts it follows from.
type Explanation struct {
	Fact   Fact
	Reason ReasonType
	// At is where a stated fact is written.
	At         Pos
	Derivative string
	Says       string
	Bindings   []Binding
	Because    []Explanation
}
