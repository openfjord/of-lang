// SPDX-License-Identifier: Apache-2.0

// Package model holds everything the tool can do with of-lang. Each use case
// is a function that returns data. The model does not know who calls it (the
// command line, the web interface's API, or anything else), where packages
// are stored, or how they are read. The caller makes those choices and passes
// them in as Dependencies.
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

// The use cases.

// CheckPackage checks a package: its definitions, its docs, and the files of
// facts in its examples/ folder. If the package has a pending change, it is
// checked twice, once with the change and once without, and a problem that
// appears only without the change is marked as such.
func CheckPackage(ctx context.Context, deps Dependencies) ([]Diagnostic, error) {
	return usecases.CheckPackage(ctx, deps)
}

// CheckValue reports whether a value belongs to a value type and, if it does
// not, what the value type requires.
func CheckValue(ctx context.Context, deps Dependencies, p CheckValueParams) (ValueCheck, []Diagnostic, error) {
	return usecases.CheckValue(ctx, deps, p)
}

// CompareFacts runs the rules over two files of facts and reports what changes
// from the first to the second: what is stated, what is derived, and what is
// rejected.
func CompareFacts(ctx context.Context, deps Dependencies, p CompareFactsParams) (Comparison, []Diagnostic, error) {
	return usecases.CompareFacts(ctx, deps, p)
}

// ExplainName describes one kind, value type or action, defined in the package
// or in one of its dependencies.
func ExplainName(ctx context.Context, deps Dependencies, p ExplainNameParams) (Explained, []Diagnostic, error) {
	return usecases.ExplainName(ctx, deps, p)
}

// InitDefaultsOf returns the answers a new package is offered by default: a
// name built from its place and the place that contains it, the first version,
// the default author, and a namespace built from the name. It returns an error
// if a package already exists there.
func InitDefaultsOf(ctx context.Context, deps Dependencies, p InitDefaultsParams) (InitDefaults, error) {
	return usecases.InitDefaultsOf(ctx, deps, p)
}

// InitPackage writes package.yaml, creates the defs/, examples/ and tests/
// folders, and checks the new package.
func InitPackage(ctx context.Context, deps Dependencies, p InitPackageParams) ([]Diagnostic, error) {
	return usecases.InitPackage(ctx, deps, p)
}

// KindTreeOf returns how the package's kinds extend one another, and which
// kinds each union lists.
func KindTreeOf(ctx context.Context, deps Dependencies) (KindTree, []Diagnostic, error) {
	return usecases.KindTreeOf(ctx, deps)
}

// ListKinds returns every kind in the package, in the order its files define
// them.
func ListKinds(ctx context.Context, deps Dependencies) ([]KindSummary, []Diagnostic, error) {
	return usecases.ListKinds(ctx, deps)
}

// ListRules returns the package's constraint rules, then the link counts of its
// kinds, then the id of each kind that declares one.
func ListRules(ctx context.Context, deps Dependencies) ([]RuleRow, []Diagnostic, error) {
	return usecases.ListRules(ctx, deps)
}

// PackageInfoOf describes the package as a whole: its name, version and
// authors, what it defines and exports, and what it uses from each of its
// dependencies.
func PackageInfoOf(ctx context.Context, deps Dependencies) (PackageInfo, []Diagnostic, error) {
	return usecases.PackageInfoOf(ctx, deps)
}

// RelateKinds reports how one kind relates to another: whether it is that kind,
// and the shortest chains of links that connect the two.
func RelateKinds(ctx context.Context, deps Dependencies, p RelateKindsParams) (Relation, []Diagnostic, error) {
	return usecases.RelateKinds(ctx, deps, p)
}

// RunFacts derives everything that follows from a file of facts, then checks
// the rules and the link counts. Diagnostics mean the rules could not run.
func RunFacts(ctx context.Context, deps Dependencies, p RunFactsParams) (RunOutcome, []Diagnostic, error) {
	return usecases.RunFacts(ctx, deps, p)
}

// ShowThing returns the facts about one thing: its kinds, its fields, and its
// links in both directions, each in the order the run added it.
func ShowThing(ctx context.Context, deps Dependencies, p ShowThingParams) (ThingFacts, []Diagnostic, error) {
	return usecases.ShowThing(ctx, deps, p)
}

// TestPackage runs every test in the package, each against only its own facts.
// Diagnostics mean the tests could not run.
func TestPackage(ctx context.Context, deps Dependencies) (TestRun, []Diagnostic, error) {
	return usecases.TestPackage(ctx, deps)
}

// TestCoverage runs the package's tests and reports, for each rule, which tests
// cover it.
func TestCoverage(ctx context.Context, deps Dependencies) ([]RuleCoverage, []Diagnostic, error) {
	return usecases.TestCoverage(ctx, deps)
}

// WhyFact reports whether a fact holds and why: where it is written, or which
// rule derived it and from which facts.
func WhyFact(ctx context.Context, deps Dependencies, p WhyFactParams) (FactAnswer, []Diagnostic, error) {
	return usecases.WhyFact(ctx, deps, p)
}

// The dependencies: every way the model reaches outside itself. The caller
// fills them in.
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

// What the use cases return, and the errors they return.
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

// The kinds of row in the list of rules.
const (
	RuleRowConstraint = definitions.RuleRowConstraint
	RuleRowCount      = definitions.RuleRowCount
	RuleRowID         = definitions.RuleRowID
)

// The language types that appear in what the use cases return.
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

// The sorts of definition, the types of rule, and the kinds of value.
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

// The kinds of fact, and the reasons a fact can hold.
const (
	FactLink         = engine.FactLink
	FactKind         = engine.FactKind
	ReasonStated     = engine.ReasonStated
	ReasonDefault    = engine.ReasonDefault
	ReasonDerivative = engine.ReasonDerivative
	ReasonUnder      = engine.ReasonUnder
	ReasonChains     = engine.ReasonChains
)

// ErrPackageNotFound is the error a package reader returns when it does not
// have the package asked for.
var ErrPackageNotFound = source.ErrPackageNotFound

// ManifestNames returns the file names a package manifest may have.
func ManifestNames() []string { return slices.Clone(load.ManifestNames) }

// PackageName returns the name a manifest gives its package, or an empty string
// if it gives none.
func PackageName(file string, data []byte) string { return load.PackageName(file, data) }

// FormatDiagnostic returns a diagnostic as one line of text.
func FormatDiagnostic(d Diagnostic) string { return diag.Format(d) }

// SortedDiagnostics returns diagnostics in the order they are shown.
func SortedDiagnostics(ds []Diagnostic) []Diagnostic { return diag.Sorted(ds) }

// FormatValue returns a value as text.
func FormatValue(v lang.Value) string { return value.Format(v) }

// PlainValue returns a value as plain Go data, for JSON output.
func PlainValue(v lang.Value) any { return value.Plain(v) }

// Sentence returns a fact as an English sentence.
func Sentence(w World, f Fact) string { return engine.Sentence(w, f) }

// FactKey returns a key that identifies a fact uniquely.
func FactKey(f Fact) string { return engine.Key(f) }

// Stated reports whether a fact holds because the facts state it.
func Stated(r Reason) bool { return engine.Stated(r) }

// Passed reports whether a test passed.
func Passed(o Outcome) bool { return suite.Passed(o) }

// Article puts "a" or "an" before a word.
func Article(word string) string {
	return usecases.Article(word)
}
