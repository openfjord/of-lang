// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/engine"
	"github.com/openfjord/of-lang/cli/internal/model/facts"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/source"
	"github.com/openfjord/of-lang/cli/internal/model/value"
)

// CompareFactsParams gives two files of facts to run in the package.
type CompareFactsParams struct {
	Before source.Content
	After  source.Content
}

// CompareFacts runs two files of facts and tells what changes from the first
// to the second: what is stated, what is derived and what is rejected.
func CompareFacts(ctx context.Context, deps Dependencies, p CompareFactsParams) (Comparison, []diag.Diagnostic, error) {
	pr, fa, a, ds, err := runFacts(ctx, deps, p.Before)
	if err != nil {
		return Comparison{}, nil, err
	}
	// A comparison shows no problems next to the changes, so an unused
	// import in either file stops it, as any other problem does.
	if len(ds) == 0 {
		ds = fa.Unused
	}
	if len(ds) > 0 {
		return Comparison{}, ds, nil
	}
	f, ds := facts.Parse(pr.loaded, p.After)
	if len(ds) > 0 {
		return Comparison{}, diag.Sorted(ds), nil
	}
	b := engine.Run(pr.loaded.World, pr.strata, f.Graph)
	w := pr.loaded.World
	return Comparison{
		Stated:   factChange(w, a, b, true),
		Derived:  factChange(w, a, b, false),
		Rejected: rejectedChange(a, b),
	}, nil, nil
}

// factChange tells which stated facts, or which derived facts, b adds and
// removes against a.
func factChange(w lang.World, a, b engine.Result, stated bool) Change {
	pick := func(res engine.Result) map[string]string {
		out := map[string]string{}
		for _, f := range res.Graph.Order {
			k := engine.Key(f)
			if engine.Stated(res.Graph.Reasons[k]) == stated {
				// A field's key names the field, not its value; a changed
				// value is a removal and an addition.
				out[k+"\x00"+value.Format(f.Value)] = engine.Sentence(w, f)
			}
		}
		return out
	}
	return changeOf(pick(a), pick(b))
}

// rejectedChange tells which rejections b adds and removes against a.
func rejectedChange(a, b engine.Result) Change {
	vs := func(res engine.Result) map[string]string {
		out := map[string]string{}
		for _, v := range res.Violations {
			out[v.Constraint.Name+"\x00"+engine.BindingsText(v.Bindings)] = v.Constraint.Name + ": " + v.Message
		}
		return out
	}
	return changeOf(vs(a), vs(b))
}

// changeOf tells the texts whose keys only after has, and those only before
// has, each sorted.
func changeOf(before, after map[string]string) Change {
	c := Change{Added: []string{}, Removed: []string{}}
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
