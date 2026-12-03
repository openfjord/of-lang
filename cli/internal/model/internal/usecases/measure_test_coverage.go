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
	Coverage    []definitions.RuleCoverage
	Diagnostics []definitions.Diagnostic
}

// MeasureTestCoverage runs the package's tests and reports, for each rule,
// which tests cover it.
func MeasureTestCoverage(ctx context.Context, deps definitions.Dependencies, args MeasureTestCoverageArgs) (MeasureTestCoverageResult, error) {
	w, outcomes, ds, err := setup.RunTests(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return MeasureTestCoverageResult{Diagnostics: ds}, err
	}
	return MeasureTestCoverageResult{Coverage: suite.MeasureCoverage(w, outcomes)}, nil
}
