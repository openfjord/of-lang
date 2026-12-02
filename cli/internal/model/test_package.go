// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/suite"
)

// TestPackage runs every test of the package, each with only its own facts.
// Diagnostics mean the tests could not run.
func TestPackage(ctx context.Context, deps Dependencies) (TestRun, []diag.Diagnostic, error) {
	_, run, ds, err := runTests(ctx, deps)
	return run, ds, err
}

// TestCoverage runs the tests of the package, and tells for each rule which
// tests cover it.
func TestCoverage(ctx context.Context, deps Dependencies) ([]suite.RuleCoverage, []diag.Diagnostic, error) {
	w, run, ds, err := runTests(ctx, deps)
	if err != nil || len(ds) > 0 {
		return nil, ds, err
	}
	return suite.Coverage(w, run.Outcomes), nil, nil
}

func runTests(ctx context.Context, deps Dependencies) (lang.World, TestRun, []diag.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps)
	if err != nil || len(ds) > 0 {
		return lang.World{}, TestRun{}, ds, err
	}
	outcomes, ds, err := suite.Run(pr.loaded, pr.strata)
	if err != nil || len(ds) > 0 {
		return lang.World{}, TestRun{}, ds, err
	}
	return pr.loaded.World, TestRun{Outcomes: outcomes}, nil, nil
}
