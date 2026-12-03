// SPDX-License-Identifier: Apache-2.0

// Package definitions holds the types of the model: what its use cases take
// and give, its errors, and its ports.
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

// NotFoundError is the error when the facts do not have a thing. OnlyIn names
// a file of examples/ that has it but that the rules reject.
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

// KindSummary is one kind of the package, with its definition as written.
type KindSummary struct {
	Name       string
	Definition string
}

// KindNode is a kind in the tree of kinds, with the kinds that extend it.
type KindNode struct {
	Name       string
	ExtendedBy []KindNode
}

// Union is a kind that is exactly one of the kinds that it lists.
type Union struct {
	Name  string
	OneOf []string
}

// KindTree is how the kinds of the package extend each other.
type KindTree struct {
	Roots  []KindNode
	Unions []Union
}

// RuleRowType is what one row of the rules is.
type RuleRowType string

// The rows of the rules.
const (
	RuleRowConstraint RuleRowType = "constraint"
	RuleRowCount      RuleRowType = "count"
	RuleRowID         RuleRowType = "id"
)

// RuleRow is one constraint rule, one link count, or one id of a kind.
type RuleRow struct {
	Type RuleRowType
	// Name is the name of a constraint rule, or Kind.link of a count, or
	// Kind.id of an id.
	Name  string
	Says  string
	Kind  string
	Link  string
	Count string
	ID    string
}

// FieldInfo is one field of a kind, its own or from a kind that it extends.
type FieldInfo struct {
	Name     string
	Type     string
	Optional bool
	Default  *lang.Value
}

// CountInfo is one link count of a kind, with its link read for one thing of
// each kind.
type CountInfo struct {
	Link     string
	Count    string
	Sentence string
}

// KindInfo is what explain tells about one kind.
type KindInfo struct {
	Name        string
	Definition  string
	Extends     string
	OneOf       []string
	Examples    []string
	NotExamples []string
	// ID is the form of the ids of its things; IDFrom names the kind that
	// states it, when that is a broader kind.
	ID     string
	IDFrom string
	// Identity says whether its things can do actions; IsIdentity says
	// whether it is the kind Identity itself.
	Identity   bool
	IsIdentity bool
	Fields     []FieldInfo
	Links      []CountInfo
}

// Limit is one keyword that limits a value type, with what it allows.
type Limit struct {
	Key  string
	Text string
}

// ValueTypeInfo is what explain tells about one value type.
type ValueTypeInfo struct {
	Name       string
	Definition string
	Limits     []Limit
}

// ActionInfo is what explain tells about one action.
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

// ValueCheck is whether a value is a value of a value type. Reasons is empty
// when it is.
type ValueCheck struct {
	ValueType string
	Value     lang.Value
	Reasons   []string
}

// Relation is how one kind relates to another: whether it is the other, why,
// and the shortest chains of links that connect them.
type Relation struct {
	Kind    string
	Other   string
	Holds   bool
	Same    bool
	Because []string
	Paths   [][]string
}

// Dependency is one package that the package depends on, with the names that
// its files use from it.
type Dependency struct {
	Package string
	Range   string
	Uses    []string
}

// PackageInfo is what pkg info tells about the package.
type PackageInfo struct {
	Package   string
	Version   string
	Authors   []string
	Defines   map[lang.Sort]int
	RuleTypes map[lang.RuleType]int
	Exports   lang.Exports
	DependsOn []Dependency
}

// RunOutcome is a file of facts after the rules ran over it.
type RunOutcome struct {
	World  lang.World
	Result engine.Result
}

// Change is what one file of facts adds and removes, against another.
type Change struct {
	Added   []string
	Removed []string
}

// Comparison is what changes from one file of facts to another.
type Comparison struct {
	Stated   Change
	Derived  Change
	Rejected Change
}

// TestRun is the outcome of each test of a package.
type TestRun struct {
	Outcomes []suite.Outcome
}

// FactLine is one fact about a thing, as a line of text, and why it holds.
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

// Explanation is why a fact holds, with the facts that it follows from.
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

// FactAnswer is whether one fact holds, and why.
type FactAnswer struct {
	World       lang.World
	Fact        engine.Fact
	Holds       bool
	Explanation Explanation
}

// InitDefaults are the answers that pkg init offers.
type InitDefaults struct {
	Name      string
	Version   string
	Authors   string
	Namespace string
}

// ReadPackageFunc reads the package that a use case is about. The caller
// chose which one it is.
type ReadPackageFunc func(ctx context.Context) (source.Package, error)

// ReadDependencyFunc reads a package that another one depends on, by its
// name. It returns source.ErrPackageNotFound when there is no such package.
type ReadDependencyFunc func(ctx context.Context, name string) (source.Package, error)

// WritePackageFileFunc writes a whole file of the package that a use case is
// about, by its path within the package, replacing what it held.
type WritePackageFileFunc func(ctx context.Context, file string, data []byte) error

// MakePackageFolderFunc makes a folder of the package that a use case is
// about, by its path within the package.
type MakePackageFolderFunc func(ctx context.Context, folder string) error

// DefaultAuthorFunc gives the author that a new package is offered.
type DefaultAuthorFunc func(ctx context.Context) string

// Dependencies are the ports of the model: every way it reaches outside
// itself.
type Dependencies struct {
	ReadPackage       ReadPackageFunc
	ReadDependency    ReadDependencyFunc
	WritePackageFile  WritePackageFileFunc
	MakePackageFolder MakePackageFolderFunc
	DefaultAuthor     DefaultAuthorFunc
}

// CheckValueParams names a value type, and a value as the user wrote it.
type CheckValueParams struct {
	ValueType string
	Text      string
}

// CompareFactsParams gives two files of facts to run in the package.
type CompareFactsParams struct {
	Before source.Content
	After  source.Content
}

// ExplainNameParams names one kind, value type or action.
type ExplainNameParams struct {
	Name string
}

// InitDefaultsParams gives the words that a new package's name is made
// from: where the package lives, as its caller sees it, and the place around
// that. For a package in a folder, they are the names of the folder and of
// the folder above it.
type InitDefaultsParams struct {
	Place       string
	AroundPlace string
}

// InitPackageParams are the answers for the new package.
type InitPackageParams struct {
	Name      string
	Version   string
	Authors   []string
	Namespace string
}

// RelateKindsParams names two kinds.
type RelateKindsParams struct {
	Kind  string
	Other string
}

// RunFactsParams gives a file of facts to run in the package.
type RunFactsParams struct {
	Facts source.Content
}

// ShowThingParams names a thing, and the file of facts to look in; with no
// file, the files in examples/ that the rules accept.
type ShowThingParams struct {
	Thing string
	Facts source.Content
}

// WhyFactParams names a fact: a thing and a kind, or a thing, a link and the
// thing at its other end. Facts is the file of facts to look in; with none, the files in examples/ that the rules accept.
type WhyFactParams struct {
	Thing      string
	LinkOrKind string
	Object     string
	Facts      source.Content
}
