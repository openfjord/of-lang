// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"fmt"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/engine"
)

func explainFact(ctx context.Context, deps definitions.Dependencies, args definitions.ExplainFactArgs) (definitions.FactAnswer, []definitions.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return definitions.FactAnswer{}, ds, err
	}
	g, rejected, ds, err := loadExampleFacts(pr, args.Facts)
	if err != nil || len(ds) > 0 {
		return definitions.FactAnswer{}, ds, err
	}
	w := pr.loaded.World
	name := args.LinkOrKind
	ref, ok := findPackageRef(w, name)
	if !ok {
		return definitions.FactAnswer{}, nil, fmt.Errorf("%s is not a link or a kind of the package", name)
	}
	var fact definitions.Fact
	switch ref.Sort {
	case definitions.SortLink:
		if args.Object == "" {
			return definitions.FactAnswer{}, nil, fmt.Errorf("%s is a link, so why needs the object too", name)
		}
		from, to := args.Thing, args.Object
		if ref.Inverted {
			from, to = to, from
		}
		fact = engine.MakeLinkFact(from, ref.Q, to)
	case definitions.SortKind:
		if args.Object != "" {
			return definitions.FactAnswer{}, nil, fmt.Errorf("%s is a kind, so why takes no object", name)
		}
		fact = engine.MakeKindFact(args.Thing, ref.Q)
	default:
		return definitions.FactAnswer{}, nil, fmt.Errorf("%s is a %s; why takes a link or a kind", name, ref.Sort)
	}
	if !engine.HasNode(g, args.Thing) {
		return definitions.FactAnswer{}, nil, reportNotFound(pr, args.Thing, args.Facts, rejected)
	}
	if !engine.Has(g, fact) {
		return definitions.FactAnswer{World: w, Fact: fact}, nil, nil
	}
	return definitions.FactAnswer{World: w, Fact: fact, Holds: true, Explanation: traceFact(w, g, fact, nil)}, nil, nil
}

// traceFact explains why a fact holds, down to the stated facts. seen
// stops the recursion at a fact that a cycle of rules derives from itself.
func traceFact(w definitions.World, g definitions.Graph, f definitions.Fact, seen []string) definitions.Explanation {
	k := engine.IdentifyFact(f)
	r := g.Reasons[k]
	e := definitions.Explanation{Fact: f, Reason: r.Type}
	if engine.IsStated(r) && r.Pos.File != "" {
		e.At = r.Pos
	}
	if r.Type == definitions.ReasonDerivative {
		e.Derivative, e.Says, e.Bindings = r.Derivative.Name, w.Statements[r.Derivative].Says, r.Bindings
	}
	if slices.Contains(seen, k) {
		return e
	}
	seen = append(seen, k)
	for _, p := range r.Premises {
		e.Because = append(e.Because, traceFact(w, g, p, seen))
	}
	return e
}
