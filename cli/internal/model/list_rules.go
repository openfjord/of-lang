// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/engine"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
)

// ListRules returns each constraint rule of the package, then each link
// count of its kinds, then the id of each kind that states one.
func ListRules(_ context.Context, deps Dependencies, p HereParams) ([]RuleRow, []diag.Diagnostic, error) {
	pr, ds, err := prepareHere(deps, p.SearchDirs)
	if err != nil || len(ds) > 0 {
		return nil, ds, err
	}
	w := pr.loaded.World
	var out []RuleRow
	for _, q := range definedOf(pr.loaded, lang.SortRule) {
		if w.Statements[q].Type != lang.RuleConstraint {
			continue
		}
		out = append(out, RuleRow{Type: RuleConstraint, Name: q.Name, Says: strings.TrimSpace(w.Statements[q].Says)})
	}
	kinds := definedOf(pr.loaded, lang.SortKind)
	for _, q := range kinds {
		for _, c := range w.Kinds[q].Links {
			out = append(out, RuleRow{Type: RuleCount, Name: q.Name + "." + c.Name, Kind: q.Name, Link: c.Name, Count: c.Text()})
		}
	}
	for _, q := range kinds {
		if f := w.Kinds[q].ID; f != nil {
			out = append(out, RuleRow{Type: RuleID, Name: q.Name + engine.IDSuffix, Kind: q.Name, ID: f.Text})
		}
	}
	return out, nil, nil
}
