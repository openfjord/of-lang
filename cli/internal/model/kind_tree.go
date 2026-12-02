// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
)

// KindTreeOf tells how the kinds of the package extend each other, and the
// kinds that each union lists.
func KindTreeOf(_ context.Context, deps Dependencies, p HereParams) (KindTree, []diag.Diagnostic, error) {
	pr, ds, err := prepareHere(deps, p.SearchDirs)
	if err != nil || len(ds) > 0 {
		return KindTree{}, ds, err
	}
	w := pr.loaded.World
	kinds := definedOf(pr.loaded, lang.SortKind)
	var node func(q lang.QName) KindNode
	node = func(q lang.QName) KindNode {
		n := KindNode{Name: q.Name}
		for _, c := range kinds {
			if e := w.Kinds[c].Extends; e != nil && *e == q {
				n.ExtendedBy = append(n.ExtendedBy, node(c))
			}
		}
		return n
	}
	var tree KindTree
	for _, q := range treeRoots(w, kinds) {
		tree.Roots = append(tree.Roots, node(q))
	}
	for _, q := range kinds {
		if oneOf := w.Kinds[q].OneOf; len(oneOf) > 0 {
			u := Union{Name: q.Name}
			for _, l := range oneOf {
				u.OneOf = append(u.OneOf, l.Name)
			}
			tree.Unions = append(tree.Unions, u)
		}
	}
	return tree, nil, nil
}

// treeRoots returns the kinds at the top of the tree: each kind that is not
// a union and extends no kind of the package, in the order of the files.
// The kinds that a union lists stay together, after the first of them.
func treeRoots(w lang.World, kinds []lang.QName) []lang.QName {
	var roots []lang.QName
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
