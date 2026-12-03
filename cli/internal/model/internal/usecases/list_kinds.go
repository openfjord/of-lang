// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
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
	pr, ds, err := prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return ListKindsResult{Diagnostics: ds}, err
	}
	w := pr.loaded.World
	var out []definitions.KindSummary
	for _, q := range listDefinedOfSort(pr.loaded, definitions.SortKind) {
		out = append(out, definitions.KindSummary{Name: q.Name, Definition: w.Kinds[q].Definition})
	}
	return ListKindsResult{Kinds: out}, nil
}
