// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"fmt"
	"github.com/openfjord/of-lang/cli/internal/model/source"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/engine"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
)

// WhyFactParams names a fact: a thing and a kind, or a thing, a link and the
// thing at its other end. Facts is the file of facts to look in; with none, the files in examples/ that the rules accept.
type WhyFactParams struct {
	Thing      string
	LinkOrKind string
	Object     string
	Facts      source.Content
}

// WhyFact tells whether a fact holds, and why: where it is written, or which
// rule derived it from which facts.
func WhyFact(ctx context.Context, deps Dependencies, p WhyFactParams) (FactAnswer, []diag.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps)
	if err != nil || len(ds) > 0 {
		return FactAnswer{}, ds, err
	}
	g, rejected, ds, err := exampleFacts(pr, p.Facts)
	if err != nil || len(ds) > 0 {
		return FactAnswer{}, ds, err
	}
	w := pr.loaded.World
	name := p.LinkOrKind
	ref, ok := packageRef(w, name)
	if !ok {
		return FactAnswer{}, nil, fmt.Errorf("%s is not a link or a kind of the package", name)
	}
	var fact engine.Fact
	switch ref.Sort {
	case lang.SortLink:
		if p.Object == "" {
			return FactAnswer{}, nil, fmt.Errorf("%s is a link, so why needs the object too", name)
		}
		from, to := p.Thing, p.Object
		if ref.Inverted {
			from, to = to, from
		}
		fact = engine.LinkFact(from, ref.Q, to)
	case lang.SortKind:
		if p.Object != "" {
			return FactAnswer{}, nil, fmt.Errorf("%s is a kind, so why takes no object", name)
		}
		fact = engine.KindFact(p.Thing, ref.Q)
	default:
		return FactAnswer{}, nil, fmt.Errorf("%s is a %s; why takes a link or a kind", name, ref.Sort)
	}
	if !engine.HasNode(g, p.Thing) {
		return FactAnswer{}, nil, notFound(pr, p.Thing, p.Facts, rejected)
	}
	if !engine.Has(g, fact) {
		return FactAnswer{World: w, Fact: fact}, nil, nil
	}
	return FactAnswer{World: w, Fact: fact, Holds: true, Explanation: explanation(w, g, fact, nil)}, nil, nil
}

// explanation is why a fact holds, down to the stated facts. seen stops a
// fact that a cycle of rules derives from itself.
func explanation(w lang.World, g engine.Graph, f engine.Fact, seen []string) Explanation {
	k := engine.Key(f)
	r := g.Reasons[k]
	e := Explanation{Fact: f, Reason: r.Type}
	if engine.Stated(r) && r.Pos.File != "" {
		e.At = r.Pos
	}
	if r.Type == engine.ReasonDerivative {
		e.Derivative, e.Says, e.Bindings = r.Derivative.Name, w.Statements[r.Derivative].Says, r.Bindings
	}
	if slices.Contains(seen, k) {
		return e
	}
	seen = append(seen, k)
	for _, p := range r.Premises {
		e.Because = append(e.Because, explanation(w, g, p, seen))
	}
	return e
}
