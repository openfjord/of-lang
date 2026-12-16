// SPDX-License-Identifier: Apache-2.0

// Package model holds everything the tool can do with of-lang. Each use case
// is a function that returns data. The model does not know who calls it (the
// command line, the web interface's API, or anything else), where packages
// are stored, or how they are read. The caller makes those choices and passes
// them in as Dependencies.
package model

import (
	"context"
	"maps"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/uimap"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases"
)

// The use cases.

// CheckPackage checks a package: its definitions, its docs, and the files of
// facts in its docs/examples/ folder.
func CheckPackage(deps Dependencies, ctx context.Context, args CheckPackageArgs) (CheckPackageResult, error) {
	return usecases.CheckPackage(deps, ctx, args)
}

// CheckValue reports whether a value belongs to a value type and, if it does
// not, what the value type requires.
func CheckValue(deps Dependencies, ctx context.Context, args CheckValueArgs) (CheckValueResult, error) {
	return usecases.CheckValue(deps, ctx, args)
}

// CompareFacts runs the rules over two files of facts and reports what changes
// from the first to the second: what is stated, what is derived, and what is
// rejected.
func CompareFacts(deps Dependencies, ctx context.Context, args CompareFactsArgs) (CompareFactsResult, error) {
	return usecases.CompareFacts(deps, ctx, args)
}

// ExplainName describes one kind, value type or action, defined in the package
// or in one of its dependencies.
func ExplainName(deps Dependencies, ctx context.Context, args ExplainNameArgs) (ExplainNameResult, error) {
	return usecases.ExplainName(deps, ctx, args)
}

// SuggestInitDefaults returns the answers a new package is offered by default:
// a name built from its place and the place that contains it, the first
// version, the author the caller gives, and a namespace built from the name. It
// returns an error if the package already has a manifest.
func SuggestInitDefaults(deps Dependencies, ctx context.Context, args SuggestInitDefaultsArgs) (SuggestInitDefaultsResult, error) {
	return usecases.SuggestInitDefaults(deps, ctx, args)
}

// InitPackage writes package.of.yaml, creates the defs/, docs/examples/ and tests/
// folders, and checks the new package.
func InitPackage(deps Dependencies, ctx context.Context, args InitPackageArgs) (InitPackageResult, error) {
	return usecases.InitPackage(deps, ctx, args)
}

// BuildKindTree returns how the package's kinds extend one another, and which
// kinds each union lists.
func BuildKindTree(deps Dependencies, ctx context.Context, args BuildKindTreeArgs) (BuildKindTreeResult, error) {
	return usecases.BuildKindTree(deps, ctx, args)
}

// ListKinds returns every kind in the package, in the order its files define
// them.
func ListKinds(deps Dependencies, ctx context.Context, args ListKindsArgs) (ListKindsResult, error) {
	return usecases.ListKinds(deps, ctx, args)
}

// ListRules returns the package's constraint rules, then the link counts of its
// kinds, then the id of each kind that declares one.
func ListRules(deps Dependencies, ctx context.Context, args ListRulesArgs) (ListRulesResult, error) {
	return usecases.ListRules(deps, ctx, args)
}

// DescribePackage describes the package as a whole: its name, version and
// authors, what it defines and exports, and what it uses from each of its
// dependencies.
func DescribePackage(deps Dependencies, ctx context.Context, args DescribePackageArgs) (DescribePackageResult, error) {
	return usecases.DescribePackage(deps, ctx, args)
}

// DescribePackageContents describes what a package holds, for a tool that
// shows it and edits it: its files of definitions, tags, dependencies and
// stylesheets, and a version of its files. It describes a package with
// problems as far as it can read it.
func DescribePackageContents(deps Dependencies, ctx context.Context, args DescribePackageContentsArgs) (DescribePackageContentsResult, error) {
	return usecases.DescribePackageContents(deps, ctx, args)
}

// DrawMap builds the map of a view of a package, drawn with a stylesheet,
// for of-lang ui to lay out and draw.
func DrawMap(deps Dependencies, ctx context.Context, args DrawMapArgs) (DrawMapResult, error) {
	return usecases.DrawMap(deps, ctx, args)
}

// ReadViewFile reads one file of views/ of a package, a view or a
// stylesheet, with its problems.
func ReadViewFile(deps Dependencies, ctx context.Context, args ReadViewFileArgs) (ReadViewFileResult, error) {
	return usecases.ReadViewFile(deps, ctx, args)
}

// WriteViewFile writes a file of views/, from its text or its plain data.
func WriteViewFile(deps Dependencies, ctx context.Context, args WriteViewFileArgs) (EditResult, error) {
	return usecases.WriteViewFile(deps, ctx, args)
}

// DeleteViewFile removes a file of views/.
func DeleteViewFile(deps Dependencies, ctx context.Context, args DeleteViewFileArgs) (EditResult, error) {
	return usecases.DeleteViewFile(deps, ctx, args)
}

// ReadDefinition reads one definition as its file writes it, with what
// names it.
func ReadDefinition(deps Dependencies, ctx context.Context, args ReadDefinitionArgs) (ReadDefinitionResult, error) {
	return usecases.ReadDefinition(deps, ctx, args)
}

// ReplaceDefinitionText puts new text in the place of a definition.
func ReplaceDefinitionText(deps Dependencies, ctx context.Context, args ReplaceDefinitionTextArgs) (EditResult, error) {
	return usecases.ReplaceDefinitionText(deps, ctx, args)
}

// CreateDefinition adds statements to a file of defs/.
func CreateDefinition(deps Dependencies, ctx context.Context, args CreateDefinitionArgs) (EditResult, error) {
	return usecases.CreateDefinition(deps, ctx, args)
}

// DeleteDefinition removes a definition from its file.
func DeleteDefinition(deps Dependencies, ctx context.Context, args DeleteDefinitionArgs) (EditResult, error) {
	return usecases.DeleteDefinition(deps, ctx, args)
}

// ApplyEdits applies structured edits, all or none.
func ApplyEdits(deps Dependencies, ctx context.Context, args ApplyEditsArgs) (EditResult, error) {
	return usecases.ApplyEdits(deps, ctx, args)
}

// UndoEdit takes back the last edit in the journal of a package.
func UndoEdit(deps Dependencies, ctx context.Context, args UndoEditArgs) (EditResult, error) {
	return usecases.UndoEdit(deps, ctx, args)
}

// RedoEdit does again the last edit that undo took back.
func RedoEdit(deps Dependencies, ctx context.Context, args RedoEditArgs) (EditResult, error) {
	return usecases.RedoEdit(deps, ctx, args)
}

// DescribeJournal tells what undo and redo can do.
func DescribeJournal(deps Dependencies, ctx context.Context, args DescribeJournalArgs) (DescribeJournalResult, error) {
	return usecases.DescribeJournal(deps, ctx, args)
}

// ReadFilesVersion returns the version of a package's files, which changes
// with each change to them.
func ReadFilesVersion(pkg Package) (string, error) {
	return usecases.ReadFilesVersion(pkg)
}

// ReadFileVersions returns the version of a package's files, and a hash of
// each file by its path, so a caller can tell which files changed.
func ReadFileVersions(pkg Package) (string, map[string]string, error) {
	return usecases.ReadFileVersions(pkg)
}

// RelateKinds reports how one kind relates to another: whether it is that kind,
// and the shortest chains of links that connect the two.
func RelateKinds(deps Dependencies, ctx context.Context, args RelateKindsArgs) (RelateKindsResult, error) {
	return usecases.RelateKinds(deps, ctx, args)
}

// RunFacts derives everything that follows from a file of facts, then checks
// the rules and the link counts. Diagnostics mean the rules could not run.
func RunFacts(deps Dependencies, ctx context.Context, args RunFactsArgs) (RunFactsResult, error) {
	return usecases.RunFacts(deps, ctx, args)
}

// ShowThing returns the facts about one thing: its kinds, its fields, and its
// links in both directions, each in the order the run added it.
func ShowThing(deps Dependencies, ctx context.Context, args ShowThingArgs) (ShowThingResult, error) {
	return usecases.ShowThing(deps, ctx, args)
}

// TestPackage runs every test in the package, each against only its own facts.
// Diagnostics mean the tests could not run.
func TestPackage(deps Dependencies, ctx context.Context, args TestPackageArgs) (TestPackageResult, error) {
	return usecases.TestPackage(deps, ctx, args)
}

// MeasureTestCoverage runs the package's tests and reports, for each rule,
// which tests cover it.
func MeasureTestCoverage(deps Dependencies, ctx context.Context, args MeasureTestCoverageArgs) (MeasureTestCoverageResult, error) {
	return usecases.MeasureTestCoverage(deps, ctx, args)
}

// ExplainFact reports whether a fact holds and why: where it is written, or
// which rule derived it and from which facts.
func ExplainFact(deps Dependencies, ctx context.Context, args ExplainFactArgs) (ExplainFactResult, error) {
	return usecases.ExplainFact(deps, ctx, args)
}

// The dependencies: every way the model reaches outside itself. The caller
// fills them in.
type (
	Dependencies          = definitions.Dependencies
	ReadDependencyFunc    = definitions.ReadDependencyFunc
	WritePackageFileFunc  = definitions.WritePackageFileFunc
	MakePackageFolderFunc = definitions.MakePackageFolderFunc
	RemovePackageFileFunc = definitions.RemovePackageFileFunc
	ReadJournalFunc       = definitions.ReadJournalFunc
	WriteJournalFunc      = definitions.WriteJournalFunc
)

// What the use cases take.
type (
	CheckPackageArgs            = usecases.CheckPackageArgs
	BuildKindTreeArgs           = usecases.BuildKindTreeArgs
	ListKindsArgs               = usecases.ListKindsArgs
	ListRulesArgs               = usecases.ListRulesArgs
	DescribePackageArgs         = usecases.DescribePackageArgs
	DescribePackageContentsArgs = usecases.DescribePackageContentsArgs
	DrawMapArgs                 = usecases.DrawMapArgs
	ReadViewFileArgs            = usecases.ReadViewFileArgs
	WriteViewFileArgs           = usecases.WriteViewFileArgs
	DeleteViewFileArgs          = usecases.DeleteViewFileArgs
	ReadDefinitionArgs          = usecases.ReadDefinitionArgs
	ReplaceDefinitionTextArgs   = usecases.ReplaceDefinitionTextArgs
	UndoEditArgs                = usecases.UndoEditArgs
	RedoEditArgs                = usecases.RedoEditArgs
	DescribeJournalArgs         = usecases.DescribeJournalArgs
	CreateDefinitionArgs        = usecases.CreateDefinitionArgs
	DeleteDefinitionArgs        = usecases.DeleteDefinitionArgs
	ApplyEditsArgs              = usecases.ApplyEditsArgs
	TestPackageArgs             = usecases.TestPackageArgs
	MeasureTestCoverageArgs     = usecases.MeasureTestCoverageArgs
	CheckValueArgs              = usecases.CheckValueArgs
	CompareFactsArgs            = usecases.CompareFactsArgs
	ExplainNameArgs             = usecases.ExplainNameArgs
	SuggestInitDefaultsArgs     = usecases.SuggestInitDefaultsArgs
	InitPackageArgs             = usecases.InitPackageArgs
	RelateKindsArgs             = usecases.RelateKindsArgs
	RunFactsArgs                = usecases.RunFactsArgs
	ShowThingArgs               = usecases.ShowThingArgs
	ExplainFactArgs             = usecases.ExplainFactArgs
)

// What the use cases return.
type (
	CheckPackageResult            = usecases.CheckPackageResult
	BuildKindTreeResult           = usecases.BuildKindTreeResult
	ListKindsResult               = usecases.ListKindsResult
	ListRulesResult               = usecases.ListRulesResult
	DescribePackageResult         = usecases.DescribePackageResult
	DescribePackageContentsResult = usecases.DescribePackageContentsResult
	ViewSummary                   = usecases.ViewSummary
	DrawMapResult                 = usecases.DrawMapResult
	ReadViewFileResult            = usecases.ReadViewFileResult
	ReadDefinitionResult          = usecases.ReadDefinitionResult
	EditResult                    = usecases.EditResult
	DescribeJournalResult         = usecases.DescribeJournalResult
	Reference                     = usecases.Reference
	Operation                     = usecases.Operation
	OperationType                 = usecases.OperationType
	BadEditError                  = usecases.BadEditError
	UIProblem                     = usecases.Problem
	UIMap                         = uimap.Map
	UIBox                         = uimap.Box
	UIAnchor                      = uimap.Anchor
	TestPackageResult             = usecases.TestPackageResult
	MeasureTestCoverageResult     = usecases.MeasureTestCoverageResult
	CheckValueResult              = usecases.CheckValueResult
	CompareFactsResult            = usecases.CompareFactsResult
	ExplainNameResult             = usecases.ExplainNameResult
	SuggestInitDefaultsResult     = usecases.SuggestInitDefaultsResult
	InitPackageResult             = usecases.InitPackageResult
	RelateKindsResult             = usecases.RelateKindsResult
	RunFactsResult                = usecases.RunFactsResult
	ShowThingResult               = usecases.ShowThingResult
	ExplainFactResult             = usecases.ExplainFactResult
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
	ActorInfo     = definitions.ActorInfo
	Dependency    = definitions.Dependency
	TagDecl       = definitions.TagDecl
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
	Violation    = definitions.Violation
	Outcome      = definitions.Outcome
	Failure      = definitions.Failure
	RuleCoverage = definitions.RuleCoverage
	// AcceptanceCoverage tells which acceptance tests cover a doc or an action.
	AcceptanceCoverage = definitions.AcceptanceCoverage
)

// The sorts of definition, the types of rule, and the kinds of value.
const (
	SortKind       = definitions.SortKind
	SortLink       = definitions.SortLink
	SortValueType  = definitions.SortValueType
	SortAction     = definitions.SortAction
	SortActor      = definitions.SortActor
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
	return slices.Clone(load.ManifestNames)
}

// ListOldManifestNames returns the names a manifest had before. A folder
// with a manifest by an old name is a package that the tool refuses (PK1):
// it finds the folder, and the check says to rename the manifest.
func ListOldManifestNames() []string {
	return slices.Sorted(maps.Keys(load.OldManifestNames))
}

// ReadPackageName returns the name a manifest gives its package, or an empty
// string if it gives none.
func ReadPackageName(file string, data []byte) string {
	return load.ReadPackageName(file, data)
}

// SortDiagnostics returns diagnostics in the order they are shown.
func SortDiagnostics(ds []Diagnostic) []Diagnostic {
	return diag.Sort(ds)
}

// DescribeFact returns a fact as an English sentence.
func DescribeFact(w World, f Fact) string {
	return engine.DescribeFact(w, f)
}

// The errors of of-lang ui's edits.
var (
	ErrVersionConflict = usecases.ErrVersionConflict
	ErrNotFound        = usecases.ErrNotFound
	ErrReadOnly        = usecases.ErrReadOnly
	ErrNotInJournal    = usecases.ErrNotInJournal
)
