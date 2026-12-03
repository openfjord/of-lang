// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/names"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
)

// ListRulesArgs gives the package whose rules to list.
type ListRulesArgs struct {
	// Package is the package to work on.
	Package definitions.Package
}

// ListRulesResult holds the package's constraint rules, then the link counts
// of its kinds, then the id of each kind that declares one.
type ListRulesResult struct {
	Rules       []definitions.RuleRow
	Diagnostics []definitions.Diagnostic
}

// ListRules returns the package's constraint rules, then the link counts of its
// kinds, then the id of each kind that declares one.
func ListRules(ctx context.Context, deps definitions.Dependencies, args ListRulesArgs) (ListRulesResult, error) {
	pr, ds, err := setup.Prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return ListRulesResult{Diagnostics: ds}, err
	}
	w := pr.Loaded.World
	var out []definitions.RuleRow
	for _, q := range names.ListDefinedOfSort(pr.Loaded, definitions.SortRule) {
		if w.Statements[q].Type != definitions.RuleConstraint {
			continue
		}
		out = append(out, definitions.RuleRow{Type: definitions.RuleRowConstraint, Name: q.Name, Says: strings.TrimSpace(w.Statements[q].Says)})
	}
	kinds := names.ListDefinedOfSort(pr.Loaded, definitions.SortKind)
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
	return ListRulesResult{Rules: out}, nil
}
