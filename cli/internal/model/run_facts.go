// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/source"
)

// RunFactsParams gives a file of facts to run in the package.
type RunFactsParams struct {
	Facts source.Content
}

// RunFacts derives what follows from a file of facts and checks the rules
// and the link counts. Diagnostics mean the rules could not run.
func RunFacts(ctx context.Context, deps Dependencies, p RunFactsParams) (RunOutcome, []diag.Diagnostic, error) {
	pr, _, res, ds, err := runFacts(ctx, deps, p.Facts)
	if err != nil || len(ds) > 0 {
		return RunOutcome{}, ds, err
	}
	return RunOutcome{World: pr.loaded.World, Result: res}, nil, nil
}
