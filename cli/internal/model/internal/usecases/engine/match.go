// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	rdf "github.com/tggo/goRDFlib"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/value"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/world"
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

// find returns every row of a block. SPARQL finds the combinations of
// things that the match items allow. Go then replays each row in the order
// the items are taken, to record the facts the row used and to keep rows in
// the order the facts were added, and applies the filter.
func find(w definitions.World, g definitions.Graph, rg *rdf.Graph, b definitions.Block, start map[string]string, withAnonymous bool) []Match {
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
		anon := fmt.Sprintf("#%d_%d_%d", b.Pos.Line, b.Pos.Column, i)
		it.from = resolveEndVar(li.From, anon+".from", kinds, env)
		it.to = resolveEndVar(li.To, anon+".to", kinds, env)
		items = append(items, it)
	}
	rows, err := queryPattern(rg, buildPattern(items, kinds, env))
	if err != nil {
		panic(fmt.Sprintf("engine: the match of the block at %s:%d: %v", b.Pos.File, b.Pos.Line, err))
	}
	type ordered struct {
		key   []int
		match Match
	}
	var found []ordered
	for _, row := range rows {
		full := maps.Clone(env)
		maps.Copy(full, row)
		key, premises := replayRow(g, items, b.Kinds, env, full)
		m, ok := evaluateConditions(w, g, rg, b.Filter, Match{Env: full, Premises: premises})
		if ok {
			found = append(found, ordered{key: key, match: m})
		}
	}
	slices.SortStableFunc(found, func(a, b ordered) int { return slices.Compare(a.key, b.key) })
	var out []Match
	seen := map[string]bool{}
	for _, f := range found {
		k := makeRowKey(f.match.Env, withAnonymous)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, f.match)
	}
	return out
}

// replayRow takes a row's link items in the order that binds the most
// variables first, and then its kind items. It returns the row's place in
// that order, as the position of each step among the steps it could have
// taken, and the links the row used.
func replayRow(g definitions.Graph, items []item, kis []definitions.KindItem, start, row map[string]string) ([]int, []definitions.Fact) {
	bound := maps.Clone(start)
	rest := slices.Clone(items)
	var key []int
	var premises []definitions.Fact
	for len(rest) > 0 {
		i := findMostBound(rest, bound)
		it := rest[i]
		rest = slices.Delete(rest, i, i+1)
		fromVar, toVar := it.from, it.to
		if it.inverted {
			fromVar, toVar = toVar, fromVar
		}
		_, fromBound := bound[fromVar]
		_, toBound := bound[toVar]
		from, to := row[fromVar], row[toVar]
		first, second, path := locateStep(g, it, from, fromBound, to, toBound)
		key = append(key, first, second)
		for _, e := range path {
			premises = append(premises, MakeLinkFact(e.From, e.Link, e.To))
		}
		bound[fromVar], bound[toVar] = from, to
	}
	for _, ki := range kis {
		if _, ok := bound[ki.Var]; ok {
			continue
		}
		key = append(key, slices.Index(g.Nodes, row[ki.Var]))
		bound[ki.Var] = row[ki.Var]
	}
	return key, premises
}

// locateStep finds the path that one link item took from one thing to
// another, and its place among the paths that the item could take from
// what was already bound.
func locateStep(g definitions.Graph, it item, from string, fromBound bool, to string, toBound bool) (int, int, []definitions.Edge) {
	if !it.repeated {
		e := definitions.Edge{From: from, Link: it.link, To: to}
		switch {
		case fromBound && toBound:
			return 0, 0, []definitions.Edge{e}
		case fromBound:
			return 0, slices.Index(g.Out[from][it.link], to), []definitions.Edge{e}
		case toBound:
			return 0, slices.Index(g.In[to][it.link], from), []definitions.Edge{e}
		default:
			return 0, slices.Index(g.ByLink[it.link], e), []definitions.Edge{e}
		}
	}
	if toBound && !fromBound {
		paths := reversePaths(walk(g.In, it.link, to))
		i := slices.IndexFunc(paths, func(p []definitions.Edge) bool { return p[0].From == from })
		return 0, i, paths[i]
	}
	first := 0
	if !fromBound {
		var starts []string
		for _, e := range g.ByLink[it.link] {
			if !slices.Contains(starts, e.From) {
				starts = append(starts, e.From)
			}
		}
		first = slices.Index(starts, from)
	}
	paths := walk(g.Out, it.link, from)
	i := slices.IndexFunc(paths, func(p []definitions.Edge) bool { return p[len(p)-1].To == to })
	return first, i, paths[i]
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

func evaluateConditions(w definitions.World, g definitions.Graph, rg *rdf.Graph, conds []definitions.Condition, m Match) (Match, bool) {
	premises := slices.Clone(m.Premises)
	for _, c := range conds {
		ok, ps := evaluateCondition(w, g, rg, c, m.Env)
		if !ok {
			return Match{}, false
		}
		premises = append(premises, ps...)
	}
	return Match{Env: m.Env, Premises: premises}, true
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
func evaluateCondition(w definitions.World, g definitions.Graph, rg *rdf.Graph, c definitions.Condition, env map[string]string) (bool, []definitions.Fact) {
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
		ms := find(w, g, rg, *c.Block, env, true)
		if len(ms) == 0 {
			return false, nil
		}
		return true, ms[0].Premises
	case definitions.CondNone:
		return len(find(w, g, rg, *c.Block, env, true)) == 0, nil
	case definitions.CondCount:
		n := len(find(w, g, rg, *c.Block, env, true))
		rights, _, ok := readOperandValues(g, env, c.Than)
		return ok && isComparisonTrue(c.Op, value.MakeInteger(n), rights), nil
	case definitions.CondAnyOf:
		for _, a := range c.Any {
			if ok, ps := evaluateCondition(w, g, rg, a, env); ok {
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
