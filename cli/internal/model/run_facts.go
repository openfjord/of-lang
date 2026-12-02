// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
)

// RunFactsParams names a file of facts. Its package is the nearest one from
// the folder of the file up.
type RunFactsParams struct {
	Path       string
	SearchDirs []string
}

// RunFacts derives what follows from a file of facts and checks the rules
// and the link counts. Diagnostics mean the rules could not run.
func RunFacts(_ context.Context, deps Dependencies, p RunFactsParams) (RunOutcome, []diag.Diagnostic, error) {
	dir, err := findPackage(deps, filepath.Dir(p.Path))
	if err != nil {
		return RunOutcome{}, nil, err
	}
	pr, _, res, ds, err := runFacts(deps, dir, p.Path, p.SearchDirs)
	if err != nil || len(ds) > 0 {
		return RunOutcome{}, ds, err
	}
	return RunOutcome{World: pr.loaded.World, Result: res}, nil, nil
}
