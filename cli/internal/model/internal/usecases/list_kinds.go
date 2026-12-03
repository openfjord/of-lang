// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

func listKinds(ctx context.Context, deps definitions.Dependencies, args definitions.ListKindsArgs) ([]definitions.KindSummary, []definitions.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return nil, ds, err
	}
	w := pr.loaded.World
	var out []definitions.KindSummary
	for _, q := range listDefinedOfSort(pr.loaded, definitions.SortKind) {
		out = append(out, definitions.KindSummary{Name: q.Name, Definition: w.Kinds[q].Definition})
	}
	return out, nil, nil
}
