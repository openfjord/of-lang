// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/value"
)

func stated(r Reason) bool {
	return r.Type == ReasonStated || r.Type == ReasonDefault
}

func newGraph() Graph {
	return Graph{
		Pos:     map[string]diag.Pos{},
		Kinds:   map[string][]lang.QName{},
		Fields:  map[string]map[string]lang.Value{},
		Edges:   map[Edge]bool{},
		byLink:  map[lang.QName][]Edge{},
		out:     map[string]map[lang.QName][]string{},
		in:      map[string]map[lang.QName][]string{},
		Reasons: map[string]Reason{},
	}
}

func key(f Fact) string {
	switch f.Type {
	case FactLink:
		return strings.Join([]string{"link", f.Edge.From, f.Edge.Link.Pkg, f.Edge.Link.Name, f.Edge.To}, "\x00")
	case FactKind:
		return strings.Join([]string{"kind", f.Node, f.Kind.Pkg, f.Kind.Name}, "\x00")
	default:
		return strings.Join([]string{"field", f.Node, f.Field}, "\x00")
	}
}

func addNode(g *Graph, id string, pos diag.Pos) {
	if _, ok := g.Pos[id]; ok {
		return
	}
	g.Nodes = append(g.Nodes, id)
	g.Pos[id] = pos
}

func hasNode(g Graph, id string) bool {
	_, ok := g.Pos[id]
	return ok
}

func add(g *Graph, f Fact, r Reason) bool {
	k := Key(f)
	if _, ok := g.Reasons[k]; ok {
		return false
	}
	switch f.Type {
	case FactLink:
		e := f.Edge
		g.Edges[e] = true
		g.byLink[e.Link] = append(g.byLink[e.Link], e)
		if g.out[e.From] == nil {
			g.out[e.From] = map[lang.QName][]string{}
		}
		g.out[e.From][e.Link] = append(g.out[e.From][e.Link], e.To)
		if g.in[e.To] == nil {
			g.in[e.To] = map[lang.QName][]string{}
		}
		g.in[e.To][e.Link] = append(g.in[e.To][e.Link], e.From)
	case FactKind:
		g.Kinds[f.Node] = append(g.Kinds[f.Node], f.Kind)
	case FactField:
		if g.Fields[f.Node] == nil {
			g.Fields[f.Node] = map[string]lang.Value{}
		}
		g.Fields[f.Node][f.Field] = f.Value
	}
	g.Reasons[k] = r
	g.Order = append(g.Order, f)
	return true
}

func setDefault(g *Graph, f Fact, r Reason) bool {
	k := Key(f)
	if cur, ok := g.Reasons[k]; !ok || cur.Type != ReasonDefault {
		return false
	}
	g.Fields[f.Node][f.Field] = f.Value
	g.Reasons[k] = r
	for i, o := range g.Order {
		if Key(o) == k {
			g.Order[i] = f
		}
	}
	return true
}

func has(g Graph, f Fact) bool {
	if f.Type == FactField {
		v, ok := g.Fields[f.Node][f.Field]
		return ok && value.Equal(v, f.Value)
	}
	_, ok := g.Reasons[Key(f)]
	return ok
}

func linkFact(from string, link lang.QName, to string) Fact {
	return Fact{Type: FactLink, Edge: Edge{From: from, Link: link, To: to}}
}

func kindFact(node string, kind lang.QName) Fact {
	return Fact{Type: FactKind, Node: node, Kind: kind}
}

func fieldFact(node, field string, v lang.Value) Fact {
	return Fact{Type: FactField, Node: node, Field: field, Value: v}
}

func sortedBindings(env map[string]string, vars []string) []Binding {
	var out []Binding
	for _, v := range vars {
		if id, ok := env[v]; ok {
			out = append(out, Binding{Var: v, ID: id})
		}
	}
	slices.SortFunc(out, func(a, b Binding) int { return strings.Compare(a.Var, b.Var) })
	return out
}
