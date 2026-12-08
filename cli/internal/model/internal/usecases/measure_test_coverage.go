// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/suite"
)

// MeasureTestCoverageArgs gives the package whose test coverage to report.
type MeasureTestCoverageArgs struct {
	// Package is the package to work on.
	Package definitions.Package
}

// MeasureTestCoverageResult holds, for each rule, which tests cover it.
type MeasureTestCoverageResult struct {
	Coverage []definitions.RuleCoverage
	// Acceptance tells which acceptance tests cover each doc and action.
	Acceptance  []definitions.AcceptanceCoverage
	Diagnostics []definitions.Diagnostic
}

// MeasureTestCoverage runs the package's tests and reports, for each rule,
// which tests cover it.
func MeasureTestCoverage(deps definitions.Dependencies, ctx context.Context, args MeasureTestCoverageArgs) (MeasureTestCoverageResult, error) {
	w, outcomes, ds, err := setup.RunTests(deps, ctx, args.Package)
	if err != nil || len(ds) > 0 {
		return MeasureTestCoverageResult{Diagnostics: ds}, err
	}
	return MeasureTestCoverageResult{Coverage: suite.MeasureCoverage(w, outcomes), Acceptance: suite.MeasureAcceptance(w, outcomes)}, nil
}
