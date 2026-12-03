// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/names"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/world"
)

// RelateKindsArgs names two kinds.
type RelateKindsArgs struct {
	// Package is the package to work on.
	Package definitions.Package
	Kind    string
	Other   string
}

// RelateKindsResult describes how one kind relates to another: whether it is
// the other kind and why, and the shortest chains of links that connect the
// two.
type RelateKindsResult struct {
	Kind        string
	Other       string
	Holds       bool
	Same        bool
	Because     []string
	Paths       [][]string
	Diagnostics []definitions.Diagnostic
}

// RelateKinds reports how one kind relates to another: whether it is that kind,
// and the shortest chains of links that connect the two.
func RelateKinds(deps definitions.Dependencies, ctx context.Context, args RelateKindsArgs) (RelateKindsResult, error) {
	pr, ds, err := setup.Prepare(deps, ctx, args.Package)
	if err != nil || len(ds) > 0 {
		return RelateKindsResult{Diagnostics: ds}, err
	}
	w := pr.Loaded.World
	a, err := names.Find(w, args.Kind, definitions.SortKind)
	if err != nil {
		return RelateKindsResult{}, err
	}
	b, err := names.Find(w, args.Other, definitions.SortKind)
	if err != nil {
		return RelateKindsResult{}, err
	}
	return RelateKindsResult{
		Kind: a.Q.Name, Other: b.Q.Name,
		Holds: world.IsA(w, a.Q, b.Q), Same: a.Q == b.Q,
		Because: isAReasons(w, a.Q, b.Q),
		Paths:   findPaths(pr.Loaded, a.Q, b.Q),
	}, nil
}

// listAllLinks returns the root package's links in the order its files define
// them, then the other packages' links.
func listAllLinks(l load.Loaded) []definitions.QName {
	out := names.ListDefinedOfSort(l, definitions.SortLink)
	var rest []definitions.QName
	for q := range l.World.Links {
		if !slices.Contains(out, q) {
			rest = append(rest, q)
		}
	}
	slices.SortFunc(rest, func(a, b definitions.QName) int { return strings.Compare(a.Pkg+"\x00"+a.Name, b.Pkg+"\x00"+b.Name) })
	return append(out, rest...)
}

// listSteps returns the links a thing of a kind can follow: in the link's
// direction, by its inverse name, or backward along a link that has no
// inverse name.
func listSteps(w definitions.World, links []definitions.QName, k definitions.QName) []step {
	var out []step
	for _, q := range links {
		l := w.Links[q]
		if world.IsA(w, k, l.From) {
			out = append(out, step{"—" + q.Name + "→", l.To})
		}
		if world.IsA(w, k, l.To) {
			if l.Inverse != "" {
				out = append(out, step{"—" + l.Inverse + "→", l.From})
			} else {
				out = append(out, step{"←" + q.Name + "—", l.From})
			}
		}
	}
	return out
}

// findPaths returns the shortest chains of links that connect one kind to
// another, each as its kinds and links in turn.
func findPaths(l load.Loaded, from, to definitions.QName) [][]string {
	w := l.World
	links := listAllLinks(l)
	reached := func(k definitions.QName) bool { return world.IsCompatible(w, k, to) }
	// Find the length of the shortest path, then each path of that length.
	var out [][]string
	frontier := [][]step{{{text: "", to: from}}}
	for depth := 0; depth < len(w.Kinds) && len(out) == 0; depth++ {
		var next [][]step
		for _, p := range frontier {
			last := p[len(p)-1].to
			for _, s := range listSteps(w, links, last) {
				if slices.ContainsFunc(p, func(o step) bool { return o.to == s.to }) {
					continue
				}
				np := append(slices.Clone(p), s)
				if reached(s.to) {
					text := []string{from.Name}
					for _, x := range np[1:] {
						text = append(text, x.text, x.to.Name)
					}
					out = append(out, text)
					continue
				}
				next = append(next, np)
			}
		}
		frontier = next
	}
	return out
}

// isAReasons returns the steps that make kind a also kind b, each a kind it
// extends or a union that lists it. It returns nil when a is not b.
func isAReasons(w definitions.World, a, b definitions.QName) []string {
	type node struct {
		q   definitions.QName
		why []string
	}
	queue := []node{{q: a}}
	seen := []definitions.QName{a}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if n.q == b {
			return n.why
		}
		var next []node
		if e := w.Kinds[n.q].Extends; e != nil {
			next = append(next, node{*e, append(slices.Clone(n.why), n.q.Name+" extends "+e.Name)})
		}
		for _, u := range world.ListUnions(w) {
			if slices.Contains(u.OneOf, n.q) {
				next = append(next, node{u.Q, append(slices.Clone(n.why), u.Q.Name+" lists "+n.q.Name)})
			}
		}
		for _, x := range next {
			if !slices.Contains(seen, x.q) {
				seen = append(seen, x.q)
				queue = append(queue, x)
			}
		}
	}
	return nil
}

// step is one link from one kind to another, as a path shows it.
type step struct {
	text string
	to   definitions.QName
}
