// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/suite"
)

// CheckPackage checks a package: its definitions, its docs, and the files of
// facts in its examples/ folder. If the package has a pending change, it is
// checked twice, once with the change and once without, and a problem that
// appears only without the change is marked as such.
func CheckPackage(ctx context.Context, deps definitions.Dependencies, p definitions.CheckPackageParams) ([]diag.Diagnostic, error) {
	return checkPackage(ctx, deps, p)
}

// CheckValue reports whether a value belongs to a value type and, if it does
// not, what the value type requires.
func CheckValue(ctx context.Context, deps definitions.Dependencies, p definitions.CheckValueParams) (definitions.ValueCheck, []diag.Diagnostic, error) {
	return checkValue(ctx, deps, p)
}

// CompareFacts runs the rules over two files of facts and reports what changes
// from the first to the second: what is stated, what is derived, and what is
// rejected.
func CompareFacts(ctx context.Context, deps definitions.Dependencies, p definitions.CompareFactsParams) (definitions.Comparison, []diag.Diagnostic, error) {
	return compareFacts(ctx, deps, p)
}

// ExplainName describes one kind, value type or action, defined in the package
// or in one of its dependencies.
func ExplainName(ctx context.Context, deps definitions.Dependencies, p definitions.ExplainNameParams) (definitions.Explained, []diag.Diagnostic, error) {
	return explainName(ctx, deps, p)
}

// InitDefaultsOf returns the answers a new package is offered by default: a
// name built from its place and the place that contains it, the first version,
// the author the caller gives, and a namespace built from the name. It returns
// an error if the package already has a manifest.
func InitDefaultsOf(p definitions.InitDefaultsParams) (definitions.InitDefaults, error) {
	return initDefaultsOf(p)
}

// InitPackage writes package.yaml, creates the defs/, examples/ and tests/
// folders, and checks the new package.
func InitPackage(ctx context.Context, deps definitions.Dependencies, p definitions.InitPackageParams) ([]diag.Diagnostic, error) {
	return initPackage(ctx, deps, p)
}

// KindTreeOf returns how the package's kinds extend one another, and which
// kinds each union lists.
func KindTreeOf(ctx context.Context, deps definitions.Dependencies, p definitions.KindTreeParams) (definitions.KindTree, []diag.Diagnostic, error) {
	return kindTreeOf(ctx, deps, p)
}

// ListKinds returns every kind in the package, in the order its files define
// them.
func ListKinds(ctx context.Context, deps definitions.Dependencies, p definitions.ListKindsParams) ([]definitions.KindSummary, []diag.Diagnostic, error) {
	return listKinds(ctx, deps, p)
}

// ListRules returns the package's constraint rules, then the link counts of its
// kinds, then the id of each kind that declares one.
func ListRules(ctx context.Context, deps definitions.Dependencies, p definitions.ListRulesParams) ([]definitions.RuleRow, []diag.Diagnostic, error) {
	return listRules(ctx, deps, p)
}

// Article puts "a" or "an" before a word.
func Article(word string) string {
	return article(word)
}

// PackageInfoOf describes the package as a whole: its name, version and
// authors, what it defines and exports, and what it uses from each of its
// dependencies.
func PackageInfoOf(ctx context.Context, deps definitions.Dependencies, p definitions.PackageInfoParams) (definitions.PackageInfo, []diag.Diagnostic, error) {
	return packageInfoOf(ctx, deps, p)
}

// RelateKinds reports how one kind relates to another: whether it is that kind,
// and the shortest chains of links that connect the two.
func RelateKinds(ctx context.Context, deps definitions.Dependencies, p definitions.RelateKindsParams) (definitions.Relation, []diag.Diagnostic, error) {
	return relateKinds(ctx, deps, p)
}

// RunFacts derives everything that follows from a file of facts, then checks
// the rules and the link counts. Diagnostics mean the rules could not run.
func RunFacts(ctx context.Context, deps definitions.Dependencies, p definitions.RunFactsParams) (definitions.RunOutcome, []diag.Diagnostic, error) {
	return runFacts(ctx, deps, p)
}

// ShowThing returns the facts about one thing: its kinds, its fields, and its
// links in both directions, each in the order the run added it.
func ShowThing(ctx context.Context, deps definitions.Dependencies, p definitions.ShowThingParams) (definitions.ThingFacts, []diag.Diagnostic, error) {
	return showThing(ctx, deps, p)
}

// TestPackage runs every test in the package, each against only its own facts.
// Diagnostics mean the tests could not run.
func TestPackage(ctx context.Context, deps definitions.Dependencies, p definitions.TestPackageParams) (definitions.TestRun, []diag.Diagnostic, error) {
	return testPackage(ctx, deps, p)
}

// TestCoverage runs the package's tests and reports, for each rule, which tests
// cover it.
func TestCoverage(ctx context.Context, deps definitions.Dependencies, p definitions.TestCoverageParams) ([]suite.RuleCoverage, []diag.Diagnostic, error) {
	return testCoverage(ctx, deps, p)
}

// WhyFact reports whether a fact holds and why: where it is written, or which
// rule derived it and from which facts.
func WhyFact(ctx context.Context, deps definitions.Dependencies, p definitions.WhyFactParams) (definitions.FactAnswer, []diag.Diagnostic, error) {
	return whyFact(ctx, deps, p)
}
