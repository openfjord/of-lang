// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
)

// ListKinds returns each kind of the package, in the order of its files.
func ListKinds(ctx context.Context, deps Dependencies) ([]KindSummary, []diag.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps)
	if err != nil || len(ds) > 0 {
		return nil, ds, err
	}
	w := pr.loaded.World
	var out []KindSummary
	for _, q := range definedOf(pr.loaded, lang.SortKind) {
		out = append(out, KindSummary{Name: q.Name, Definition: w.Kinds[q].Definition})
	}
	return out, nil, nil
}
