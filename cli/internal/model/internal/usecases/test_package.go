// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/suite"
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
func TestPackage(ctx context.Context, deps definitions.Dependencies, args TestPackageArgs) (TestPackageResult, error) {
	_, outcomes, ds, err := runTests(ctx, deps, args.Package)
	return TestPackageResult{Outcomes: outcomes, Diagnostics: ds}, err
}

// runTests runs every test in the package and returns the package's world
// with the outcome of each test.
func runTests(ctx context.Context, deps definitions.Dependencies, pkg definitions.Package) (definitions.World, []definitions.Outcome, []definitions.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps, pkg)
	if err != nil || len(ds) > 0 {
		return definitions.World{}, nil, ds, err
	}
	outcomes, ds, err := suite.Run(pr.loaded, pr.strata)
	if err != nil || len(ds) > 0 {
		return definitions.World{}, nil, ds, err
	}
	return pr.loaded.World, outcomes, nil, nil
}
