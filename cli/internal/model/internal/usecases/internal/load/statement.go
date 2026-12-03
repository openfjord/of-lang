// SPDX-License-Identifier: Apache-2.0

package load

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/source"
	"go.yaml.in/yaml/v3"
)

// decoder reads the parts that constraints, derivatives and test patterns
// share, and cites the rules of whichever of the three it is reading.
type decoder struct {
	path  string
	scope map[string]lang.Ref
	rules lang.Rules
	ds    *[]definitions.Diagnostic
	// ids is set for a test's pattern, where a link end can be a fact's id.
	ids bool
}

func ruleType(path string, m source.Map, name string, ds *[]definitions.Diagnostic) (definitions.RuleType, bool) {
	n, ok := source.Get(m, "type")
	if !ok {
		*ds = append(*ds, diag.New(m.Pos, "FL21", "rule %s needs type: constraint or derivative", name))
		return "", false
	}
	s, ok := source.Scalar(path, n, ds)
	if !ok {
		return "", false
	}
	if t := definitions.RuleType(s); slices.Contains(lang.RuleTypes, t) {
		return t, true
	}
	*ds = append(*ds, diag.New(source.PosOf(path, n), "FL21", "the type of rule %s is constraint or derivative, not %q", name, s))
	return "", false
}

func statement(q definitions.QName, t definitions.RuleType, path string, m source.Map, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) definitions.Statement {
	d := decoder{path: path, scope: scope, rules: lang.RulesFor(t), ds: ds, ids: t == definitions.RuleMatches}
	var allowed, special []string
	switch t {
	case definitions.RuleConstraint:
		allowed = []string{"is", "type", "tags", "says", "match", "filter", "unless", "message"}
		special = []string{"derive"}
		if p, ok := pairOf(m, "derive"); ok {
			*ds = append(*ds, diag.New(p.Pos, "CN13", "a constraint adds no facts, so it has no derive"))
		}
	case definitions.RuleDerivative:
		allowed = []string{"is", "type", "tags", "says", "match", "filter", "derive"}
		special = []string{"unless", "message"}
		for _, key := range special {
			if p, ok := pairOf(m, key); ok {
				*ds = append(*ds, diag.New(p.Pos, "DV16", "a derivative rejects nothing, so it has no %s", key))
			}
		}
	default:
		allowed = []string{"match", "filter", "unless", "are"}
	}
	for _, p := range m.Pairs {
		if !slices.Contains(allowed, p.Key) && !slices.Contains(special, p.Key) {
			*ds = append(*ds, diag.New(p.Pos, "FL2", "%s is not allowed here; allowed: %v", p.Key, allowed))
		}
	}
	st := definitions.Statement{Q: q, Type: t, Pos: m.Pos}
	if t != definitions.RuleMatches {
		st.Says = strings.TrimSpace(requiredText(path, m, "says", q.Name, d.rules.Sentence, ds))
		if v := varPattern.FindString(st.Says); v != "" {
			*ds = append(*ds, diag.New(m.Pos, d.rules.Sentence, "says names %s; the sentence is plain words, and variables belong to the logic", v))
		}
		st.Tags = decodeTags(path, m, ds)
	}
	if _, ok := source.Get(m, "match"); !ok && t == definitions.RuleConstraint {
		// A constraint with no match looks at all the facts at once.
		st.NoMatch = true
		st.Match = definitions.Block{Pos: m.Pos}
		if fn, ok := source.Get(m, "filter"); ok {
			st.Match.Filter = d.conditions(fn)
		} else {
			*ds = append(*ds, diag.New(m.Pos, "CN20", "constraint %s has no match, so it needs filter:", q.Name))
		}
	} else {
		st.Match = d.block(m, m.Pos, false)
	}
	if n, ok := source.Get(m, "unless"); ok && t != definitions.RuleDerivative {
		st.Unless = d.conditions(n)
	}
	switch t {
	case definitions.RuleConstraint:
		st.Message = requiredText(path, m, "message", q.Name, "CN12", ds)
	case definitions.RuleDerivative:
		n, ok := source.Get(m, "derive")
		if !ok {
			*ds = append(*ds, diag.New(m.Pos, "DV12", "derivative %s needs derive:", q.Name))
		} else {
			st.Derive = d.derivations(n)
			if len(st.Derive) == 0 {
				*ds = append(*ds, diag.New(m.Pos, "DV12", "derive of %s needs at least one item", q.Name))
			}
		}
	default:
		// The caller reads the pattern's are key.
	}
	return st
}

func pairOf(m source.Map, key string) (source.Pair, bool) {
	for _, p := range m.Pairs {
		if p.Key == key {
			return p, true
		}
	}
	return source.Pair{}, false
}

func (d decoder) diag(pos definitions.Pos, rule, format string, args ...any) {
	*d.ds = append(*d.ds, diag.New(pos, rule, format, args...))
}

// block reads the match and filter keys of a mapping: a statement or a
// nested block.
func (d decoder) block(m source.Map, pos definitions.Pos, nested bool) definitions.Block {
	b := definitions.Block{Pos: pos}
	n, ok := source.Get(m, "match")
	if !ok {
		d.diag(pos, d.rules.Match, "match: is missing")
	} else {
		d.matchItems(n, &b)
		if len(b.Kinds)+len(b.Links) == 0 {
			d.diag(source.PosOf(d.path, n), d.rules.Match, "match needs at least one item")
		}
		if !nested || len(b.Links) > 0 {
			for _, ki := range b.Kinds {
				if ki.Unnamed {
					d.diag(ki.Pos, d.rules.Items, "a kind item needs as:, unless it is in a nested block with no link items")
				}
			}
		}
	}
	if fn, ok := source.Get(m, "filter"); ok {
		b.Filter = d.conditions(fn)
	}
	return b
}

func (d decoder) matchItems(n *yaml.Node, b *definitions.Block) {
	items, ok := sequence(d.path, n, d.ds)
	if !ok {
		return
	}
	for _, item := range items {
		m, ok := source.AsMap(d.path, item, d.ds)
		if !ok {
			continue
		}
		switch {
		case has(m, "kind"):
			if ki, ok := d.kindItem(m); ok {
				b.Kinds = append(b.Kinds, ki)
			}
		case has(m, "link"):
			if li, ok := d.linkItem(m); ok {
				b.Links = append(b.Links, li)
			}
		default:
			d.diag(m.Pos, d.rules.Items, "a match item is a kind item (kind:) or a link item (link:)")
		}
	}
}

func (d decoder) kindItem(m source.Map) (definitions.KindItem, bool) {
	allow(m, []string{"kind"}, d.rules.Items, d.ds)
	n, _ := source.Get(m, "kind")
	km, ok := source.AsMap(d.path, n, d.ds)
	if !ok {
		return definitions.KindItem{}, false
	}
	allow(km, []string{"name", "as"}, d.rules.Items, d.ds)
	name, okName := source.GetScalar(km, "name", d.ds)
	if !okName {
		d.diag(km.Pos, d.rules.Items, "a kind item needs name:")
		return definitions.KindItem{}, false
	}
	as, okAs := source.GetScalar(km, "as", d.ds)
	unnamed := !has(km, "as")
	if unnamed {
		// No variable: the block only finds or counts the kind's things.
		// The generated name cannot clash with a variable, because a
		// variable has no _.
		as, okAs = fmt.Sprintf("$_%d_%d", km.Pos.Line, km.Pos.Column), true
	}
	if !okAs {
		return definitions.KindItem{}, false
	}
	if !unnamed && !IsVariable(as) {
		d.diag(km.Pos, d.rules.Items, "as: must be a variable: $, a lowercase letter, then letters and digits; not %q", as)
		return definitions.KindItem{}, false
	}
	ref, ok := Resolve(d.scope, name, definitions.SortKind, km.Pos, d.rules.Items, d.ds)
	if !ok {
		return definitions.KindItem{}, false
	}
	return definitions.KindItem{Pos: m.Pos, Var: as, Kind: ref.Q, Unnamed: unnamed}, true
}

func (d decoder) linkItem(m source.Map) (definitions.LinkItem, bool) {
	allow(m, []string{"link", "from", "to", "repeated"}, d.rules.Items, d.ds)
	li := definitions.LinkItem{Pos: m.Pos}
	name, ok := source.GetScalar(m, "link", d.ds)
	if !ok {
		return li, false
	}
	ref, ok := Resolve(d.scope, name, definitions.SortLink, m.Pos, d.rules.Items, d.ds)
	if !ok {
		return li, false
	}
	li.Name, li.Link, li.Inverted = name, ref.Q, ref.Inverted
	from, okFrom := d.end(m, "from")
	to, okTo := d.end(m, "to")
	if !okFrom || !okTo {
		return li, false
	}
	li.From, li.To = from, to
	if rn, ok := source.Get(m, "repeated"); ok {
		li.Repeated, _ = source.Bool(d.path, rn, d.ds)
	}
	return li, true
}

func (d decoder) end(m source.Map, key string) (definitions.End, bool) {
	n, ok := source.Get(m, key)
	if !ok {
		d.diag(m.Pos, d.rules.Items, "a link item needs %s:", key)
		return definitions.End{}, false
	}
	s, ok := source.Scalar(d.path, n, d.ds)
	if !ok {
		return definitions.End{}, false
	}
	pos := source.PosOf(d.path, n)
	if strings.HasPrefix(s, "$") {
		if !IsVariable(s) {
			d.diag(pos, d.rules.Ends, "%q is not a variable: $, a lowercase letter, then letters and digits", s)
			return definitions.End{}, false
		}
		return definitions.End{Pos: pos, Var: s}, true
	}
	if _, named := d.scope[s]; !named && d.ids {
		// Not a name in the file's scope, so it is the id of one of the
		// test's facts.
		return definitions.End{Pos: pos, ID: s}, true
	}
	ref, ok := Resolve(d.scope, s, definitions.SortKind, pos, d.rules.Ends, d.ds)
	if !ok {
		return definitions.End{}, false
	}
	return definitions.End{Pos: pos, Kind: ref.Q}, true
}

func isVariable(s string) bool {
	return s != "" && varPattern.FindString(s) == s
}

func (d decoder) conditions(n *yaml.Node) []definitions.Condition {
	items, ok := sequence(d.path, n, d.ds)
	if !ok {
		return nil
	}
	var out []definitions.Condition
	for _, item := range items {
		if c, ok := d.condition(item); ok {
			out = append(out, c)
		}
	}
	return out
}

var nestedWords = []definitions.CondType{definitions.CondAtLeastOne, definitions.CondNone, definitions.CondCount}

func (d decoder) condition(n *yaml.Node) (definitions.Condition, bool) {
	m, ok := source.AsMap(d.path, n, d.ds)
	if !ok {
		return definitions.Condition{}, false
	}
	c := definitions.Condition{Pos: m.Pos}
	if an, ok := source.Get(m, "any of"); ok {
		allow(m, []string{"any of"}, d.rules.Conds, d.ds)
		c.Type = definitions.CondAnyOf
		c.Any = d.conditions(an)
		return c, true
	}
	for _, nested := range nestedWords {
		nn, ok := source.Get(m, string(nested))
		if !ok {
			continue
		}
		c.Type = nested
		nm, ok := source.AsMap(d.path, nn, d.ds)
		if !ok {
			return c, false
		}
		allow(nm, []string{"match", "filter"}, d.rules.Conds, d.ds)
		b := d.block(nm, nm.Pos, true)
		c.Block = &b
		if nested != definitions.CondCount {
			allow(m, []string{string(nested)}, d.rules.Conds, d.ds)
			return c, true
		}
		allow(m, append([]string{"count"}, countOps()...), d.rules.Count, d.ds)
		op, than, ok := d.comparison(m)
		switch {
		case !ok:
			d.diag(m.Pos, d.rules.Count, "count needs one comparison word: %s", strings.Join(countOps(), ", "))
			return c, false
		case op == definitions.OpIsOneOf:
			d.diag(m.Pos, d.rules.Count, "count takes %s, not is one of", strings.Join(countOps(), ", "))
			return c, false
		case than.Value == nil || than.Value.Kind != definitions.ValueInteger || than.Value.Num.Sign() < 0:
			d.diag(m.Pos, d.rules.Count, "count compares with value: and a whole number, 0 or more")
			return c, false
		}
		c.Op, c.Than = op, than
		return c, true
	}
	node, ok := source.GetScalar(m, "node", d.ds)
	if !ok {
		d.diag(m.Pos, d.rules.Conds, "a condition starts with node:, any of:, at least one:, none: or count:")
		return c, false
	}
	if !IsVariable(node) {
		d.diag(m.Pos, d.rules.Vars, "node: names a variable alone, not %q", node)
		return c, false
	}
	c.Node = node
	c.Field, _ = source.GetScalar(m, "field", d.ds)
	if pn, ok := source.Get(m, "part"); ok {
		c.Part, _ = source.Strings(d.path, pn, d.ds)
		if c.Field == "" {
			d.diag(source.PosOf(d.path, pn), d.rules.Parts, "part goes only next to field")
		}
	}
	allow(m, append([]string{"node", "field", "part", "is a", "is set", "is not set"}, opNames()...), d.rules.Conds, d.ds)
	if kn, ok := source.Get(m, "is a"); ok {
		c.Type = definitions.CondIsA
		name, ok := source.Scalar(d.path, kn, d.ds)
		if !ok {
			return c, false
		}
		ref, ok := Resolve(d.scope, name, definitions.SortKind, source.PosOf(d.path, kn), d.rules.Conds, d.ds)
		if !ok {
			return c, false
		}
		c.Kind = ref.Q
		return c, true
	}
	for _, t := range []definitions.CondType{definitions.CondIsSet, definitions.CondIsNotSet} {
		if vn, ok := source.Get(m, string(t)); ok {
			if c.Field == "" {
				d.diag(m.Pos, d.rules.Conds, "%s needs field:", t)
			}
			// The word takes only true. is set: false would read as is not
			// set, so the tool does not accept it as a way to write is set.
			if vn.Kind != yaml.ScalarNode || vn.Value != "true" {
				d.diag(source.PosOf(d.path, vn), d.rules.Conds, "%s takes only true, as in %s: true", t, t)
				return c, false
			}
			c.Type = t
			return c, true
		}
	}
	op, than, ok := d.comparison(m)
	if !ok {
		d.diag(m.Pos, d.rules.Conds, "a condition needs a comparison word: one of %v, is a, is set or is not set", lang.Ops)
		return c, false
	}
	c.Type, c.Op, c.Than = definitions.CondCompare, op, than
	return c, true
}

func opNames() []string {
	out := make([]string, 0, len(lang.Ops))
	for _, op := range lang.Ops {
		out = append(out, string(op))
	}
	return out
}

func countOps() []string {
	var out []string
	for _, op := range lang.Ops {
		if op != definitions.OpIsOneOf {
			out = append(out, string(op))
		}
	}
	return out
}

func (d decoder) comparison(m source.Map) (definitions.Op, definitions.Operand, bool) {
	var found []definitions.Op
	for _, op := range lang.Ops {
		if has(m, string(op)) {
			found = append(found, op)
		}
	}
	if len(found) == 0 {
		return "", definitions.Operand{}, false
	}
	if len(found) > 1 {
		d.diag(m.Pos, d.rules.Conds, "a condition has one comparison word, not %v", found)
	}
	n, _ := source.Get(m, string(found[0]))
	than, ok := d.operand(n, found[0] == definitions.OpIsOneOf)
	return found[0], than, ok
}

func (d decoder) operand(n *yaml.Node, list bool) (definitions.Operand, bool) {
	m, ok := source.AsMap(d.path, n, d.ds)
	if !ok {
		return definitions.Operand{}, false
	}
	out := definitions.Operand{Pos: m.Pos}
	if list {
		allow(m, []string{"values"}, d.rules.Conds, d.ds)
		vn, ok := source.Get(m, "values")
		if !ok {
			d.diag(m.Pos, d.rules.Conds, "is one of needs values: with a list")
			return out, false
		}
		items, ok := sequence(d.path, vn, d.ds)
		if !ok {
			return out, false
		}
		for _, item := range items {
			if v, ok := Value(d.path, item, d.ds); ok {
				out.Values = append(out.Values, v)
			}
		}
		return out, true
	}
	allow(m, []string{"value", "same as"}, d.rules.Conds, d.ds)
	if vn, ok := source.Get(m, "value"); ok {
		v, ok := Value(d.path, vn, d.ds)
		out.Value = &v
		return out, ok
	}
	sn, ok := source.Get(m, "same as")
	if !ok {
		d.diag(m.Pos, d.rules.Conds, "a comparison needs value: or same as:")
		return out, false
	}
	if sn.Kind == yaml.ScalarNode {
		if !IsVariable(sn.Value) {
			d.diag(source.PosOf(d.path, sn), d.rules.Vars, "same as: names a variable alone, not %q", sn.Value)
			return out, false
		}
		out.Node = sn.Value
		return out, true
	}
	sm, ok := source.AsMap(d.path, sn, d.ds)
	if !ok {
		return out, false
	}
	allow(sm, []string{"node", "field"}, d.rules.Conds, d.ds)
	node, _ := source.GetScalar(sm, "node", d.ds)
	if !IsVariable(node) {
		d.diag(sm.Pos, d.rules.Vars, "same as: names a variable alone in node:, not %q", node)
		return out, false
	}
	out.Node = node
	out.Field, _ = source.GetScalar(sm, "field", d.ds)
	return out, true
}

func (d decoder) variable(m source.Map, key string) string {
	s, ok := source.GetScalar(m, key, d.ds)
	if !ok {
		d.diag(m.Pos, "DV5", "%s: is missing", key)
		return ""
	}
	if !IsVariable(s) {
		d.diag(m.Pos, "DV5", "%s: names a variable alone, not %q", key, s)
		return ""
	}
	return s
}

func (d decoder) derivations(n *yaml.Node) []definitions.Derivation {
	items, ok := sequence(d.path, n, d.ds)
	if !ok {
		return nil
	}
	var out []definitions.Derivation
	for _, item := range items {
		m, ok := source.AsMap(d.path, item, d.ds)
		if !ok {
			continue
		}
		dv := definitions.Derivation{Pos: m.Pos}
		switch {
		case has(m, "link"):
			allow(m, []string{"link", "from", "to"}, "DV12", d.ds)
			dv.Type = definitions.DeriveLink
			dv.From, dv.To = d.variable(m, "from"), d.variable(m, "to")
			name, _ := source.GetScalar(m, "link", d.ds)
			ref, ok := Resolve(d.scope, name, definitions.SortLink, m.Pos, "DV13", d.ds)
			if !ok || dv.From == "" || dv.To == "" {
				continue
			}
			dv.Name, dv.Link, dv.Inv = name, ref.Q, ref.Inverted
		case has(m, "becomes"):
			allow(m, []string{"node", "becomes"}, "DV12", d.ds)
			dv.Type = definitions.DeriveKind
			dv.Node = d.variable(m, "node")
			name, _ := source.GetScalar(m, "becomes", d.ds)
			ref, ok := Resolve(d.scope, name, definitions.SortKind, m.Pos, "DV13", d.ds)
			if !ok || dv.Node == "" {
				continue
			}
			dv.Kind = ref.Q
		case has(m, "set to"):
			allow(m, []string{"node", "field", "set to"}, "DV12", d.ds)
			dv.Type = definitions.DeriveField
			dv.Node = d.variable(m, "node")
			dv.Field, _ = source.GetScalar(m, "field", d.ds)
			if dv.Field == "" {
				d.diag(m.Pos, "DV13", "set to needs field:")
				continue
			}
			sn, _ := source.Get(m, "set to")
			than, ok := d.operand(sn, false)
			if !ok || dv.Node == "" {
				continue
			}
			dv.SetTo = than
		default:
			d.diag(m.Pos, "DV12", "a derive item adds a link (link:), a kind (becomes:) or a field value (set to:)")
			continue
		}
		out = append(out, dv)
	}
	return out
}

func has(m source.Map, key string) bool {
	_, ok := source.Get(m, key)
	return ok
}
