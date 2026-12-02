// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
)

// HereParams are for a use case on the package of the working folder that
// takes nothing else.
type HereParams struct {
	SearchDirs []string
}

// ListKinds returns each kind of the package, in the order of its files.
func ListKinds(_ context.Context, deps Dependencies, p HereParams) ([]KindSummary, []diag.Diagnostic, error) {
	pr, ds, err := prepareHere(deps, p.SearchDirs)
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
