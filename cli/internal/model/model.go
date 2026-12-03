// SPDX-License-Identifier: Apache-2.0

// Package model holds everything the tool can do with of-lang. Each use case
// is a function that returns data. The model does not know who calls it (the
// command line, the web interface's API, or anything else), where packages
// are stored, or how they are read. The caller makes those choices and passes
// them in as Dependencies.
package model

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases"
)

// The use cases.

// CheckPackage checks a package: its definitions, its docs, and the files of
// facts in its examples/ folder. If the package has a pending change, it is
// checked twice, once with the change and once without, and a problem that
// appears only without the change is marked as such.
func CheckPackage(ctx context.Context, deps Dependencies, args CheckPackageArgs) (CheckPackageResult, error) {
	return usecases.CheckPackage(ctx, deps, args)
}

// CheckValue reports whether a value belongs to a value type and, if it does
// not, what the value type requires.
func CheckValue(ctx context.Context, deps Dependencies, args CheckValueArgs) (CheckValueResult, error) {
	return usecases.CheckValue(ctx, deps, args)
}

// CompareFacts runs the rules over two files of facts and reports what changes
// from the first to the second: what is stated, what is derived, and what is
// rejected.
func CompareFacts(ctx context.Context, deps Dependencies, args CompareFactsArgs) (CompareFactsResult, error) {
	return usecases.CompareFacts(ctx, deps, args)
}

// ExplainName describes one kind, value type or action, defined in the package
// or in one of its dependencies.
func ExplainName(ctx context.Context, deps Dependencies, args ExplainNameArgs) (ExplainNameResult, error) {
	return usecases.ExplainName(ctx, deps, args)
}

// SuggestInitDefaults returns the answers a new package is offered by default:
// a name built from its place and the place that contains it, the first
// version, the author the caller gives, and a namespace built from the name. It
// returns an error if the package already has a manifest.
func SuggestInitDefaults(ctx context.Context, deps Dependencies, args SuggestInitDefaultsArgs) (SuggestInitDefaultsResult, error) {
	return usecases.SuggestInitDefaults(ctx, deps, args)
}

// InitPackage writes package.yaml, creates the defs/, examples/ and tests/
// folders, and checks the new package.
func InitPackage(ctx context.Context, deps Dependencies, args InitPackageArgs) (InitPackageResult, error) {
	return usecases.InitPackage(ctx, deps, args)
}

// BuildKindTree returns how the package's kinds extend one another, and which
// kinds each union lists.
func BuildKindTree(ctx context.Context, deps Dependencies, args BuildKindTreeArgs) (BuildKindTreeResult, error) {
	return usecases.BuildKindTree(ctx, deps, args)
}

// ListKinds returns every kind in the package, in the order its files define
// them.
func ListKinds(ctx context.Context, deps Dependencies, args ListKindsArgs) (ListKindsResult, error) {
	return usecases.ListKinds(ctx, deps, args)
}

// ListRules returns the package's constraint rules, then the link counts of its
// kinds, then the id of each kind that declares one.
func ListRules(ctx context.Context, deps Dependencies, args ListRulesArgs) (ListRulesResult, error) {
	return usecases.ListRules(ctx, deps, args)
}

// DescribePackage describes the package as a whole: its name, version and
// authors, what it defines and exports, and what it uses from each of its
// dependencies.
func DescribePackage(ctx context.Context, deps Dependencies, args DescribePackageArgs) (DescribePackageResult, error) {
	return usecases.DescribePackage(ctx, deps, args)
}

// RelateKinds reports how one kind relates to another: whether it is that kind,
// and the shortest chains of links that connect the two.
func RelateKinds(ctx context.Context, deps Dependencies, args RelateKindsArgs) (RelateKindsResult, error) {
	return usecases.RelateKinds(ctx, deps, args)
}

// RunFacts derives everything that follows from a file of facts, then checks
// the rules and the link counts. Diagnostics mean the rules could not run.
func RunFacts(ctx context.Context, deps Dependencies, args RunFactsArgs) (RunFactsResult, error) {
	return usecases.RunFacts(ctx, deps, args)
}

// ShowThing returns the facts about one thing: its kinds, its fields, and its
// links in both directions, each in the order the run added it.
func ShowThing(ctx context.Context, deps Dependencies, args ShowThingArgs) (ShowThingResult, error) {
	return usecases.ShowThing(ctx, deps, args)
}

// TestPackage runs every test in the package, each against only its own facts.
// Diagnostics mean the tests could not run.
func TestPackage(ctx context.Context, deps Dependencies, args TestPackageArgs) (TestPackageResult, error) {
	return usecases.TestPackage(ctx, deps, args)
}

// MeasureTestCoverage runs the package's tests and reports, for each rule,
// which tests cover it.
func MeasureTestCoverage(ctx context.Context, deps Dependencies, args MeasureTestCoverageArgs) (MeasureTestCoverageResult, error) {
	return usecases.MeasureTestCoverage(ctx, deps, args)
}

// ExplainFact reports whether a fact holds and why: where it is written, or
// which rule derived it and from which facts.
func ExplainFact(ctx context.Context, deps Dependencies, args ExplainFactArgs) (ExplainFactResult, error) {
	return usecases.ExplainFact(ctx, deps, args)
}

// The dependencies: every way the model reaches outside itself. The caller
// fills them in.
type (
	Dependencies          = definitions.Dependencies
	ReadDependencyFunc    = definitions.ReadDependencyFunc
	WritePackageFileFunc  = definitions.WritePackageFileFunc
	MakePackageFolderFunc = definitions.MakePackageFolderFunc
)

// What the use cases take.
type (
	CheckPackageArgs        = usecases.CheckPackageArgs
	BuildKindTreeArgs       = usecases.BuildKindTreeArgs
	ListKindsArgs           = usecases.ListKindsArgs
	ListRulesArgs           = usecases.ListRulesArgs
	DescribePackageArgs     = usecases.DescribePackageArgs
	TestPackageArgs         = usecases.TestPackageArgs
	MeasureTestCoverageArgs = usecases.MeasureTestCoverageArgs
	CheckValueArgs          = usecases.CheckValueArgs
	CompareFactsArgs        = usecases.CompareFactsArgs
	ExplainNameArgs         = usecases.ExplainNameArgs
	SuggestInitDefaultsArgs = usecases.SuggestInitDefaultsArgs
	InitPackageArgs         = usecases.InitPackageArgs
	RelateKindsArgs         = usecases.RelateKindsArgs
	RunFactsArgs            = usecases.RunFactsArgs
	ShowThingArgs           = usecases.ShowThingArgs
	ExplainFactArgs         = usecases.ExplainFactArgs
)

// What the use cases return.
type (
	CheckPackageResult        = usecases.CheckPackageResult
	BuildKindTreeResult       = usecases.BuildKindTreeResult
	ListKindsResult           = usecases.ListKindsResult
	ListRulesResult           = usecases.ListRulesResult
	DescribePackageResult     = usecases.DescribePackageResult
	TestPackageResult         = usecases.TestPackageResult
	MeasureTestCoverageResult = usecases.MeasureTestCoverageResult
	CheckValueResult          = usecases.CheckValueResult
	CompareFactsResult        = usecases.CompareFactsResult
	ExplainNameResult         = usecases.ExplainNameResult
	SuggestInitDefaultsResult = usecases.SuggestInitDefaultsResult
	InitPackageResult         = usecases.InitPackageResult
	RelateKindsResult         = usecases.RelateKindsResult
	RunFactsResult            = usecases.RunFactsResult
	ShowThingResult           = usecases.ShowThingResult
	ExplainFactResult         = usecases.ExplainFactResult
)

// What the use cases' answers are built from, and the errors they return.
type (
	NotFoundError = definitions.NotFoundError
	KindSummary   = definitions.KindSummary
	KindNode      = definitions.KindNode
	Union         = definitions.Union
	RuleRowType   = definitions.RuleRowType
	RuleRow       = definitions.RuleRow
	FieldInfo     = definitions.FieldInfo
	CountInfo     = definitions.CountInfo
	KindInfo      = definitions.KindInfo
	Limit         = definitions.Limit
	ValueTypeInfo = definitions.ValueTypeInfo
	ActionInfo    = definitions.ActionInfo
	Dependency    = definitions.Dependency
	Change        = definitions.Change
	FactLine      = definitions.FactLine
	Explanation   = definitions.Explanation
)

// The kinds of row in the list of rules.
const (
	RuleRowConstraint = definitions.RuleRowConstraint
	RuleRowCount      = definitions.RuleRowCount
	RuleRowID         = definitions.RuleRowID
)

// The language types that appear in what the use cases return.
type (
	Diagnostic   = definitions.Diagnostic
	Package      = definitions.Package
	Content      = definitions.Content
	World        = definitions.World
	Fact         = definitions.Fact
	Reason       = definitions.Reason
	ReasonType   = definitions.ReasonType
	Binding      = definitions.Binding
	Graph        = definitions.Graph
	Result       = definitions.Result
	Outcome      = definitions.Outcome
	RuleCoverage = definitions.RuleCoverage
)

// The sorts of definition, the types of rule, and the kinds of value.
const (
	SortKind       = definitions.SortKind
	SortLink       = definitions.SortLink
	SortValueType  = definitions.SortValueType
	SortAction     = definitions.SortAction
	SortDoc        = definitions.SortDoc
	RuleConstraint = definitions.RuleConstraint
	RuleDerivative = definitions.RuleDerivative
	ValueString    = definitions.ValueString
)

// The kinds of fact, and the reasons a fact can hold.
const (
	FactLink         = definitions.FactLink
	FactKind         = definitions.FactKind
	ReasonStated     = definitions.ReasonStated
	ReasonDefault    = definitions.ReasonDefault
	ReasonDerivative = definitions.ReasonDerivative
	ReasonUnder      = definitions.ReasonUnder
	ReasonChains     = definitions.ReasonChains
)

// ErrPackageNotFound is the error a package reader returns when it does not
// have the package asked for.
var ErrPackageNotFound = definitions.ErrPackageNotFound

// ListManifestNames returns the file names a package manifest may have.
func ListManifestNames() []string {
	return usecases.ListManifestNames()
}

// ReadPackageName returns the name a manifest gives its package, or an empty
// string if it gives none.
func ReadPackageName(file string, data []byte) string {
	return usecases.ReadPackageName(file, data)
}

// SortDiagnostics returns diagnostics in the order they are shown.
func SortDiagnostics(ds []Diagnostic) []Diagnostic {
	return usecases.SortDiagnostics(ds)
}

// FormatValue returns a value as text.
func FormatValue(v definitions.Value) string {
	return usecases.FormatValue(v)
}

// ConvertValueToPlain returns a value as plain Go data, for JSON output.
func ConvertValueToPlain(v definitions.Value) any {
	return usecases.ConvertValueToPlain(v)
}

// DescribeFact returns a fact as an English sentence.
func DescribeFact(w World, f Fact) string {
	return usecases.DescribeFact(w, f)
}

// IdentifyFact returns a key that identifies a fact uniquely.
func IdentifyFact(f Fact) string {
	return usecases.IdentifyFact(f)
}

// IsStated reports whether a fact holds because the facts state it.
func IsStated(r Reason) bool {
	return usecases.IsStated(r)
}

// HasPassed reports whether a test passed.
func HasPassed(o Outcome) bool {
	return usecases.HasPassed(o)
}
