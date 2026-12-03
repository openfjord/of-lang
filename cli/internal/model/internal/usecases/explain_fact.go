// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"fmt"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/names"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
)

// ExplainFactArgs names a fact: a thing and a kind, or a thing, a link and the
// thing at the link's other end. Facts is the file of facts to look in; with
// none, ExplainFact looks in the files in examples/ that the rules accept.
type ExplainFactArgs struct {
	// Package is the package to work on.
	Package    definitions.Package
	Thing      string
	LinkOrKind string
	Object     string
	Facts      definitions.Content
}

// ExplainFactResult reports whether a fact holds, and why.
type ExplainFactResult struct {
	World       definitions.World
	Fact        definitions.Fact
	Holds       bool
	Explanation definitions.Explanation
	Diagnostics []definitions.Diagnostic
}

// ExplainFact reports whether a fact holds and why: where it is written, or
// which rule derived it and from which facts.
func ExplainFact(deps definitions.Dependencies, ctx context.Context, args ExplainFactArgs) (ExplainFactResult, error) {
	pr, ds, err := setup.Prepare(deps, ctx, args.Package)
	if err != nil || len(ds) > 0 {
		return ExplainFactResult{Diagnostics: ds}, err
	}
	g, rejected, ds, err := setup.LoadExampleFacts(pr, args.Facts)
	if err != nil || len(ds) > 0 {
		return ExplainFactResult{Diagnostics: ds}, err
	}
	w := pr.Loaded.World
	name := args.LinkOrKind
	ref, ok := names.FindPackageRef(w, name)
	if !ok {
		return ExplainFactResult{}, fmt.Errorf("%s is not a link or a kind of the package", name)
	}
	var fact definitions.Fact
	switch ref.Sort {
	case definitions.SortLink:
		if args.Object == "" {
			return ExplainFactResult{}, fmt.Errorf("%s is a link, so why needs the object too", name)
		}
		from, to := args.Thing, args.Object
		if ref.Inverted {
			from, to = to, from
		}
		fact = engine.MakeLinkFact(from, ref.Q, to)
	case definitions.SortKind:
		if args.Object != "" {
			return ExplainFactResult{}, fmt.Errorf("%s is a kind, so why takes no object", name)
		}
		fact = engine.MakeKindFact(args.Thing, ref.Q)
	default:
		return ExplainFactResult{}, fmt.Errorf("%s is a %s; why takes a link or a kind", name, ref.Sort)
	}
	if !engine.HasNode(g, args.Thing) {
		return ExplainFactResult{}, setup.ReportNotFound(pr, args.Thing, args.Facts, rejected)
	}
	if !engine.Has(g, fact) {
		return ExplainFactResult{World: w, Fact: fact}, nil
	}
	return ExplainFactResult{World: w, Fact: fact, Holds: true, Explanation: traceFact(w, g, fact, nil)}, nil
}

// traceFact explains why a fact holds, down to the stated facts. seen
// stops the recursion at a fact that a cycle of rules derives from itself.
func traceFact(w definitions.World, g definitions.Graph, f definitions.Fact, seen []string) definitions.Explanation {
	k := f.Identify()
	r := g.Reasons[k]
	e := definitions.Explanation{Fact: f, Reason: r.Type}
	if r.IsStated() && r.Pos.File != "" {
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
