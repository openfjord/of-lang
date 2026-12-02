// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/load"
	"github.com/openfjord/of-lang/cli/internal/model/world"
)

// RelateKindsParams names two kinds.
type RelateKindsParams struct {
	Kind       string
	Other      string
	SearchDirs []string
}

// RelateKinds tells how one kind relates to another: whether it is the
// other kind, and the shortest chains of links that connect it to the other.
func RelateKinds(_ context.Context, deps Dependencies, p RelateKindsParams) (Relation, []diag.Diagnostic, error) {
	pr, ds, err := prepareHere(deps, p.SearchDirs)
	if err != nil || len(ds) > 0 {
		return Relation{}, ds, err
	}
	w := pr.loaded.World
	a, err := find(w, p.Kind, lang.SortKind)
	if err != nil {
		return Relation{}, nil, err
	}
	b, err := find(w, p.Other, lang.SortKind)
	if err != nil {
		return Relation{}, nil, err
	}
	return Relation{
		Kind: a.Q.Name, Other: b.Q.Name,
		Holds: world.IsA(w, a.Q, b.Q), Same: a.Q == b.Q,
		Because: isAReasons(w, a.Q, b.Q),
		Paths:   paths(pr.loaded, a.Q, b.Q),
	}, nil, nil
}

// step is one link from one kind to another, as a path shows it.
type step struct {
	text string
	to   lang.QName
}

// allLinks returns the links of the root package in the order of its files,
// then those of the other packages.
func allLinks(l load.Loaded) []lang.QName {
	out := definedOf(l, lang.SortLink)
	var rest []lang.QName
	for q := range l.World.Links {
		if !slices.Contains(out, q) {
			rest = append(rest, q)
		}
	}
	slices.SortFunc(rest, func(a, b lang.QName) int { return strings.Compare(a.Pkg+"\x00"+a.Name, b.Pkg+"\x00"+b.Name) })
	return append(out, rest...)
}

// steps returns the links that a thing of a kind can have: in the direction
// of the link, by its inverse name, or back against a link that has no
// inverse name.
func steps(w lang.World, links []lang.QName, k lang.QName) []step {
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

// paths returns the shortest chains of links that connect one kind to
// another, each as the kinds and the links in turn.
func paths(l load.Loaded, from, to lang.QName) [][]string {
	w := l.World
	links := allLinks(l)
	reached := func(k lang.QName) bool { return world.Compatible(w, k, to) }
	// Find the length of the shortest path, then each path of that length.
	var out [][]string
	frontier := [][]step{{{text: "", to: from}}}
	for depth := 0; depth < len(w.Kinds) && len(out) == 0; depth++ {
		var next [][]step
		for _, p := range frontier {
			last := p[len(p)-1].to
			for _, s := range steps(w, links, last) {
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

// isAReasons returns the steps that make a kind another kind: a kind that it
// extends, or a union that lists it. It is nil when the kind is not the
// other kind.
func isAReasons(w lang.World, a, b lang.QName) []string {
	type node struct {
		q   lang.QName
		why []string
	}
	queue := []node{{q: a}}
	seen := []lang.QName{a}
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
		for _, u := range world.Unions(w) {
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
