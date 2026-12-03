// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/names"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
)

// ListKindsArgs gives the package whose kinds to list.
type ListKindsArgs struct {
	// Package is the package to work on.
	Package definitions.Package
}

// ListKindsResult holds every kind in the package, in the order its files
// define them.
type ListKindsResult struct {
	Kinds       []definitions.KindSummary
	Diagnostics []definitions.Diagnostic
}

// ListKinds returns every kind in the package, in the order its files define
// them.
func ListKinds(ctx context.Context, deps definitions.Dependencies, args ListKindsArgs) (ListKindsResult, error) {
	pr, ds, err := setup.Prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return ListKindsResult{Diagnostics: ds}, err
	}
	w := pr.Loaded.World
	var out []definitions.KindSummary
	for _, q := range names.ListDefinedOfSort(pr.Loaded, definitions.SortKind) {
		out = append(out, definitions.KindSummary{Name: q.Name, Definition: w.Kinds[q].Definition})
	}
	return ListKindsResult{Kinds: out}, nil
}
