// SPDX-License-Identifier: Apache-2.0

// Package definitions holds the model's types, and nothing else: the parts
// its use cases' answers are built from (this file), its dependencies
// (dependencies.go), the language's definitions (language.go),
// facts and how they were reached (facts.go), diagnostics (diagnostics.go),
// the packages the caller passes in (packages.go), and test results
// (tests.go). What each use case takes and returns lives beside the use case.
// Each type is plain data. Its only methods compute a value from its own
// fields, such as its text.
package definitions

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
	Fields []FieldInfo
	Links  []CountInfo
}

// ActorInfo describes one actor, as explain shows it.
type ActorInfo struct {
	Name  string
	Links []CountInfo
}

// Limit is a keyword that limits a value type, with what it allows.
type Limit struct {
	Key  string
	Text string
}

// ValueTypeInfo describes one value type, as explain shows it.
type ValueTypeInfo struct {
	Name        string
	Definition  string
	Limits      []Limit
	Examples    []Value
	NotExamples []Value
}

// ActionInfo describes one action, as explain shows it.
type ActionInfo struct {
	Name        string
	Definition  string
	Target      string
	Takes       []string
	Actors      []string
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
