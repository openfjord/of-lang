// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/facts"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/value"
)

func compareFacts(ctx context.Context, deps definitions.Dependencies, args definitions.CompareFactsArgs) (definitions.Comparison, []definitions.Diagnostic, error) {
	pr, fa, a, ds, err := runRulesOver(ctx, deps, args.Package, args.Before)
	if err != nil {
		return definitions.Comparison{}, nil, err
	}
	// A comparison does not show problems alongside the changes, so an
	// unused import in either file stops it, like any other problem.
	if len(ds) == 0 {
		ds = fa.Unused
	}
	if len(ds) > 0 {
		return definitions.Comparison{}, ds, nil
	}
	f, ds := facts.Parse(pr.loaded, args.After)
	if len(ds) > 0 {
		return definitions.Comparison{}, diag.Sorted(ds), nil
	}
	b := engine.Run(pr.loaded.World, pr.strata, f.Graph)
	w := pr.loaded.World
	return definitions.Comparison{
		Stated:   factChange(w, a, b, true),
		Derived:  factChange(w, a, b, false),
		Rejected: rejectedChange(a, b),
	}, nil, nil
}

// factChange reports which stated facts, or which derived facts, b adds and
// removes compared with a.
func factChange(w definitions.World, a, b definitions.Result, stated bool) definitions.Change {
	pick := func(res definitions.Result) map[string]string {
		out := map[string]string{}
		for _, f := range res.Graph.Order {
			k := engine.Key(f)
			if engine.Stated(res.Graph.Reasons[k]) == stated {
				// A field fact's key names the field but not its value, so
				// the value is added: a changed value then counts as one
				// removal and one addition.
				out[k+"\x00"+value.Format(f.Value)] = engine.Sentence(w, f)
			}
		}
		return out
	}
	return changeOf(pick(a), pick(b))
}

// rejectedChange reports which rejections b adds and removes compared with
// a.
func rejectedChange(a, b definitions.Result) definitions.Change {
	vs := func(res definitions.Result) map[string]string {
		out := map[string]string{}
		for _, v := range res.Violations {
			out[v.Constraint.Name+"\x00"+engine.BindingsText(v.Bindings)] = v.Constraint.Name + ": " + v.Message
		}
		return out
	}
	return changeOf(vs(a), vs(b))
}

// changeOf returns the texts whose keys appear only in after, as added, and
// those whose keys appear only in before, as removed, each list sorted.
func changeOf(before, after map[string]string) definitions.Change {
	c := definitions.Change{Added: []string{}, Removed: []string{}}
	for k, s := range after {
		if _, ok := before[k]; !ok {
			c.Added = append(c.Added, s)
		}
	}
	for k, s := range before {
		if _, ok := after[k]; !ok {
			c.Removed = append(c.Removed, s)
		}
	}
	slices.Sort(c.Added)
	slices.Sort(c.Removed)
	return c
}
