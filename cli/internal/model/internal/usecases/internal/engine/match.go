// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/value"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/world"
)

// item is a link item with a variable at each end. An end that gives only a
// kind or an id gets a variable of its own, starting with #, that nothing
// else can name.
type item struct {
	from, to string
	link     definitions.QName
	inverted bool
	repeated bool
}

// isAnonymous reports whether a variable is one made for an end that gives
// only a kind or an id.
func isAnonymous(v string) bool {
	return strings.HasPrefix(v, "#")
}

func find(w definitions.World, g definitions.Graph, b definitions.Block, start map[string]string, withAnonymous bool) []Match {
	kinds := map[string]definitions.QName{}
	for _, ki := range b.Kinds {
		kinds[ki.Var] = ki.Kind
	}
	items := make([]item, 0, len(b.Links))
	env := maps.Clone(start)
	if env == nil {
		env = map[string]string{}
	}
	for i, li := range b.Links {
		it := item{link: li.Link, inverted: li.Inverted, repeated: li.Repeated}
		it.from = resolveEndVar(li.From, fmt.Sprintf("#%d.from", i), kinds, env)
		it.to = resolveEndVar(li.To, fmt.Sprintf("#%d.to", i), kinds, env)
		items = append(items, it)
	}
	var out []Match
	seen := map[string]bool{}
	for _, m := range matchItems(w, g, items, kinds, Match{Env: env}) {
		for _, m := range bindRest(w, g, m, b.Kinds) {
			fm, ok := evaluateConditions(w, g, b.Filter, m)
			if !ok {
				continue
			}
			k := makeRowKey(fm.Env, withAnonymous)
			if seen[k] {
				continue
			}
			seen[k] = true
			out = append(out, fm)
		}
	}
	return out
}

// resolveEndVar returns an end's variable. An end that gives a fact's id gets a
// variable of its own that already stands for that fact.
func resolveEndVar(e definitions.End, anon string, kinds map[string]definitions.QName, env map[string]string) string {
	switch {
	case e.Var != "":
		return e.Var
	case e.ID != "":
		env[anon] = e.ID
		return anon
	}
	kinds[anon] = e.Kind
	return anon
}

func makeRowKey(env map[string]string, withAnonymous bool) string {
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(env)) {
		if isAnonymous(k) && !withAnonymous {
			continue
		}
		b.WriteString(k + "=" + env[k] + "\x00")
	}
	return b.String()
}

// isThingA reports whether a thing has a kind, stated or derived, that is
// the wanted kind.
func isThingA(w definitions.World, g definitions.Graph, id string, want definitions.QName) bool {
	return slices.ContainsFunc(g.Kinds[id], func(k definitions.QName) bool { return world.IsA(w, k, want) })
}

// findKindPremise returns the kind fact through which a thing has the wanted
// kind.
func findKindPremise(w definitions.World, g definitions.Graph, id string, want definitions.QName) definitions.Fact {
	for _, k := range g.Kinds[id] {
		if world.IsA(w, k, want) {
			return MakeKindFact(id, k)
		}
	}
	return MakeKindFact(id, want)
}

func bindRest(w definitions.World, g definitions.Graph, m Match, kis []definitions.KindItem) []Match {
	for _, ki := range kis {
		if _, ok := m.Env[ki.Var]; ok {
			continue
		}
		var out []Match
		for _, id := range g.Nodes {
			if !isThingA(w, g, id, ki.Kind) {
				continue
			}
			env, _ := bind(m.Env, ki.Var, id)
			out = append(out, bindRest(w, g, Match{Env: env, Premises: m.Premises}, kis)...)
		}
		return out
	}
	return []Match{m}
}

func evaluateConditions(w definitions.World, g definitions.Graph, conds []definitions.Condition, m Match) (Match, bool) {
	premises := slices.Clone(m.Premises)
	for _, c := range conds {
		ok, ps := evaluateCondition(w, g, c, m.Env)
		if !ok {
			return Match{}, false
		}
		premises = append(premises, ps...)
	}
	return Match{Env: m.Env, Premises: premises}, true
}

func matchItems(w definitions.World, g definitions.Graph, items []item, kinds map[string]definitions.QName, m Match) []Match {
	if len(items) == 0 {
		return []Match{m}
	}
	i := findMostBound(items, m.Env)
	rest := slices.Delete(slices.Clone(items), i, i+1)
	var out []Match
	for _, step := range extendByStep(w, g, items[i], kinds, m) {
		out = append(out, matchItems(w, g, rest, kinds, step)...)
	}
	return out
}

func findMostBound(items []item, env map[string]string) int {
	best, bestScore := 0, -1
	for i, it := range items {
		score := 0
		if _, ok := env[it.from]; ok {
			score++
		}
		if _, ok := env[it.to]; ok {
			score++
		}
		if score > bestScore {
			best, bestScore = i, score
		}
	}
	return best
}

// extendByStep extends a row by one link item.
func extendByStep(w definitions.World, g definitions.Graph, it item, kinds map[string]definitions.QName, m Match) []Match {
	fromVar, toVar := it.from, it.to
	if it.inverted {
		fromVar, toVar = toVar, fromVar
	}
	from, fromBound := m.Env[fromVar]
	to, toBound := m.Env[toVar]
	var paths [][]definitions.Edge
	switch {
	case it.repeated:
		paths = findRepeatedPaths(g, it.link, from, fromBound, to, toBound)
	case fromBound && toBound:
		if g.Edges[definitions.Edge{From: from, Link: it.link, To: to}] {
			paths = append(paths, []definitions.Edge{{From: from, Link: it.link, To: to}})
		}
	case fromBound:
		for _, t := range g.Out[from][it.link] {
			paths = append(paths, []definitions.Edge{{From: from, Link: it.link, To: t}})
		}
	case toBound:
		for _, f := range g.In[to][it.link] {
			paths = append(paths, []definitions.Edge{{From: f, Link: it.link, To: to}})
		}
	default:
		for _, e := range g.ByLink[it.link] {
			paths = append(paths, []definitions.Edge{e})
		}
	}
	var out []Match
	for _, path := range paths {
		first, last := path[0].From, path[len(path)-1].To
		if !canFit(w, g, kinds, fromVar, first) || !canFit(w, g, kinds, toVar, last) {
			continue
		}
		env, ok := bind(m.Env, fromVar, first)
		if !ok {
			continue
		}
		env, ok = bind(env, toVar, last)
		if !ok {
			continue
		}
		premises := slices.Clone(m.Premises)
		for _, e := range path {
			premises = append(premises, MakeLinkFact(e.From, e.Link, e.To))
		}
		out = append(out, Match{Env: env, Premises: premises})
	}
	return out
}

// canFit reports whether a thing can stand for a variable: the thing must have
// the kind of the variable's kind item, or the kind its end gives. A
// variable with no kind fits any thing.
func canFit(w definitions.World, g definitions.Graph, kinds map[string]definitions.QName, v, id string) bool {
	k, ok := kinds[v]
	return !ok || isThingA(w, g, id, k)
}

func bind(env map[string]string, v, id string) (map[string]string, bool) {
	if cur, ok := env[v]; ok {
		return env, cur == id
	}
	out := maps.Clone(env)
	if out == nil {
		out = map[string]string{}
	}
	out[v] = id
	return out, true
}

// findRepeatedPaths finds paths of one or more steps along a link.
func findRepeatedPaths(g definitions.Graph, link definitions.QName, from string, fromBound bool, to string, toBound bool) [][]definitions.Edge {
	var starts []string
	switch {
	case fromBound:
		starts = []string{from}
	case toBound:
		return reversePaths(walk(g.In, link, to))
	default:
		for _, e := range g.ByLink[link] {
			if !slices.Contains(starts, e.From) {
				starts = append(starts, e.From)
			}
		}
	}
	var out [][]definitions.Edge
	for _, s := range starts {
		for _, p := range walk(g.Out, link, s) {
			if !toBound || p[len(p)-1].To == to {
				out = append(out, p)
			}
		}
	}
	return out
}

// walk returns a shortest path from start to every thing reachable along a
// link, following the given index.
func walk(index map[string]map[definitions.QName][]string, link definitions.QName, start string) [][]definitions.Edge {
	paths := map[string][]definitions.Edge{}
	queue := []string{start}
	var order []string
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, next := range index[cur][link] {
			if _, seen := paths[next]; seen {
				continue
			}
			paths[next] = append(slices.Clone(paths[cur]), definitions.Edge{From: cur, Link: link, To: next})
			order = append(order, next)
			queue = append(queue, next)
		}
	}
	out := make([][]definitions.Edge, 0, len(order))
	for _, n := range order {
		out = append(out, paths[n])
	}
	return out
}

func reversePaths(paths [][]definitions.Edge) [][]definitions.Edge {
	out := make([][]definitions.Edge, 0, len(paths))
	for _, p := range paths {
		r := make([]definitions.Edge, 0, len(p))
		for i := len(p) - 1; i >= 0; i-- {
			r = append(r, definitions.Edge{From: p[i].To, Link: p[i].Link, To: p[i].From})
		}
		out = append(out, r)
	}
	return out
}

// evaluateCondition evaluates one condition and returns the facts it relied on.
func evaluateCondition(w definitions.World, g definitions.Graph, c definitions.Condition, env map[string]string) (bool, []definitions.Fact) {
	switch c.Type {
	case definitions.CondCompare:
		left, lp, ok := readNodeValue(g, env, c.Node, c.Field, c.Part)
		if !ok {
			return false, nil
		}
		rights, rp, ok := readOperandValues(g, env, c.Than)
		if !ok || !isComparisonTrue(c.Op, left, rights) {
			return false, nil
		}
		return true, append(lp, rp...)
	case definitions.CondIsA:
		id := env[c.Node]
		if !isThingA(w, g, id, c.Kind) {
			return false, nil
		}
		return true, []definitions.Fact{findKindPremise(w, g, id, c.Kind)}
	case definitions.CondIsSet:
		_, ps, ok := readNodeValue(g, env, c.Node, c.Field, c.Part)
		return ok, ps
	case definitions.CondIsNotSet:
		_, _, ok := readNodeValue(g, env, c.Node, c.Field, c.Part)
		return !ok, nil
	case definitions.CondAtLeastOne:
		ms := Find(w, g, *c.Block, env, true)
		if len(ms) == 0 {
			return false, nil
		}
		return true, ms[0].Premises
	case definitions.CondNone:
		return len(Find(w, g, *c.Block, env, true)) == 0, nil
	case definitions.CondCount:
		n := len(Find(w, g, *c.Block, env, true))
		rights, _, ok := readOperandValues(g, env, c.Than)
		return ok && isComparisonTrue(c.Op, value.MakeInteger(n), rights), nil
	case definitions.CondAnyOf:
		for _, a := range c.Any {
			if ok, ps := evaluateCondition(w, g, a, env); ok {
				return true, ps
			}
		}
		return false, nil
	default:
		return false, nil
	}
}

// readNodeValue returns the value a condition reads: a thing's id, the value of
// one of its fields, or a part of that value. It returns false if the
// variable is not bound or the field or the part has no value.
func readNodeValue(g definitions.Graph, env map[string]string, node, field string, part []string) (definitions.Value, []definitions.Fact, bool) {
	id, ok := env[node]
	if !ok {
		return definitions.Value{}, nil, false
	}
	if field == "" {
		return value.MakeText(id), nil, true
	}
	v, ok := g.Fields[id][field]
	if !ok {
		return definitions.Value{}, nil, false
	}
	premise := MakeFieldFact(id, field, v)
	for _, p := range part {
		next, ok := v.Props[p]
		if v.Kind != definitions.ValueObject || !ok {
			return definitions.Value{}, nil, false
		}
		v = next
	}
	return v, []definitions.Fact{premise}, true
}

func readOperandValues(g definitions.Graph, env map[string]string, o definitions.Operand) ([]definitions.Value, []definitions.Fact, bool) {
	switch {
	case o.Value != nil:
		return []definitions.Value{*o.Value}, nil, true
	case o.Node != "":
		v, ps, ok := readNodeValue(g, env, o.Node, o.Field, nil)
		return []definitions.Value{v}, ps, ok
	default:
		return o.Values, nil, true
	}
}

// isComparisonTrue reports whether a comparison word holds between two values.
// Except for is one of, a comparison holds only if the two values have the same
// type.
func isComparisonTrue(op definitions.Op, left definitions.Value, rights []definitions.Value) bool {
	if op == definitions.OpIsOneOf {
		return slices.ContainsFunc(rights, func(r definitions.Value) bool { return value.IsEqual(left, r) })
	}
	if len(rights) != 1 || !value.HasSameType(left, rights[0]) {
		return false
	}
	right := rights[0]
	switch op {
	case definitions.OpEquals:
		return value.IsEqual(left, right)
	case definitions.OpDoesNotEqual:
		return !value.IsEqual(left, right)
	default:
		c, ok := value.Compare(left, right)
		if !ok {
			return false
		}
		switch op {
		case definitions.OpIsAbove:
			return c > 0
		case definitions.OpIsBelow:
			return c < 0
		case definitions.OpIsAtLeast:
			return c >= 0
		case definitions.OpIsAtMost:
			return c <= 0
		default:
			return false
		}
	}
}

func listBlockVars(b definitions.Block) []string {
	out := make([]string, 0, len(b.Kinds))
	for _, ki := range b.Kinds {
		out = append(out, ki.Var)
	}
	return out
}
