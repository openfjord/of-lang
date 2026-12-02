// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"github.com/openfjord/of-lang/cli/internal/model/source"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/engine"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/value"
)

// ShowThingParams names a thing, and the file of facts to look in; with no
// file, the files in examples/ that the rules accept.
type ShowThingParams struct {
	Thing string
	Facts source.Content
}

// ShowThing returns the facts about one thing: its kinds, its fields, and
// its links in both directions, each in the order the run added it.
func ShowThing(ctx context.Context, deps Dependencies, p ShowThingParams) (ThingFacts, []diag.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps)
	if err != nil || len(ds) > 0 {
		return ThingFacts{}, ds, err
	}
	g, rejected, ds, err := exampleFacts(pr, p.Facts)
	if err != nil || len(ds) > 0 {
		return ThingFacts{}, ds, err
	}
	id := p.Thing
	if !engine.HasNode(g, id) {
		return ThingFacts{}, nil, notFound(pr, id, p.Facts, rejected)
	}
	w := pr.loaded.World
	t := ThingFacts{World: w, ID: id}
	for _, f := range g.Order {
		reason := g.Reasons[engine.Key(f)].Type
		switch {
		case f.Type == engine.FactKind && f.Node == id:
			t.Kinds = append(t.Kinds, FactLine{f, id + " is a " + f.Kind.Name, reason})
		case f.Type == engine.FactField && f.Node == id:
			t.Fields = append(t.Fields, FactLine{f, f.Field + ": " + value.Format(g.Fields[id][f.Field]), reason})
		case f.Type == engine.FactLink && f.Edge.From == id:
			t.Links = append(t.Links, FactLine{f, engine.Sentence(w, f), reason})
		case f.Type == engine.FactLink && f.Edge.To == id:
			t.Links = append(t.Links, FactLine{f, inverseSentence(w, f), reason})
		}
	}
	return t, nil, nil
}

// inverseSentence reads a link from the side of the thing at its end: with
// the inverse name when the link has one, or else its reads sentence.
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
