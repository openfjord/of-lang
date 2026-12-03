// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/source"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/suite"
)

func testPackage(ctx context.Context, deps definitions.Dependencies, args definitions.TestPackageArgs) (definitions.TestRun, []diag.Diagnostic, error) {
	_, run, ds, err := runTests(ctx, deps, args.Package)
	return run, ds, err
}

func testCoverage(ctx context.Context, deps definitions.Dependencies, args definitions.TestCoverageArgs) ([]suite.RuleCoverage, []diag.Diagnostic, error) {
	w, run, ds, err := runTests(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return nil, ds, err
	}
	return suite.Coverage(w, run.Outcomes), nil, nil
}

func runTests(ctx context.Context, deps definitions.Dependencies, pkg source.Package) (lang.World, definitions.TestRun, []diag.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps, pkg)
	if err != nil || len(ds) > 0 {
		return lang.World{}, definitions.TestRun{}, ds, err
	}
	outcomes, ds, err := suite.Run(pr.loaded, pr.strata)
	if err != nil || len(ds) > 0 {
		return lang.World{}, definitions.TestRun{}, ds, err
	}
	return pr.loaded.World, definitions.TestRun{Outcomes: outcomes}, nil, nil
}
