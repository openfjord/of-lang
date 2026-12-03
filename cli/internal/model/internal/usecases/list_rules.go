// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
)

func listRules(ctx context.Context, deps definitions.Dependencies, args definitions.ListRulesArgs) ([]definitions.RuleRow, []diag.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return nil, ds, err
	}
	w := pr.loaded.World
	var out []definitions.RuleRow
	for _, q := range definedOf(pr.loaded, lang.SortRule) {
		if w.Statements[q].Type != lang.RuleConstraint {
			continue
		}
		out = append(out, definitions.RuleRow{Type: definitions.RuleRowConstraint, Name: q.Name, Says: strings.TrimSpace(w.Statements[q].Says)})
	}
	kinds := definedOf(pr.loaded, lang.SortKind)
	for _, q := range kinds {
		for _, c := range w.Kinds[q].Links {
			out = append(out, definitions.RuleRow{Type: definitions.RuleRowCount, Name: q.Name + "." + c.Name, Kind: q.Name, Link: c.Name, Count: c.Text()})
		}
	}
	for _, q := range kinds {
		if f := w.Kinds[q].ID; f != nil {
			out = append(out, definitions.RuleRow{Type: definitions.RuleRowID, Name: q.Name + engine.IDSuffix, Kind: q.Name, ID: f.Text})
		}
	}
	return out, nil, nil
}
