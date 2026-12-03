// SPDX-License-Identifier: Apache-2.0

// Package definitions holds the model's types: what its use cases take and
// return, its errors, and its dependencies.
package definitions

import (
	"fmt"

	"context"
	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/suite"

	"github.com/openfjord/of-lang/cli/internal/model/internal/source"
)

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

// KindTree shows how the package's kinds extend one another, along with its
// unions.
type KindTree struct {
	Roots  []KindNode
	Unions []Union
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
	Default  *lang.Value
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

// Explained is one kind, value type or action; Sort says which field holds
// it.
type Explained struct {
	Sort      lang.Sort
	Kind      KindInfo
	ValueType ValueTypeInfo
	Action    ActionInfo
}

// ValueCheck reports whether a value belongs to a value type. Reasons is
// empty when it does.
type ValueCheck struct {
	ValueType string
	Value     lang.Value
	Reasons   []string
}

// Relation describes how one kind relates to another: whether it is the
// other kind and why, and the shortest chains of links that connect the two.
type Relation struct {
	Kind    string
	Other   string
	Holds   bool
	Same    bool
	Because []string
	Paths   [][]string
}

// Dependency is a package that the package depends on, with the names the
// package's files use from it.
type Dependency struct {
	Package string
	Range   string
	Uses    []string
}

// PackageInfo describes the package as a whole, as pkg info shows it.
type PackageInfo struct {
	Package   string
	Version   string
	Authors   []string
	Defines   map[lang.Sort]int
	RuleTypes map[lang.RuleType]int
	Exports   lang.Exports
	DependsOn []Dependency
}

// RunOutcome is a file of facts after the rules have run over it.
type RunOutcome struct {
	World  lang.World
	Result engine.Result
}

// Change lists what one file of facts adds and removes compared with
// another.
type Change struct {
	Added   []string
	Removed []string
}

// Comparison describes what changes from one file of facts to another.
type Comparison struct {
	Stated   Change
	Derived  Change
	Rejected Change
}

// TestRun holds the outcome of each test in a package.
type TestRun struct {
	Outcomes []suite.Outcome
}

// FactLine is one fact about a thing, written as a line of text, with the
// reason it holds.
type FactLine struct {
	Fact   engine.Fact
	Text   string
	Reason engine.ReasonType
}

// ThingFacts are the facts about one thing.
type ThingFacts struct {
	World  lang.World
	ID     string
	Kinds  []FactLine
	Fields []FactLine
	Links  []FactLine
}

// Explanation describes why a fact holds, with the facts it follows from.
type Explanation struct {
	Fact   engine.Fact
	Reason engine.ReasonType
	// At is where a stated fact is written.
	At         diag.Pos
	Derivative string
	Says       string
	Bindings   []engine.Binding
	Because    []Explanation
}

// FactAnswer reports whether a fact holds, and why.
type FactAnswer struct {
	World       lang.World
	Fact        engine.Fact
	Holds       bool
	Explanation Explanation
}

// InitDefaults are the default answers that pkg init offers.
type InitDefaults struct {
	Name      string
	Version   string
	Authors   string
	Namespace string
}

// ReadDependencyFunc reads, by name, a package that another package depends
// on. It returns source.ErrPackageNotFound when there is no such package.
type ReadDependencyFunc func(ctx context.Context, name string) (source.Package, error)

// WritePackageFileFunc writes a whole file into a package, given the file's
// path within the package, replacing its previous contents.
type WritePackageFileFunc func(ctx context.Context, pkg source.Package, file string, data []byte) error

// MakePackageFolderFunc makes a folder in a package, given the folder's path
// within the package.
type MakePackageFolderFunc func(ctx context.Context, pkg source.Package, folder string) error

// Dependencies are every way the model reaches outside itself. The caller
// fills them in.
type Dependencies struct {
	ReadDependency    ReadDependencyFunc
	WritePackageFile  WritePackageFileFunc
	MakePackageFolder MakePackageFolderFunc
}

// CheckValueParams names a value type, and a value as the user wrote it.
type CheckValueParams struct {
	// Package is the package to work on.
	Package   source.Package
	ValueType string
	Text      string
}

// CompareFactsParams gives the two files of facts to run in the package.
type CompareFactsParams struct {
	// Package is the package to work on.
	Package source.Package
	Before  source.Content
	After   source.Content
}

// ExplainNameParams names one kind, value type or action.
type ExplainNameParams struct {
	// Package is the package to work on.
	Package source.Package
	Name    string
}

// InitDefaultsParams gives the new package, the words its name is built
// from, and the author to offer. The words are the place where the package
// lives, as its caller sees it, and the place that contains it. For a package
// in a folder, these are the names of the folder and of its parent folder.
type InitDefaultsParams struct {
	// Package is the package to work on.
	Package     source.Package
	Place       string
	AroundPlace string
	// Author is the author to offer, as the caller knows it.
	Author string
}

// InitPackageParams gives the new package, where it is written, and the
// answers for it.
type InitPackageParams struct {
	// Package is the package to work on.
	Package   source.Package
	Name      string
	Version   string
	Authors   []string
	Namespace string
}

// RelateKindsParams names two kinds.
type RelateKindsParams struct {
	// Package is the package to work on.
	Package source.Package
	Kind    string
	Other   string
}

// RunFactsParams gives a file of facts to run in the package.
type RunFactsParams struct {
	// Package is the package to work on.
	Package source.Package
	Facts   source.Content
}

// ShowThingParams names a thing and the file of facts to look in. With no
// file, ShowThing looks in the files in examples/ that the rules accept.
type ShowThingParams struct {
	// Package is the package to work on.
	Package source.Package
	Thing   string
	Facts   source.Content
}

// WhyFactParams names a fact: a thing and a kind, or a thing, a link and the
// thing at the link's other end. Facts is the file of facts to look in; with
// none, WhyFact looks in the files in examples/ that the rules accept.
type WhyFactParams struct {
	// Package is the package to work on.
	Package    source.Package
	Thing      string
	LinkOrKind string
	Object     string
	Facts      source.Content
}

// CheckPackageParams gives the package to check.
type CheckPackageParams struct {
	// Package is the package to work on.
	Package source.Package
}

// KindTreeParams gives the package whose kinds to show.
type KindTreeParams struct {
	// Package is the package to work on.
	Package source.Package
}

// ListKindsParams gives the package whose kinds to list.
type ListKindsParams struct {
	// Package is the package to work on.
	Package source.Package
}

// ListRulesParams gives the package whose rules to list.
type ListRulesParams struct {
	// Package is the package to work on.
	Package source.Package
}

// PackageInfoParams gives the package to describe.
type PackageInfoParams struct {
	// Package is the package to work on.
	Package source.Package
}

// TestPackageParams gives the package whose tests to run.
type TestPackageParams struct {
	// Package is the package to work on.
	Package source.Package
}

// TestCoverageParams gives the package whose test coverage to report.
type TestCoverageParams struct {
	// Package is the package to work on.
	Package source.Package
}
