// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
)

// RunFactsArgs gives a file of facts to run in the package.
type RunFactsArgs struct {
	// Package is the package to work on.
	Package definitions.Package
	Facts   definitions.Content
}

// RunFactsResult is a file of facts after the rules have run over it.
type RunFactsResult struct {
	World       definitions.World
	Result      definitions.Result
	Diagnostics []definitions.Diagnostic
}

// RunFacts derives everything that follows from a file of facts, then checks
// the rules and the link counts. Diagnostics mean the rules could not run.
func RunFacts(ctx context.Context, deps definitions.Dependencies, args RunFactsArgs) (RunFactsResult, error) {
	pr, _, res, ds, err := setup.RunRules(ctx, deps, args.Package, args.Facts)
	if err != nil || len(ds) > 0 {
		return RunFactsResult{Diagnostics: ds}, err
	}
	return RunFactsResult{World: pr.Loaded.World, Result: res}, nil
}
