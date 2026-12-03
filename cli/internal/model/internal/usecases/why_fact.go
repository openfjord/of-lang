// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"fmt"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
)

func whyFact(ctx context.Context, deps definitions.Dependencies, args definitions.WhyFactArgs) (definitions.FactAnswer, []diag.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return definitions.FactAnswer{}, ds, err
	}
	g, rejected, ds, err := exampleFacts(pr, args.Facts)
	if err != nil || len(ds) > 0 {
		return definitions.FactAnswer{}, ds, err
	}
	w := pr.loaded.World
	name := args.LinkOrKind
	ref, ok := packageRef(w, name)
	if !ok {
		return definitions.FactAnswer{}, nil, fmt.Errorf("%s is not a link or a kind of the package", name)
	}
	var fact engine.Fact
	switch ref.Sort {
	case lang.SortLink:
		if args.Object == "" {
			return definitions.FactAnswer{}, nil, fmt.Errorf("%s is a link, so why needs the object too", name)
		}
		from, to := args.Thing, args.Object
		if ref.Inverted {
			from, to = to, from
		}
		fact = engine.LinkFact(from, ref.Q, to)
	case lang.SortKind:
		if args.Object != "" {
			return definitions.FactAnswer{}, nil, fmt.Errorf("%s is a kind, so why takes no object", name)
		}
		fact = engine.KindFact(args.Thing, ref.Q)
	default:
		return definitions.FactAnswer{}, nil, fmt.Errorf("%s is a %s; why takes a link or a kind", name, ref.Sort)
	}
	if !engine.HasNode(g, args.Thing) {
		return definitions.FactAnswer{}, nil, notFound(pr, args.Thing, args.Facts, rejected)
	}
	if !engine.Has(g, fact) {
		return definitions.FactAnswer{World: w, Fact: fact}, nil, nil
	}
	return definitions.FactAnswer{World: w, Fact: fact, Holds: true, Explanation: explanation(w, g, fact, nil)}, nil, nil
}

// explanation explains why a fact holds, down to the stated facts. seen
// stops the recursion at a fact that a cycle of rules derives from itself.
func explanation(w lang.World, g engine.Graph, f engine.Fact, seen []string) definitions.Explanation {
	k := engine.Key(f)
	r := g.Reasons[k]
	e := definitions.Explanation{Fact: f, Reason: r.Type}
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
