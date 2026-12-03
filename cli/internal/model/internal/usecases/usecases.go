// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/suite"
)

// CheckPackage checks the definitions, the docs and the files of facts in
// examples/ of the package. A package with a pending change is checked
// twice, with the change and without it; a problem that only the version
// without the change has says so.
func CheckPackage(ctx context.Context, deps definitions.Dependencies) ([]diag.Diagnostic, error) {
	return checkPackage(ctx, deps)
}

// CheckValue tells whether a value is a value of a value type, and what it
// must be when it is not.
func CheckValue(ctx context.Context, deps definitions.Dependencies, p definitions.CheckValueParams) (definitions.ValueCheck, []diag.Diagnostic, error) {
	return checkValue(ctx, deps, p)
}

// CompareFacts runs two files of facts and tells what changes from the first
// to the second: what is stated, what is derived and what is rejected.
func CompareFacts(ctx context.Context, deps definitions.Dependencies, p definitions.CompareFactsParams) (definitions.Comparison, []diag.Diagnostic, error) {
	return compareFacts(ctx, deps, p)
}

// ExplainName tells about one kind, value type or action of the package or
// its dependencies.
func ExplainName(ctx context.Context, deps definitions.Dependencies, p definitions.ExplainNameParams) (definitions.Explained, []diag.Diagnostic, error) {
	return explainName(ctx, deps, p)
}

// InitDefaultsOf returns the answers that a new package is offered: a name
// from its place and the place around it, the first version, the default
// author, and a namespace from the name. It is an error when the package
// exists already.
func InitDefaultsOf(ctx context.Context, deps definitions.Dependencies, p definitions.InitDefaultsParams) (definitions.InitDefaults, error) {
	return initDefaultsOf(ctx, deps, p)
}

// InitPackage writes package.yaml, makes defs/, examples/ and tests/, and
// checks the new package.
func InitPackage(ctx context.Context, deps definitions.Dependencies, p definitions.InitPackageParams) ([]diag.Diagnostic, error) {
	return initPackage(ctx, deps, p)
}

// KindTreeOf tells how the kinds of the package extend each other, and the
// kinds that each union lists.
func KindTreeOf(ctx context.Context, deps definitions.Dependencies) (definitions.KindTree, []diag.Diagnostic, error) {
	return kindTreeOf(ctx, deps)
}

// ListKinds returns each kind of the package, in the order of its files.
func ListKinds(ctx context.Context, deps definitions.Dependencies) ([]definitions.KindSummary, []diag.Diagnostic, error) {
	return listKinds(ctx, deps)
}

// ListRules returns each constraint rule of the package, then each link
// count of its kinds, then the id of each kind that states one.
func ListRules(ctx context.Context, deps definitions.Dependencies) ([]definitions.RuleRow, []diag.Diagnostic, error) {
	return listRules(ctx, deps)
}

// Article puts a or an before a word.
func Article(word string) string {
	return article(word)
}

// PackageInfoOf tells about the package as a whole:
// its name, version and authors, what it defines, what it exports, and what
// it uses from each package that it depends on.
func PackageInfoOf(ctx context.Context, deps definitions.Dependencies) (definitions.PackageInfo, []diag.Diagnostic, error) {
	return packageInfoOf(ctx, deps)
}

// RelateKinds tells how one kind relates to another: whether it is the
// other kind, and the shortest chains of links that connect it to the other.
func RelateKinds(ctx context.Context, deps definitions.Dependencies, p definitions.RelateKindsParams) (definitions.Relation, []diag.Diagnostic, error) {
	return relateKinds(ctx, deps, p)
}

// RunFacts derives what follows from a file of facts and checks the rules
// and the link counts. Diagnostics mean the rules could not run.
func RunFacts(ctx context.Context, deps definitions.Dependencies, p definitions.RunFactsParams) (definitions.RunOutcome, []diag.Diagnostic, error) {
	return runFacts(ctx, deps, p)
}

// ShowThing returns the facts about one thing: its kinds, its fields, and
// its links in both directions, each in the order the run added it.
func ShowThing(ctx context.Context, deps definitions.Dependencies, p definitions.ShowThingParams) (definitions.ThingFacts, []diag.Diagnostic, error) {
	return showThing(ctx, deps, p)
}

// TestPackage runs every test of the package, each with only its own facts.
// Diagnostics mean the tests could not run.
func TestPackage(ctx context.Context, deps definitions.Dependencies) (definitions.TestRun, []diag.Diagnostic, error) {
	return testPackage(ctx, deps)
}

// TestCoverage runs the tests of the package, and tells for each rule which
// tests cover it.
func TestCoverage(ctx context.Context, deps definitions.Dependencies) ([]suite.RuleCoverage, []diag.Diagnostic, error) {
	return testCoverage(ctx, deps)
}

// WhyFact tells whether a fact holds, and why: where it is written, or which
// rule derived it from which facts.
func WhyFact(ctx context.Context, deps definitions.Dependencies, p definitions.WhyFactParams) (definitions.FactAnswer, []diag.Diagnostic, error) {
	return whyFact(ctx, deps, p)
}
