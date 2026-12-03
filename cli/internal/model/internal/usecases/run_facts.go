// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
)

func runFacts(ctx context.Context, deps definitions.Dependencies, args definitions.RunFactsArgs) (definitions.RunOutcome, []diag.Diagnostic, error) {
	pr, _, res, ds, err := runRulesOver(ctx, deps, args.Package, args.Facts)
	if err != nil || len(ds) > 0 {
		return definitions.RunOutcome{}, ds, err
	}
	return definitions.RunOutcome{World: pr.loaded.World, Result: res}, nil, nil
}
