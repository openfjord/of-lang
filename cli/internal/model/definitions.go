// SPDX-License-Identifier: Apache-2.0

package model

import (
	"errors"
	"fmt"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/engine"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/suite"
)

// ErrNoPackage is the error when no folder, from the start folder up, holds
// a package.
var ErrNoPackage = errors.New("no package.yaml")

// NotAFolderError is the error when check is given a file, not a package
// folder.
type NotAFolderError struct {
	Path string
}

func (e NotAFolderError) Error() string {
	return e.Path + " is a file, not a package folder"
}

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

// RuleType is what one row of the rules is.
type RuleType string

// The rows of the rules.
const (
	RuleConstraint RuleType = "constraint"
	RuleCount      RuleType = "count"
	RuleID         RuleType = "id"
)

// RuleRow is one constraint rule, one link count, or one id of a kind.
type RuleRow struct {
	Type RuleType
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
