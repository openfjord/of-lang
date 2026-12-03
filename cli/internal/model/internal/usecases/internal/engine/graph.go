// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/value"
)

func isStated(r definitions.Reason) bool {
	return r.Type == definitions.ReasonStated || r.Type == definitions.ReasonDefault
}

func makeGraph() definitions.Graph {
	return definitions.Graph{
		Pos:     map[string]definitions.Pos{},
		Kinds:   map[string][]definitions.QName{},
		Fields:  map[string]map[string]definitions.Value{},
		Edges:   map[definitions.Edge]bool{},
		ByLink:  map[definitions.QName][]definitions.Edge{},
		Out:     map[string]map[definitions.QName][]string{},
		In:      map[string]map[definitions.QName][]string{},
		Reasons: map[string]definitions.Reason{},
	}
}

func identifyFact(f definitions.Fact) string {
	switch f.Type {
	case definitions.FactLink:
		return strings.Join([]string{"link", f.Edge.From, f.Edge.Link.Pkg, f.Edge.Link.Name, f.Edge.To}, "\x00")
	case definitions.FactKind:
		return strings.Join([]string{"kind", f.Node, f.Kind.Pkg, f.Kind.Name}, "\x00")
	default:
		return strings.Join([]string{"field", f.Node, f.Field}, "\x00")
	}
}

func addNode(g *definitions.Graph, id string, pos definitions.Pos) {
	if _, ok := g.Pos[id]; ok {
		return
	}
	g.Nodes = append(g.Nodes, id)
	g.Pos[id] = pos
}

func hasNode(g definitions.Graph, id string) bool {
	_, ok := g.Pos[id]
	return ok
}

func add(g *definitions.Graph, f definitions.Fact, r definitions.Reason) bool {
	k := IdentifyFact(f)
	if _, ok := g.Reasons[k]; ok {
		return false
	}
	switch f.Type {
	case definitions.FactLink:
		e := f.Edge
		g.Edges[e] = true
		g.ByLink[e.Link] = append(g.ByLink[e.Link], e)
		if g.Out[e.From] == nil {
			g.Out[e.From] = map[definitions.QName][]string{}
		}
		g.Out[e.From][e.Link] = append(g.Out[e.From][e.Link], e.To)
		if g.In[e.To] == nil {
			g.In[e.To] = map[definitions.QName][]string{}
		}
		g.In[e.To][e.Link] = append(g.In[e.To][e.Link], e.From)
	case definitions.FactKind:
		g.Kinds[f.Node] = append(g.Kinds[f.Node], f.Kind)
	case definitions.FactField:
		if g.Fields[f.Node] == nil {
			g.Fields[f.Node] = map[string]definitions.Value{}
		}
		g.Fields[f.Node][f.Field] = f.Value
	}
	g.Reasons[k] = r
	g.Order = append(g.Order, f)
	return true
}

func setDefault(g *definitions.Graph, f definitions.Fact, r definitions.Reason) bool {
	k := IdentifyFact(f)
	if cur, ok := g.Reasons[k]; !ok || cur.Type != definitions.ReasonDefault {
		return false
	}
	g.Fields[f.Node][f.Field] = f.Value
	g.Reasons[k] = r
	for i, o := range g.Order {
		if IdentifyFact(o) == k {
			g.Order[i] = f
		}
	}
	return true
}

func has(g definitions.Graph, f definitions.Fact) bool {
	if f.Type == definitions.FactField {
		v, ok := g.Fields[f.Node][f.Field]
		return ok && value.IsEqual(v, f.Value)
	}
	_, ok := g.Reasons[IdentifyFact(f)]
	return ok
}

func makeLinkFact(from string, link definitions.QName, to string) definitions.Fact {
	return definitions.Fact{Type: definitions.FactLink, Edge: definitions.Edge{From: from, Link: link, To: to}}
}

func makeKindFact(node string, kind definitions.QName) definitions.Fact {
	return definitions.Fact{Type: definitions.FactKind, Node: node, Kind: kind}
}

func makeFieldFact(node, field string, v definitions.Value) definitions.Fact {
	return definitions.Fact{Type: definitions.FactField, Node: node, Field: field, Value: v}
}

func sortBindings(env map[string]string, vars []string) []definitions.Binding {
	var out []definitions.Binding
	for _, v := range vars {
		if id, ok := env[v]; ok {
			out = append(out, definitions.Binding{Var: v, ID: id})
		}
	}
	slices.SortFunc(out, func(a, b definitions.Binding) int { return strings.Compare(a.Var, b.Var) })
	return out
}
