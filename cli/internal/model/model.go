// SPDX-License-Identifier: Apache-2.0

// Package model is what the tool does with of-lang: each use case, as a
// function that returns data. It does not know how it is called — from the
// command line, from the API of the web interface, or otherwise — nor where
// packages live or how they are read. Its caller binds those choices into
// the ports in Dependencies.
package model

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/source"
	"github.com/openfjord/of-lang/cli/internal/model/internal/suite"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases"
	"github.com/openfjord/of-lang/cli/internal/model/internal/value"
)

// What the model does.

// CheckPackage checks the definitions, the docs and the files of facts in
// examples/ of the package. A package with a pending change is checked
// twice, with the change and without it; a problem that only the version
// without the change has says so.
func CheckPackage(ctx context.Context, deps Dependencies) ([]Diagnostic, error) {
	return usecases.CheckPackage(ctx, deps)
}

// CheckValue tells whether a value is a value of a value type, and what it
// must be when it is not.
func CheckValue(ctx context.Context, deps Dependencies, p CheckValueParams) (ValueCheck, []Diagnostic, error) {
	return usecases.CheckValue(ctx, deps, p)
}

// CompareFacts runs two files of facts and tells what changes from the first
// to the second: what is stated, what is derived and what is rejected.
func CompareFacts(ctx context.Context, deps Dependencies, p CompareFactsParams) (Comparison, []Diagnostic, error) {
	return usecases.CompareFacts(ctx, deps, p)
}

// ExplainName tells about one kind, value type or action of the package or
// its dependencies.
func ExplainName(ctx context.Context, deps Dependencies, p ExplainNameParams) (Explained, []Diagnostic, error) {
	return usecases.ExplainName(ctx, deps, p)
}

// InitDefaultsOf returns the answers that a new package is offered: a name
// from its place and the place around it, the first version, the default
// author, and a namespace from the name. It is an error when the package
// exists already.
func InitDefaultsOf(ctx context.Context, deps Dependencies, p InitDefaultsParams) (InitDefaults, error) {
	return usecases.InitDefaultsOf(ctx, deps, p)
}

// InitPackage writes package.yaml, makes defs/, examples/ and tests/, and
// checks the new package.
func InitPackage(ctx context.Context, deps Dependencies, p InitPackageParams) ([]Diagnostic, error) {
	return usecases.InitPackage(ctx, deps, p)
}

// KindTreeOf tells how the kinds of the package extend each other, and the
// kinds that each union lists.
func KindTreeOf(ctx context.Context, deps Dependencies) (KindTree, []Diagnostic, error) {
	return usecases.KindTreeOf(ctx, deps)
}

// ListKinds returns each kind of the package, in the order of its files.
func ListKinds(ctx context.Context, deps Dependencies) ([]KindSummary, []Diagnostic, error) {
	return usecases.ListKinds(ctx, deps)
}

// ListRules returns each constraint rule of the package, then each link
// count of its kinds, then the id of each kind that states one.
func ListRules(ctx context.Context, deps Dependencies) ([]RuleRow, []Diagnostic, error) {
	return usecases.ListRules(ctx, deps)
}

// PackageInfoOf tells about the package as a whole:
// its name, version and authors, what it defines, what it exports, and what
// it uses from each package that it depends on.
func PackageInfoOf(ctx context.Context, deps Dependencies) (PackageInfo, []Diagnostic, error) {
	return usecases.PackageInfoOf(ctx, deps)
}

// RelateKinds tells how one kind relates to another: whether it is the
// other kind, and the shortest chains of links that connect it to the other.
func RelateKinds(ctx context.Context, deps Dependencies, p RelateKindsParams) (Relation, []Diagnostic, error) {
	return usecases.RelateKinds(ctx, deps, p)
}

// RunFacts derives what follows from a file of facts and checks the rules
// and the link counts. Diagnostics mean the rules could not run.
func RunFacts(ctx context.Context, deps Dependencies, p RunFactsParams) (RunOutcome, []Diagnostic, error) {
	return usecases.RunFacts(ctx, deps, p)
}

// ShowThing returns the facts about one thing: its kinds, its fields, and
// its links in both directions, each in the order the run added it.
func ShowThing(ctx context.Context, deps Dependencies, p ShowThingParams) (ThingFacts, []Diagnostic, error) {
	return usecases.ShowThing(ctx, deps, p)
}

// TestPackage runs every test of the package, each with only its own facts.
// Diagnostics mean the tests could not run.
func TestPackage(ctx context.Context, deps Dependencies) (TestRun, []Diagnostic, error) {
	return usecases.TestPackage(ctx, deps)
}

// TestCoverage runs the tests of the package, and tells for each rule which
// tests cover it.
func TestCoverage(ctx context.Context, deps Dependencies) ([]RuleCoverage, []Diagnostic, error) {
	return usecases.TestCoverage(ctx, deps)
}

// WhyFact tells whether a fact holds, and why: where it is written, or which
// rule derived it from which facts.
func WhyFact(ctx context.Context, deps Dependencies, p WhyFactParams) (FactAnswer, []Diagnostic, error) {
	return usecases.WhyFact(ctx, deps, p)
}

// The ports: every way the model reaches outside itself. Its caller binds
// them.
type (
	Dependencies          = definitions.Dependencies
	ReadPackageFunc       = definitions.ReadPackageFunc
	ReadDependencyFunc    = definitions.ReadDependencyFunc
	WritePackageFileFunc  = definitions.WritePackageFileFunc
	MakePackageFolderFunc = definitions.MakePackageFolderFunc
	DefaultAuthorFunc     = definitions.DefaultAuthorFunc
)

// What the use cases take.
type (
	CheckValueParams   = definitions.CheckValueParams
	CompareFactsParams = definitions.CompareFactsParams
	ExplainNameParams  = definitions.ExplainNameParams
	InitDefaultsParams = definitions.InitDefaultsParams
	InitPackageParams  = definitions.InitPackageParams
	RelateKindsParams  = definitions.RelateKindsParams
	RunFactsParams     = definitions.RunFactsParams
	ShowThingParams    = definitions.ShowThingParams
	WhyFactParams      = definitions.WhyFactParams
)

// What the use cases give, and how they fail.
type (
	NotFoundError = definitions.NotFoundError
	KindSummary   = definitions.KindSummary
	KindNode      = definitions.KindNode
	Union         = definitions.Union
	KindTree      = definitions.KindTree
	RuleRowType   = definitions.RuleRowType
	RuleRow       = definitions.RuleRow
	FieldInfo     = definitions.FieldInfo
	CountInfo     = definitions.CountInfo
	KindInfo      = definitions.KindInfo
	Limit         = definitions.Limit
	ValueTypeInfo = definitions.ValueTypeInfo
	ActionInfo    = definitions.ActionInfo
	Explained     = definitions.Explained
	ValueCheck    = definitions.ValueCheck
	Relation      = definitions.Relation
	Dependency    = definitions.Dependency
	PackageInfo   = definitions.PackageInfo
	RunOutcome    = definitions.RunOutcome
	Change        = definitions.Change
	Comparison    = definitions.Comparison
	TestRun       = definitions.TestRun
	FactLine      = definitions.FactLine
	ThingFacts    = definitions.ThingFacts
	Explanation   = definitions.Explanation
	FactAnswer    = definitions.FactAnswer
	InitDefaults  = definitions.InitDefaults
)

// The types of rows of the rules.
const (
	RuleRowConstraint = definitions.RuleRowConstraint
	RuleRowCount      = definitions.RuleRowCount
	RuleRowID         = definitions.RuleRowID
)

// The language types that the use cases give.
type (
	Diagnostic   = diag.Diagnostic
	Package      = source.Package
	Content      = source.Content
	World        = lang.World
	Fact         = engine.Fact
	Reason       = engine.Reason
	ReasonType   = engine.ReasonType
	Binding      = engine.Binding
	Graph        = engine.Graph
	Result       = engine.Result
	Outcome      = suite.Outcome
	RuleCoverage = suite.RuleCoverage
)

// The sorts of definitions, the types of rules, and the kinds of values.
const (
	SortKind       = lang.SortKind
	SortLink       = lang.SortLink
	SortValueType  = lang.SortValueType
	SortAction     = lang.SortAction
	SortDoc        = lang.SortDoc
	RuleConstraint = lang.RuleConstraint
	RuleDerivative = lang.RuleDerivative
	ValueString    = lang.ValueString
)

// The kinds of facts, and why a fact holds.
const (
	FactLink         = engine.FactLink
	FactKind         = engine.FactKind
	ReasonStated     = engine.ReasonStated
	ReasonDefault    = engine.ReasonDefault
	ReasonDerivative = engine.ReasonDerivative
	ReasonUnder      = engine.ReasonUnder
	ReasonChains     = engine.ReasonChains
)

// ErrPackageNotFound is what a reader of packages returns for a package it
// does not have.
var ErrPackageNotFound = source.ErrPackageNotFound

// ManifestNames are the names that the manifest of a package may have.
func ManifestNames() []string { return slices.Clone(load.ManifestNames) }

// PackageName is the name that a manifest gives its package, or nothing.
func PackageName(file string, data []byte) string { return load.PackageName(file, data) }

// FormatDiagnostic is a diagnostic as one line of text.
func FormatDiagnostic(d Diagnostic) string { return diag.Format(d) }

// SortedDiagnostics are diagnostics in the order they are shown.
func SortedDiagnostics(ds []Diagnostic) []Diagnostic { return diag.Sorted(ds) }

// FormatValue is a value as text.
func FormatValue(v lang.Value) string { return value.Format(v) }

// PlainValue is a value as plain Go data, for JSON output.
func PlainValue(v lang.Value) any { return value.Plain(v) }

// Sentence is a fact as a sentence.
func Sentence(w World, f Fact) string { return engine.Sentence(w, f) }

// FactKey names a fact uniquely.
func FactKey(f Fact) string { return engine.Key(f) }

// Stated says whether a reason is that the fact is written in the facts.
func Stated(r Reason) bool { return engine.Stated(r) }

// Passed says whether a test passed.
func Passed(o Outcome) bool { return suite.Passed(o) }

// Article puts a or an before a word.
func Article(word string) string {
	return usecases.Article(word)
}
