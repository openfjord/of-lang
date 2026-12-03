// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
)

// TestPackageArgs gives the package whose tests to run.
type TestPackageArgs struct {
	// Package is the package to work on.
	Package definitions.Package
}

// TestPackageResult holds the outcome of each test in a package.
type TestPackageResult struct {
	Outcomes    []definitions.Outcome
	Diagnostics []definitions.Diagnostic
}

// TestPackage runs every test in the package, each against only its own facts.
// Diagnostics mean the tests could not run.
func TestPackage(deps definitions.Dependencies, ctx context.Context, args TestPackageArgs) (TestPackageResult, error) {
	_, outcomes, ds, err := setup.RunTests(deps, ctx, args.Package)
	return TestPackageResult{Outcomes: outcomes, Diagnostics: ds}, err
}
