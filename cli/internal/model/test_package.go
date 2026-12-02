// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/suite"
)

// TestPackageParams names the package to test. With no folder, it is the
// package of the working folder.
type TestPackageParams struct {
	Dir        string
	SearchDirs []string
}

// TestPackage runs every test of a package, each with only its own facts.
// Diagnostics mean the tests could not run.
func TestPackage(_ context.Context, deps Dependencies, p TestPackageParams) (TestRun, []diag.Diagnostic, error) {
	_, run, ds, err := testPackage(deps, p)
	return run, ds, err
}

// TestCoverage runs the tests of a package, and tells for each rule which
// tests cover it.
func TestCoverage(_ context.Context, deps Dependencies, p TestPackageParams) ([]suite.RuleCoverage, []diag.Diagnostic, error) {
	w, run, ds, err := testPackage(deps, p)
	if err != nil || len(ds) > 0 {
		return nil, ds, err
	}
	return suite.Coverage(w, run.Outcomes), nil, nil
}

func testPackage(deps Dependencies, p TestPackageParams) (lang.World, TestRun, []diag.Diagnostic, error) {
	dir := p.Dir
	if dir == "" {
		found, err := findPackage(deps, ".")
		if err != nil {
			return lang.World{}, TestRun{}, nil, err
		}
		dir = found
	}
	pr, ds, err := prepare(deps, dir, p.SearchDirs)
	if err != nil || len(ds) > 0 {
		return lang.World{}, TestRun{}, ds, err
	}
	outcomes, ds, err := suite.Run(pr.files, pr.loaded, pr.strata)
	if err != nil || len(ds) > 0 {
		return lang.World{}, TestRun{}, ds, err
	}
	return pr.loaded.World, TestRun{Outcomes: outcomes}, nil, nil
}
