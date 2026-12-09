// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/facts"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
)

// CompareFactsArgs gives the two files of facts to run in the package.
type CompareFactsArgs struct {
	// Package is the package to work on.
	Package definitions.Package
	Before  definitions.Content
	After   definitions.Content
}

// CompareFactsResult describes what changes from one file of facts to another.
type CompareFactsResult struct {
	Stated      definitions.Change
	Derived     definitions.Change
	Rejected    definitions.Change
	Diagnostics []definitions.Diagnostic
}

// CompareFacts runs the rules over two files of facts and reports what changes
// from the first to the second: what is stated, what is derived, and what is
// rejected.
func CompareFacts(deps definitions.Dependencies, ctx context.Context, args CompareFactsArgs) (CompareFactsResult, error) {
	pr, fa, a, ds, err := setup.RunRules(deps, ctx, args.Package, args.Before)
	if err != nil {
		return CompareFactsResult{}, err
	}
	// A comparison does not show problems alongside the changes, so an
	// unused import in either file stops it, like any other problem.
	if len(ds) == 0 {
		ds = fa.Unused
	}
	if len(ds) > 0 {
		return CompareFactsResult{Diagnostics: ds}, nil
	}
	f, ds := facts.Parse(pr.Loaded, args.After)
	if diag.HasErrors(ds) {
		return CompareFactsResult{Diagnostics: diag.Sort(ds)}, nil
	}
	b := engine.Run(pr.Loaded.World, pr.Strata, f.Graph)
	w := pr.Loaded.World
	return CompareFactsResult{
		Stated:   diffFacts(w, a, b, true),
		Derived:  diffFacts(w, a, b, false),
		Rejected: diffRejections(a, b),
	}, nil
}

// diffFacts reports which stated facts, or which derived facts, b adds and
// removes compared with a.
func diffFacts(w definitions.World, a, b definitions.Result, stated bool) definitions.Change {
	pick := func(res definitions.Result) map[string]string {
		out := map[string]string{}
		for _, f := range res.Graph.Order {
			k := f.Identify()
			if res.Graph.Reasons[k].IsStated() == stated {
				// A field fact's key names the field but not its value, so
				// the value is added: a changed value then counts as one
				// removal and one addition.
				out[k+"\x00"+f.Value.String()] = engine.DescribeFact(w, f)
			}
		}
		return out
	}
	return diffTexts(pick(a), pick(b))
}

// diffRejections reports which rejections b adds and removes compared with
// a.
func diffRejections(a, b definitions.Result) definitions.Change {
	vs := func(res definitions.Result) map[string]string {
		out := map[string]string{}
		for _, v := range res.Violations {
			out[v.Constraint.Name+"\x00"+engine.FormatBindings(v.Bindings)] = v.Constraint.Name + ": " + v.Message
		}
		return out
	}
	return diffTexts(vs(a), vs(b))
}

// diffTexts returns the texts whose keys appear only in after, as added, and
// those whose keys appear only in before, as removed, each list sorted.
func diffTexts(before, after map[string]string) definitions.Change {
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
