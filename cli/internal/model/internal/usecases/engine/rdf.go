// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"context"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"

	rdf "github.com/tggo/goRDFlib"
	"github.com/tggo/goRDFlib/sparql"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

// The engine matches patterns with SPARQL over an RDF copy of the graph.
// Things, kinds and links become IRIs under these prefixes. Field values
// stay out of the copy: conditions on them run in Go, so their meaning has
// one implementation.
const (
	nodePrefix = "urn:of:node:"
	kindPrefix = "urn:of:kind:"
	linkPrefix = "urn:of:link:"
	rdfType    = "http://www.w3.org/1999/02/22-rdf-syntax-ns#type"
	subClassOf = "http://www.w3.org/2000/01/rdf-schema#subClassOf"
)

// nonWord matches what a SPARQL variable name cannot hold.
var nonWord = regexp.MustCompile(`[^A-Za-z0-9_]`)

// makeNodeIRI returns the IRI of a thing.
func makeNodeIRI(id string) string {
	return nodePrefix + url.PathEscape(id)
}

// makeKindIRI returns the IRI of a kind.
func makeKindIRI(q definitions.QName) string {
	return kindPrefix + url.PathEscape(q.Pkg) + ":" + url.PathEscape(q.Name)
}

// makeLinkIRI returns the IRI of a link.
func makeLinkIRI(q definitions.QName) string {
	return linkPrefix + url.PathEscape(q.Pkg) + ":" + url.PathEscape(q.Name)
}

// readNodeID returns the id of the thing an IRI names.
func readNodeID(iri string) (string, error) {
	rest, ok := strings.CutPrefix(iri, nodePrefix)
	if !ok {
		return "", fmt.Errorf("%s is not the IRI of a thing", iri)
	}
	return url.PathUnescape(rest)
}

// buildRDF copies the graph's kinds and links into an RDF graph. Each kind
// is a subclass of the kind it extends and of each union that lists it, so
// rdf:type/rdfs:subClassOf* reaches exactly the kinds world.IsA reaches.
func buildRDF(w definitions.World, g definitions.Graph) (*rdf.Graph, error) {
	ctx := context.Background()
	rg := rdf.NewGraph()
	typ := rdf.NewURIRefUnsafe(rdfType)
	sub := rdf.NewURIRefUnsafe(subClassOf)
	var triples [][3]string
	for q, k := range w.Kinds {
		if k.Extends != nil {
			triples = append(triples, [3]string{makeKindIRI(q), subClassOf, makeKindIRI(*k.Extends)})
		}
		for _, listed := range k.OneOf {
			triples = append(triples, [3]string{makeKindIRI(listed), subClassOf, makeKindIRI(q)})
		}
	}
	for id, kinds := range g.Kinds {
		for _, k := range kinds {
			triples = append(triples, [3]string{makeNodeIRI(id), rdfType, makeKindIRI(k)})
		}
	}
	for e := range g.Edges {
		triples = append(triples, [3]string{makeNodeIRI(e.From), makeLinkIRI(e.Link), makeNodeIRI(e.To)})
	}
	for _, t := range triples {
		p := rdf.NewURIRefUnsafe(t[1])
		switch t[1] {
		case rdfType:
			p = typ
		case subClassOf:
			p = sub
		}
		if err := rg.Add(ctx, rdf.NewURIRefUnsafe(t[0]), p, rdf.NewURIRefUnsafe(t[2])); err != nil {
			return nil, fmt.Errorf("copy %s %s %s: %w", t[0], t[1], t[2], err)
		}
	}
	return rg, nil
}

// prepareRDF copies the graph into RDF for one run of matching. Copying only
// fails for a term the copy itself built wrongly, so a failure is a fault
// in the engine.
func prepareRDF(w definitions.World, g definitions.Graph) *rdf.Graph {
	rg, err := buildRDF(w, g)
	if err != nil {
		panic(fmt.Sprintf("engine: %v", err))
	}
	return rg
}

// pattern is a block's match items as a SPARQL query, with the engine's
// variable that each SPARQL variable stands for.
type pattern struct {
	query string
	vars  map[string]string
}

// buildPattern writes a block's match items as a SPARQL query. A variable
// that env already binds becomes the IRI of its thing.
func buildPattern(items []item, kinds map[string]definitions.QName, env map[string]string) pattern {
	vars := map[string]string{}
	refer := func(v string) string {
		if id, ok := env[v]; ok {
			return "<" + makeNodeIRI(id) + ">"
		}
		name := nameSPARQLVar(v)
		vars[name] = v
		return "?" + name
	}
	used := map[string]bool{}
	var body strings.Builder
	for _, it := range items {
		from, to := it.from, it.to
		if it.inverted {
			from, to = to, from
		}
		used[from], used[to] = true, true
		path := "<" + makeLinkIRI(it.link) + ">"
		if it.repeated {
			path += "+"
		}
		fmt.Fprintf(&body, "  %s %s %s .\n", refer(from), path, refer(to))
	}
	for _, v := range slices.Sorted(maps.Keys(kinds)) {
		if _, bound := env[v]; bound && !used[v] {
			continue
		}
		fmt.Fprintf(&body, "  %s <%s>/<%s>* <%s> .\n", refer(v), rdfType, subClassOf, makeKindIRI(kinds[v]))
	}
	return pattern{query: "SELECT DISTINCT * WHERE {\n" + body.String() + "}", vars: vars}
}

// nameSPARQLVar turns an engine variable into a SPARQL variable name:
// $service becomes v_service, and #4_7_0.from becomes a_4_7_0_from.
func nameSPARQLVar(v string) string {
	if rest, ok := strings.CutPrefix(v, "$"); ok {
		return "v_" + rest
	}
	return "a_" + nonWord.ReplaceAllString(strings.TrimPrefix(v, "#"), "_")
}

// queryPattern runs a pattern and returns one row for each solution, keyed
// by the engine's variables.
func queryPattern(rg *rdf.Graph, p pattern) ([]map[string]string, error) {
	q, err := sparql.Parse(p.query)
	if err != nil {
		return nil, fmt.Errorf("parse %q: %w", p.query, err)
	}
	res, err := sparql.EvalQuery(rg, q, nil)
	if err != nil {
		return nil, fmt.Errorf("run %q: %w", p.query, err)
	}
	rows := make([]map[string]string, 0, len(res.Bindings))
	for _, b := range res.Bindings {
		row := make(map[string]string, len(p.vars))
		for name, v := range p.vars {
			t, ok := b[name]
			if !ok {
				return nil, fmt.Errorf("run %q: %s is not bound", p.query, name)
			}
			id, err := readNodeID(t.String())
			if err != nil {
				return nil, fmt.Errorf("run %q: %w", p.query, err)
			}
			row[v] = id
		}
		rows = append(rows, row)
	}
	return rows, nil
}
