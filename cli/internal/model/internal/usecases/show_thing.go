// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/value"
)

func showThing(ctx context.Context, deps definitions.Dependencies, args definitions.ShowThingArgs) (definitions.ThingFacts, []diag.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return definitions.ThingFacts{}, ds, err
	}
	g, rejected, ds, err := exampleFacts(pr, args.Facts)
	if err != nil || len(ds) > 0 {
		return definitions.ThingFacts{}, ds, err
	}
	id := args.Thing
	if !engine.HasNode(g, id) {
		return definitions.ThingFacts{}, nil, notFound(pr, id, args.Facts, rejected)
	}
	w := pr.loaded.World
	t := definitions.ThingFacts{World: w, ID: id}
	for _, f := range g.Order {
		reason := g.Reasons[engine.Key(f)].Type
		switch {
		case f.Type == engine.FactKind && f.Node == id:
			t.Kinds = append(t.Kinds, definitions.FactLine{Fact: f, Text: id + " is a " + f.Kind.Name, Reason: reason})
		case f.Type == engine.FactField && f.Node == id:
			t.Fields = append(t.Fields, definitions.FactLine{Fact: f, Text: f.Field + ": " + value.Format(g.Fields[id][f.Field]), Reason: reason})
		case f.Type == engine.FactLink && f.Edge.From == id:
			t.Links = append(t.Links, definitions.FactLine{Fact: f, Text: engine.Sentence(w, f), Reason: reason})
		case f.Type == engine.FactLink && f.Edge.To == id:
			t.Links = append(t.Links, definitions.FactLine{Fact: f, Text: inverseSentence(w, f), Reason: reason})
		}
	}
	return t, nil, nil
}

// inverseSentence reads a link from the side of the thing it points to: by
// the link's inverse name if it has one, or else by its reads sentence.
func inverseSentence(w lang.World, f engine.Fact) string {
	link := w.Links[f.Edge.Link]
	if link.Inverse == "" {
		return engine.Sentence(w, f)
	}
	return f.Edge.To + " " + words(link.Inverse) + " " + f.Edge.From
}

// words splits a lowerCamelCase name into lowercase words: hasLoan is
// "has loan".
func words(name string) string {
	var b strings.Builder
	for i, c := range name {
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				b.WriteByte(' ')
			}
			c += 'a' - 'A'
		}
		b.WriteRune(c)
	}
	return b.String()
}
