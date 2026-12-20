// SPDX-License-Identifier: Apache-2.0

package load

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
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

func readRuleType(path string, m source.Map, name string, ds *[]definitions.Diagnostic) (definitions.RuleType, bool) {
	n, ok := source.Get(m, "type")
	if !ok {
		*ds = append(*ds, diag.Make(m.Pos, "FL21", "rule %s needs type: constraint or derivative", name))
		return "", false
	}
	s, ok := source.ReadScalar(path, n, ds)
	if !ok {
		return "", false
	}
	if t := definitions.RuleType(s); slices.Contains(lang.RuleTypes, t) {
		return t, true
	}
	*ds = append(*ds, diag.Make(source.Locate(path, n), "FL21", "the type of rule %s is constraint or derivative, not %q", name, s))
	return "", false
}

func decodeStatement(q definitions.QName, t definitions.RuleType, path string, m source.Map, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) definitions.Statement {
	d := decoder{path: path, scope: scope, rules: lang.FindRules(t), ds: ds, ids: t == definitions.RuleMatches}
	var allowed, special []string
	keysRule := "FL2"
	switch t {
	case definitions.RuleConstraint:
		allowed = []string{"is", "type", "tags", "says", "match", "filter", "unless", "message"}
		special = []string{"derive"}
		if p, ok := findPair(m, "derive"); ok {
			*ds = append(*ds, diag.Make(p.Pos, "CN13", "a constraint adds no facts, so it has no derive"))
		}
	case definitions.RuleDerivative:
		allowed = []string{"is", "type", "tags", "says", "match", "filter", "derive"}
		special = []string{"unless", "message"}
		for _, key := range special {
			if p, ok := findPair(m, key); ok {
				*ds = append(*ds, diag.Make(p.Pos, "DV16", "a derivative rejects nothing, so it has no %s", key))
			}
		}
	default:
		// A pattern of a test is not a statement; its keys have a rule of
		// their own.
		allowed, keysRule = []string{"match", "filter", "unless", "are"}, "TS21"
	}
	for _, p := range m.Pairs {
		if !slices.Contains(allowed, p.Key) && !slices.Contains(special, p.Key) {
			*ds = append(*ds, diag.Make(p.Pos, keysRule, "%s is not allowed here; allowed: %v", p.Key, allowed))
		}
	}
	st := definitions.Statement{Q: q, Type: t, Pos: m.Pos}
	if t != definitions.RuleMatches {
		st.Says = strings.TrimSpace(readRequiredText(path, m, "says", q.Name, d.rules.Sentence, ds))
		if v := varPattern.FindString(st.Says); v != "" {
			*ds = append(*ds, diag.Make(m.Pos, d.rules.Sentence, "says names %s; the sentence is plain words, and variables belong to the logic", v))
		}
		st.Tags = decodeTags(path, m, ds)
	}
	if _, ok := source.Get(m, "match"); !ok && t == definitions.RuleConstraint {
		// A constraint with no match looks at all the facts at once.
		st.NoMatch = true
		st.Match = definitions.Block{Pos: m.Pos}
		if fn, ok := source.Get(m, "filter"); ok {
			st.Match.Filter = d.decodeConditions(fn)
		} else {
			*ds = append(*ds, diag.Make(m.Pos, "CN20", "constraint %s has no match, so it needs filter:", q.Name))
		}
	} else {
		st.Match = d.decodeBlock(m, m.Pos, false)
	}
	if n, ok := source.Get(m, "unless"); ok && t != definitions.RuleDerivative {
		st.Unless = d.decodeConditions(n)
	}
	switch t {
	case definitions.RuleConstraint:
		st.Message = readRequiredText(path, m, "message", q.Name, "CN12", ds)
		st.MessagePos = m.Pos
		if n, ok := source.Get(m, "message"); ok {
			st.MessagePos = source.Locate(path, n)
		}
	case definitions.RuleDerivative:
		n, ok := source.Get(m, "derive")
		if !ok {
			*ds = append(*ds, diag.Make(m.Pos, "DV12", "derivative %s needs derive:", q.Name))
		} else {
			st.Derive = d.decodeDerivations(n)
			if len(st.Derive) == 0 {
				*ds = append(*ds, diag.Make(m.Pos, "DV12", "derive of %s needs at least one item", q.Name))
			}
		}
	default:
		// The caller reads the pattern's are key.
	}
	return st
}

func findPair(m source.Map, key string) (source.Pair, bool) {
	for _, p := range m.Pairs {
		if p.Key == key {
			return p, true
		}
	}
	return source.Pair{}, false
}

func (d decoder) addDiagnostic(pos definitions.Pos, rule, format string, args ...any) {
	*d.ds = append(*d.ds, diag.Make(pos, rule, format, args...))
}

// decodeBlock reads the match and filter keys of a mapping: a statement or a
// nested decodeBlock.
func (d decoder) decodeBlock(m source.Map, pos definitions.Pos, nested bool) definitions.Block {
	b := definitions.Block{Pos: pos}
	n, ok := source.Get(m, "match")
	if !ok {
		d.addDiagnostic(pos, d.rules.Match, "match: is missing")
		b.Unknown = true
	} else {
		d.decodeMatchItems(n, &b)
		if len(b.Kinds)+len(b.Links) == 0 {
			d.addDiagnostic(source.Locate(d.path, n), d.rules.Match, "match needs at least one item")
			b.Unknown = true
		}
		if !nested || len(b.Links) > 0 {
			for _, ki := range b.Kinds {
				if ki.Unnamed {
					d.addDiagnostic(ki.Pos, d.rules.Items, "a kind item needs as:, unless it is in a nested block with no link items")
				}
			}
		}
	}
	if fn, ok := source.Get(m, "filter"); ok {
		b.Filter = d.decodeConditions(fn)
	}
	return b
}

func (d decoder) decodeMatchItems(n *yaml.Node, b *definitions.Block) {
	items, ok := readSequence(d.path, n, d.ds)
	if !ok {
		return
	}
	for _, item := range items {
		m, ok := source.ReadMap(d.path, item, d.ds)
		if !ok {
			continue
		}
		switch {
		case has(m, "kind"):
			if ki, ok := d.decodeKindItem(m); ok {
				b.Kinds = append(b.Kinds, ki)
			}
		case has(m, "link"):
			if li, ok := d.decodeLinkItem(m); ok {
				b.Links = append(b.Links, li)
			}
		default:
			d.addDiagnostic(m.Pos, d.rules.Items, "a match item is a kind item (kind:) or a link item (link:)")
		}
	}
}

func (d decoder) decodeKindItem(m source.Map) (definitions.KindItem, bool) {
	reportUnknownKeys(m, []string{"kind"}, d.rules.Items, d.ds)
	n, _ := source.Get(m, "kind")
	km, ok := source.ReadMap(d.path, n, d.ds)
	if !ok {
		return definitions.KindItem{}, false
	}
	reportUnknownKeys(km, []string{"name", "as"}, d.rules.Items, d.ds)
	as, okAs := source.GetScalar(km, "as", d.ds)
	// broken is the item when it has a problem: the variable that it meant
	// to give, without a kind. A missing $ is taken as meant.
	broken := func() (definitions.KindItem, bool) {
		v := as
		if !IsVariable(v) {
			v = "$" + v
		}
		if !okAs || !IsVariable(v) {
			return definitions.KindItem{}, false
		}
		return definitions.KindItem{Pos: m.Pos, Var: v, Broken: true}, true
	}
	name, okName := source.GetScalar(km, "name", d.ds)
	if !okName {
		d.addDiagnostic(km.Pos, d.rules.Items, "a kind item needs name:")
		return broken()
	}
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
		d.addDiagnostic(km.Pos, d.rules.Items, "as: must be a variable: $, a lowercase letter, then letters and digits; not %q", as)
		return broken()
	}
	ref, ok := Resolve(d.scope, name, definitions.SortKind, km.Pos, d.rules.Items, d.ds)
	if !ok {
		if unnamed {
			return definitions.KindItem{}, false
		}
		return broken()
	}
	return definitions.KindItem{Pos: m.Pos, Var: as, Kind: ref.Q, Unnamed: unnamed}, true
}

func (d decoder) decodeLinkItem(m source.Map) (definitions.LinkItem, bool) {
	reportUnknownKeys(m, []string{"link", "from", "to", "directly or indirectly", "repeated"}, d.rules.Items, d.ds)
	if rn, ok := source.Get(m, "repeated"); ok {
		d.addDiagnostic(source.Locate(d.path, rn), d.rules.Items, "repeated is the old name of this key: write directly or indirectly: true")
	}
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
	from, okFrom := d.decodeEnd(m, "from")
	to, okTo := d.decodeEnd(m, "to")
	if !okFrom || !okTo {
		return li, false
	}
	li.From, li.To = from, to
	if rn, ok := source.Get(m, "directly or indirectly"); ok {
		li.Repeated, _ = source.ReadBool(d.path, rn, d.ds)
	}
	return li, true
}

func (d decoder) decodeEnd(m source.Map, key string) (definitions.End, bool) {
	n, ok := source.Get(m, key)
	if !ok {
		d.addDiagnostic(m.Pos, d.rules.Items, "a link item needs %s:", key)
		return definitions.End{}, false
	}
	s, ok := source.ReadScalar(d.path, n, d.ds)
	if !ok {
		return definitions.End{}, false
	}
	pos := source.Locate(d.path, n)
	if strings.HasPrefix(s, "$") {
		if !IsVariable(s) {
			d.addDiagnostic(pos, d.rules.Ends, "%q is not a variable: $, a lowercase letter, then letters and digits", s)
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

func (d decoder) decodeConditions(n *yaml.Node) []definitions.Condition {
	items, ok := readSequence(d.path, n, d.ds)
	if !ok {
		return nil
	}
	var out []definitions.Condition
	for _, item := range items {
		if c, ok := d.decodeCondition(item); ok {
			out = append(out, c)
		}
	}
	return out
}

var nestedWords = []definitions.CondType{definitions.CondAtLeastOne, definitions.CondNone, definitions.CondCount}

func (d decoder) decodeCondition(n *yaml.Node) (definitions.Condition, bool) {
	m, ok := source.ReadMap(d.path, n, d.ds)
	if !ok {
		return definitions.Condition{}, false
	}
	c := definitions.Condition{Pos: m.Pos}
	if an, ok := source.Get(m, "any of"); ok {
		reportUnknownKeys(m, []string{"any of"}, d.rules.Conds, d.ds)
		c.Type = definitions.CondAnyOf
		c.Any = d.decodeConditions(an)
		return c, true
	}
	for _, nested := range nestedWords {
		nn, ok := source.Get(m, string(nested))
		if !ok {
			continue
		}
		c.Type = nested
		nm, ok := source.ReadMap(d.path, nn, d.ds)
		if !ok {
			return c, false
		}
		reportUnknownKeys(nm, []string{"match", "filter"}, d.rules.Conds, d.ds)
		b := d.decodeBlock(nm, nm.Pos, true)
		c.Block = &b
		if nested != definitions.CondCount {
			reportUnknownKeys(m, []string{string(nested)}, d.rules.Conds, d.ds)
			return c, true
		}
		reportUnknownKeys(m, append([]string{"count"}, listCountOps()...), d.rules.Count, d.ds)
		op, than, found, ok := d.decodeComparison(m)
		switch {
		case !found:
			d.addDiagnostic(m.Pos, d.rules.Count, "count needs one comparison word: %s", strings.Join(listCountOps(), ", "))
			return c, false
		case !ok:
			return c, false
		case op == definitions.OpIsOneOf:
			d.addDiagnostic(m.Pos, d.rules.Count, "count takes %s, not is one of", strings.Join(listCountOps(), ", "))
			return c, false
		case than.Value == nil || than.Value.Kind != definitions.ValueInteger || than.Value.Num.Sign() < 0:
			d.addDiagnostic(m.Pos, d.rules.Count, "count compares with value: and a whole number, 0 or more")
			return c, false
		}
		c.Op, c.Than = op, than
		return c, true
	}
	node, ok := source.GetScalar(m, "node", d.ds)
	if !ok {
		d.addDiagnostic(m.Pos, d.rules.Conds, "a condition starts with node:, any of:, at least one:, none: or count:")
		return c, false
	}
	if !IsVariable(node) {
		d.addDiagnostic(m.Pos, d.rules.Vars, "node: names a variable alone, not %q", node)
		return c, false
	}
	c.Node = node
	c.Field, _ = source.GetScalar(m, "field", d.ds)
	// noField says whether a missing field is already reported, at part.
	noField := false
	if pn, ok := source.Get(m, "part"); ok {
		c.Part, _ = source.ReadStrings(d.path, pn, d.ds)
		if c.Field == "" {
			d.addDiagnostic(source.Locate(d.path, pn), d.rules.Parts, "part goes only next to field")
			noField = true
		}
	}
	reportUnknownKeys(m, append([]string{"node", "field", "part", "is a", "is set", "is not set"}, listOpNames()...), d.rules.Conds, d.ds)
	if words := listConditionWords(m); len(words) > 1 && slices.ContainsFunc(words, isWordAlone) {
		d.addDiagnostic(m.Pos, d.rules.Conds, "a condition has one comparison word, not %v", words)
		return c, false
	}
	if kn, ok := source.Get(m, "is a"); ok {
		c.Type = definitions.CondIsA
		name, ok := source.ReadScalar(d.path, kn, d.ds)
		if !ok {
			return c, false
		}
		ref, ok := Resolve(d.scope, name, definitions.SortKind, source.Locate(d.path, kn), d.rules.Conds, d.ds)
		if !ok {
			return c, false
		}
		c.Kind = ref.Q
		return c, true
	}
	for _, t := range []definitions.CondType{definitions.CondIsSet, definitions.CondIsNotSet} {
		if vn, ok := source.Get(m, string(t)); ok {
			if c.Field == "" && !noField {
				d.addDiagnostic(m.Pos, d.rules.Conds, "%s needs field:", t)
			}
			// The word takes only true. is set: false would read as is not
			// set, so the tool does not accept it as a way to write is set.
			if vn.Kind != yaml.ScalarNode || vn.Value != "true" {
				d.addDiagnostic(source.Locate(d.path, vn), d.rules.Conds, "%s takes only true, as in %s: true", t, t)
				return c, false
			}
			c.Type = t
			return c, true
		}
	}
	op, than, found, ok := d.decodeComparison(m)
	switch {
	case !found:
		d.addDiagnostic(m.Pos, d.rules.Conds, "a condition needs a comparison word: one of %v, is a, is set or is not set", lang.Ops)
		return c, false
	case !ok:
		return c, false
	}
	c.Type, c.Op, c.Than = definitions.CondCompare, op, than
	return c, true
}

// listConditionWords lists the comparison words of a condition.
func listConditionWords(m source.Map) []string {
	var out []string
	for _, w := range append([]string{"is a", "is set", "is not set"}, listOpNames()...) {
		if has(m, w) {
			out = append(out, w)
		}
	}
	return out
}

// isWordAlone says whether a comparison word takes no value to compare
// with: is a, is set and is not set. Two words that compare with a value
// are reported where the comparison is read.
func isWordAlone(w string) bool { return w == "is a" || w == "is set" || w == "is not set" }

func listOpNames() []string {
	out := make([]string, 0, len(lang.Ops))
	for _, op := range lang.Ops {
		out = append(out, string(op))
	}
	return out
}

func listCountOps() []string {
	var out []string
	for _, op := range lang.Ops {
		if op != definitions.OpIsOneOf {
			out = append(out, string(op))
		}
	}
	return out
}

// decodeComparison reads the comparison word of a condition and what it
// compares with. found says whether the condition has a comparison word,
// and ok whether it reads without a problem.
func (d decoder) decodeComparison(m source.Map) (op definitions.Op, than definitions.Operand, found, ok bool) {
	var words []definitions.Op
	for _, w := range lang.Ops {
		if has(m, string(w)) {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		return "", definitions.Operand{}, false, false
	}
	if len(words) > 1 {
		d.addDiagnostic(m.Pos, d.rules.Conds, "a condition has one comparison word, not %v", words)
	}
	n, _ := source.Get(m, string(words[0]))
	than, ok = d.decodeOperand(n, words[0] == definitions.OpIsOneOf)
	return words[0], than, true, ok
}

func (d decoder) decodeOperand(n *yaml.Node, list bool) (definitions.Operand, bool) {
	m, ok := source.ReadMap(d.path, n, d.ds)
	if !ok {
		return definitions.Operand{}, false
	}
	out := definitions.Operand{Pos: m.Pos}
	if list {
		reportUnknownKeys(m, []string{"values"}, d.rules.Conds, d.ds)
		vn, ok := source.Get(m, "values")
		if !ok {
			d.addDiagnostic(m.Pos, d.rules.Conds, "is one of needs values: with a list")
			return out, false
		}
		items, ok := readSequence(d.path, vn, d.ds)
		if !ok {
			return out, false
		}
		for _, item := range items {
			if v, ok := ReadValue(d.path, item, d.ds); ok {
				out.Values = append(out.Values, v)
			}
		}
		return out, true
	}
	reportUnknownKeys(m, []string{"value", "same as"}, d.rules.Conds, d.ds)
	if vn, ok := source.Get(m, "value"); ok {
		v, ok := ReadValue(d.path, vn, d.ds)
		out.Value = &v
		return out, ok
	}
	sn, ok := source.Get(m, "same as")
	if !ok {
		d.addDiagnostic(m.Pos, d.rules.Conds, "a comparison needs value: or same as:")
		return out, false
	}
	if sn.Kind == yaml.ScalarNode {
		if !IsVariable(sn.Value) {
			d.addDiagnostic(source.Locate(d.path, sn), d.rules.Vars, "same as: names a variable alone, not %q", sn.Value)
			return out, false
		}
		out.Node = sn.Value
		return out, true
	}
	sm, ok := source.ReadMap(d.path, sn, d.ds)
	if !ok {
		return out, false
	}
	reportUnknownKeys(sm, []string{"node", "field"}, d.rules.Conds, d.ds)
	node, _ := source.GetScalar(sm, "node", d.ds)
	if !IsVariable(node) {
		d.addDiagnostic(sm.Pos, d.rules.Vars, "same as: names a variable alone in node:, not %q", node)
		return out, false
	}
	out.Node = node
	out.Field, _ = source.GetScalar(sm, "field", d.ds)
	return out, true
}

func (d decoder) decodeVariable(m source.Map, key string) string {
	s, ok := source.GetScalar(m, key, d.ds)
	if !ok {
		d.addDiagnostic(m.Pos, "DV5", "%s: is missing", key)
		return ""
	}
	if !IsVariable(s) {
		d.addDiagnostic(m.Pos, "DV5", "%s: names a variable alone, not %q", key, s)
		return ""
	}
	return s
}

func (d decoder) decodeDerivations(n *yaml.Node) []definitions.Derivation {
	items, ok := readSequence(d.path, n, d.ds)
	if !ok {
		return nil
	}
	var out []definitions.Derivation
	for _, item := range items {
		m, ok := source.ReadMap(d.path, item, d.ds)
		if !ok {
			continue
		}
		dv := definitions.Derivation{Pos: m.Pos}
		switch {
		case has(m, "link"):
			reportUnknownKeys(m, []string{"link", "from", "to"}, "DV12", d.ds)
			dv.Type = definitions.DeriveLink
			dv.From, dv.To = d.decodeVariable(m, "from"), d.decodeVariable(m, "to")
			name, _ := source.GetScalar(m, "link", d.ds)
			ref, ok := Resolve(d.scope, name, definitions.SortLink, m.Pos, "DV13", d.ds)
			if !ok || dv.From == "" || dv.To == "" {
				continue
			}
			dv.Name, dv.Link, dv.Inv = name, ref.Q, ref.Inverted
		case has(m, "becomes"):
			reportUnknownKeys(m, []string{"node", "becomes"}, "DV12", d.ds)
			dv.Type = definitions.DeriveKind
			dv.Node = d.decodeVariable(m, "node")
			name, _ := source.GetScalar(m, "becomes", d.ds)
			ref, ok := Resolve(d.scope, name, definitions.SortKind, m.Pos, "DV13", d.ds)
			if !ok || dv.Node == "" {
				continue
			}
			dv.Kind = ref.Q
		case has(m, "set to"):
			reportUnknownKeys(m, []string{"node", "field", "set to"}, "DV12", d.ds)
			dv.Type = definitions.DeriveField
			dv.Node = d.decodeVariable(m, "node")
			dv.Field, _ = source.GetScalar(m, "field", d.ds)
			if dv.Field == "" {
				d.addDiagnostic(m.Pos, "DV13", "set to needs field:")
				continue
			}
			sn, _ := source.Get(m, "set to")
			than, ok := d.decodeOperand(sn, false)
			if !ok || dv.Node == "" {
				continue
			}
			dv.SetTo = than
		default:
			d.addDiagnostic(m.Pos, "DV12", "a derive item adds a link (link:), a kind (becomes:) or a field value (set to:)")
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
