// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/names"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
)

// BuildKindTreeArgs gives the package whose kinds to show.
type BuildKindTreeArgs struct {
	// Package is the package to work on.
	Package definitions.Package
}

// BuildKindTreeResult shows how the package's kinds extend one another, along
// with its unions.
type BuildKindTreeResult struct {
	Roots       []definitions.KindNode
	Unions      []definitions.Union
	Diagnostics []definitions.Diagnostic
}

// BuildKindTree returns how the package's kinds extend one another, and which
// kinds each union lists.
func BuildKindTree(ctx context.Context, deps definitions.Dependencies, args BuildKindTreeArgs) (BuildKindTreeResult, error) {
	pr, ds, err := setup.Prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return BuildKindTreeResult{Diagnostics: ds}, err
	}
	w := pr.Loaded.World
	kinds := names.ListDefinedOfSort(pr.Loaded, definitions.SortKind)
	var node func(q definitions.QName) definitions.KindNode
	node = func(q definitions.QName) definitions.KindNode {
		n := definitions.KindNode{Name: q.Name}
		for _, c := range kinds {
			if e := w.Kinds[c].Extends; e != nil && *e == q {
				n.ExtendedBy = append(n.ExtendedBy, node(c))
			}
		}
		return n
	}
	var tree BuildKindTreeResult
	for _, q := range findTreeRoots(w, kinds) {
		tree.Roots = append(tree.Roots, node(q))
	}
	for _, q := range kinds {
		if oneOf := w.Kinds[q].OneOf; len(oneOf) > 0 {
			u := definitions.Union{Name: q.Name}
			for _, l := range oneOf {
				u.OneOf = append(u.OneOf, l.Name)
			}
			tree.Unions = append(tree.Unions, u)
		}
	}
	return tree, nil
}

// findTreeRoots returns the kinds at the top of the tree: every kind that is
// not a union and extends no kind in the package, in the order the files define
// them. The kinds a union lists are kept together, after the first of them.
func findTreeRoots(w definitions.World, kinds []definitions.QName) []definitions.QName {
	var roots []definitions.QName
	for _, q := range kinds {
		k := w.Kinds[q]
		if len(k.OneOf) == 0 && (k.Extends == nil || !slices.Contains(kinds, *k.Extends)) {
			roots = append(roots, q)
		}
	}
	for _, q := range kinds {
		anchor := -1
		for _, l := range w.Kinds[q].OneOf {
			i := slices.Index(roots, l)
			switch {
			case i < 0:
				continue
			case anchor >= 0 && i != anchor+1:
				roots = slices.Delete(roots, i, i+1)
				if i < anchor {
					anchor--
				}
				roots = slices.Insert(roots, anchor+1, l)
				i = anchor + 1
			}
			anchor = i
		}
	}
	return roots
}
