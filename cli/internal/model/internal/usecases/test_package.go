// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/suite"
)

func testPackage(ctx context.Context, deps definitions.Dependencies, args definitions.TestPackageArgs) (definitions.TestRun, []definitions.Diagnostic, error) {
	_, run, ds, err := runTests(ctx, deps, args.Package)
	return run, ds, err
}

func testCoverage(ctx context.Context, deps definitions.Dependencies, args definitions.TestCoverageArgs) ([]definitions.RuleCoverage, []definitions.Diagnostic, error) {
	w, run, ds, err := runTests(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return nil, ds, err
	}
	return suite.Coverage(w, run.Outcomes), nil, nil
}

func runTests(ctx context.Context, deps definitions.Dependencies, pkg definitions.Package) (definitions.World, definitions.TestRun, []definitions.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps, pkg)
	if err != nil || len(ds) > 0 {
		return definitions.World{}, definitions.TestRun{}, ds, err
	}
	outcomes, ds, err := suite.Run(pr.loaded, pr.strata)
	if err != nil || len(ds) > 0 {
		return definitions.World{}, definitions.TestRun{}, ds, err
	}
	return pr.loaded.World, definitions.TestRun{Outcomes: outcomes}, nil, nil
}
