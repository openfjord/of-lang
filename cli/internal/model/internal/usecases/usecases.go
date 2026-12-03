// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/suite"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/value"
)

// CheckPackage checks a package: its definitions, its docs, and the files of
// facts in its examples/ folder. If the package has a pending change, it is
// checked twice, once with the change and once without, and a problem that
// appears only without the change is marked as such.
func CheckPackage(ctx context.Context, deps definitions.Dependencies, args definitions.CheckPackageArgs) ([]definitions.Diagnostic, error) {
	return checkPackage(ctx, deps, args)
}

// CheckValue reports whether a value belongs to a value type and, if it does
// not, what the value type requires.
func CheckValue(ctx context.Context, deps definitions.Dependencies, args definitions.CheckValueArgs) (definitions.ValueCheck, []definitions.Diagnostic, error) {
	return checkValue(ctx, deps, args)
}

// CompareFacts runs the rules over two files of facts and reports what changes
// from the first to the second: what is stated, what is derived, and what is
// rejected.
func CompareFacts(ctx context.Context, deps definitions.Dependencies, args definitions.CompareFactsArgs) (definitions.Comparison, []definitions.Diagnostic, error) {
	return compareFacts(ctx, deps, args)
}

// ExplainName describes one kind, value type or action, defined in the package
// or in one of its dependencies.
func ExplainName(ctx context.Context, deps definitions.Dependencies, args definitions.ExplainNameArgs) (definitions.Explained, []definitions.Diagnostic, error) {
	return explainName(ctx, deps, args)
}

// InitDefaultsOf returns the answers a new package is offered by default: a
// name built from its place and the place that contains it, the first version,
// the author the caller gives, and a namespace built from the name. It returns
// an error if the package already has a manifest.
func InitDefaultsOf(ctx context.Context, deps definitions.Dependencies, args definitions.InitDefaultsArgs) (definitions.InitDefaults, error) {
	return initDefaultsOf(ctx, deps, args)
}

// InitPackage writes package.yaml, creates the defs/, examples/ and tests/
// folders, and checks the new package.
func InitPackage(ctx context.Context, deps definitions.Dependencies, args definitions.InitPackageArgs) ([]definitions.Diagnostic, error) {
	return initPackage(ctx, deps, args)
}

// KindTreeOf returns how the package's kinds extend one another, and which
// kinds each union lists.
func KindTreeOf(ctx context.Context, deps definitions.Dependencies, args definitions.KindTreeArgs) (definitions.KindTree, []definitions.Diagnostic, error) {
	return kindTreeOf(ctx, deps, args)
}

// ListKinds returns every kind in the package, in the order its files define
// them.
func ListKinds(ctx context.Context, deps definitions.Dependencies, args definitions.ListKindsArgs) ([]definitions.KindSummary, []definitions.Diagnostic, error) {
	return listKinds(ctx, deps, args)
}

// ListRules returns the package's constraint rules, then the link counts of its
// kinds, then the id of each kind that declares one.
func ListRules(ctx context.Context, deps definitions.Dependencies, args definitions.ListRulesArgs) ([]definitions.RuleRow, []definitions.Diagnostic, error) {
	return listRules(ctx, deps, args)
}

// PackageInfoOf describes the package as a whole: its name, version and
// authors, what it defines and exports, and what it uses from each of its
// dependencies.
func PackageInfoOf(ctx context.Context, deps definitions.Dependencies, args definitions.PackageInfoArgs) (definitions.PackageInfo, []definitions.Diagnostic, error) {
	return packageInfoOf(ctx, deps, args)
}

// RelateKinds reports how one kind relates to another: whether it is that kind,
// and the shortest chains of links that connect the two.
func RelateKinds(ctx context.Context, deps definitions.Dependencies, args definitions.RelateKindsArgs) (definitions.Relation, []definitions.Diagnostic, error) {
	return relateKinds(ctx, deps, args)
}

// RunFacts derives everything that follows from a file of facts, then checks
// the rules and the link counts. Diagnostics mean the rules could not run.
func RunFacts(ctx context.Context, deps definitions.Dependencies, args definitions.RunFactsArgs) (definitions.RunOutcome, []definitions.Diagnostic, error) {
	return runFacts(ctx, deps, args)
}

// ShowThing returns the facts about one thing: its kinds, its fields, and its
// links in both directions, each in the order the run added it.
func ShowThing(ctx context.Context, deps definitions.Dependencies, args definitions.ShowThingArgs) (definitions.ThingFacts, []definitions.Diagnostic, error) {
	return showThing(ctx, deps, args)
}

// TestPackage runs every test in the package, each against only its own facts.
// Diagnostics mean the tests could not run.
func TestPackage(ctx context.Context, deps definitions.Dependencies, args definitions.TestPackageArgs) (definitions.TestRun, []definitions.Diagnostic, error) {
	return testPackage(ctx, deps, args)
}

// TestCoverage runs the package's tests and reports, for each rule, which tests
// cover it.
func TestCoverage(ctx context.Context, deps definitions.Dependencies, args definitions.TestCoverageArgs) ([]definitions.RuleCoverage, []definitions.Diagnostic, error) {
	return testCoverage(ctx, deps, args)
}

// WhyFact reports whether a fact holds and why: where it is written, or which
// rule derived it and from which facts.
func WhyFact(ctx context.Context, deps definitions.Dependencies, args definitions.WhyFactArgs) (definitions.FactAnswer, []definitions.Diagnostic, error) {
	return whyFact(ctx, deps, args)
}

// ManifestNames returns the file names a package manifest may have.
func ManifestNames() []string { return slices.Clone(load.ManifestNames) }

// PackageName returns the name a manifest gives its package, or an empty string
// if it gives none.
func PackageName(file string, data []byte) string { return load.PackageName(file, data) }

// SortedDiagnostics returns diagnostics in the order they are shown.
func SortedDiagnostics(ds []definitions.Diagnostic) []definitions.Diagnostic { return diag.Sorted(ds) }

// FormatValue returns a value as text.
func FormatValue(v definitions.Value) string { return value.Format(v) }

// PlainValue returns a value as plain Go data, for JSON output.
func PlainValue(v definitions.Value) any { return value.Plain(v) }

// Sentence returns a fact as an English sentence.
func Sentence(w definitions.World, f definitions.Fact) string { return engine.Sentence(w, f) }

// FactKey returns a key that identifies a fact uniquely.
func FactKey(f definitions.Fact) string { return engine.Key(f) }

// Stated reports whether a fact holds because the facts state it.
func Stated(r definitions.Reason) bool { return engine.Stated(r) }

// Passed reports whether a test passed.
func Passed(o definitions.Outcome) bool { return suite.Passed(o) }
