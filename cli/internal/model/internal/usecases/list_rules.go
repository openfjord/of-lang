// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/lang"
)

func listRules(ctx context.Context, deps definitions.Dependencies, args definitions.ListRulesArgs) ([]definitions.RuleRow, []definitions.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return nil, ds, err
	}
	w := pr.loaded.World
	var out []definitions.RuleRow
	for _, q := range listDefinedOfSort(pr.loaded, definitions.SortRule) {
		if w.Statements[q].Type != definitions.RuleConstraint {
			continue
		}
		out = append(out, definitions.RuleRow{Type: definitions.RuleRowConstraint, Name: q.Name, Says: strings.TrimSpace(w.Statements[q].Says)})
	}
	kinds := listDefinedOfSort(pr.loaded, definitions.SortKind)
	for _, q := range kinds {
		for _, c := range w.Kinds[q].Links {
			out = append(out, definitions.RuleRow{Type: definitions.RuleRowCount, Name: q.Name + "." + c.Name, Kind: q.Name, Link: c.Name, Count: lang.CountText(c)})
		}
	}
	for _, q := range kinds {
		if f := w.Kinds[q].ID; f != nil {
			out = append(out, definitions.RuleRow{Type: definitions.RuleRowID, Name: q.Name + engine.IDSuffix, Kind: q.Name, ID: f.Text})
		}
	}
	return out, nil, nil
}
