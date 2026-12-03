// SPDX-License-Identifier: Apache-2.0

// Package suite runs a package's tests: examples that expect facts and terms
// to be derived, constraints to reject, and patterns to find rows.
package suite

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/check"
	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/facts"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/source"
	"github.com/openfjord/of-lang/cli/internal/model/internal/world"
	"go.yaml.in/yaml/v3"
)

// Outcome is the result of one test.
type Outcome struct {
	Name     string   `json:"name"`
	Sort     string   `json:"sort"`
	File     string   `json:"file"`
	Says     string   `json:"says"`
	Failures []string `json:"failures"`
	// Rejected names the constraints and counts the test expects to be
	// broken, with a count written as Kind.link.
	Rejected []string `json:"rejected,omitzero"`
	// Derived holds the facts the test expects to hold, and NotDerived the
	// facts it expects not to hold. Neither includes terms.
	Derived    []engine.Fact `json:"-"`
	NotDerived []engine.Fact `json:"-"`
	// Terms reports whether the test expects any terms.
	Terms bool `json:"-"`
	// Matches counts the patterns under matches.
	Matches int `json:"-"`
	// Patterns holds the patterns under matches.
	Patterns []lang.Statement `json:"-"`
	// Facts holds the test's facts.
	Facts *engine.Graph `json:"-"`
}

// Passed reports whether a test met every expectation.
func Passed(o Outcome) bool { return len(o.Failures) == 0 }

// Run runs every test file in the root package. Its diagnostics report
// problems in the test files themselves.
func Run(l load.Loaded, strata [][]lang.QName) ([]Outcome, []diag.Diagnostic, error) {
	var outcomes []Outcome
	var ds []diag.Diagnostic
	for _, path := range l.World.Packages[l.World.Root].Tests {
		f, fds, err := facts.Read(l, path)
		if err != nil {
			return nil, nil, err
		}
		ds = append(ds, fds...)
		for _, t := range f.Tests {
			if !check.LowerCamel(t.Entry.Name) {
				ds = append(ds, diag.New(t.Entry.Pos, "FL7", "%s is not lowerCamelCase", t.Entry.Name))
			}
		}
		if len(f.Tests) == 0 {
			ds = append(ds, diag.New(diag.Pos{File: f.Path, Line: 1, Column: 1}, "TS1", "a test file holds one or more Tests"))
		}
		for _, t := range f.Tests {
			// Each test runs with only its own facts.
			res := engine.Run(l.World, strata, t.Graph)
			outcomes = append(outcomes, runTest(l.World, f, t, res, &ds))
		}
	}
	return outcomes, diag.Sorted(ds), nil
}

func runTest(w lang.World, f facts.File, t facts.Test, res engine.Result, ds *[]diag.Diagnostic) Outcome {
	e := t.Entry
	o := Outcome{Name: e.Name, Sort: string(lang.SortTest), File: f.Path, Failures: []string{}, Facts: &t.Graph}
	m, ok := source.AsMap(f.Path, e.Node, ds)
	if !ok {
		return o
	}
	for _, p := range m.Pairs {
		if !slices.Contains([]string{"is", "says", "facts", "expect"}, p.Key) {
			*ds = append(*ds, diag.New(p.Pos, "FL2", "%s is not allowed here; a test has is, says, facts and expect", p.Key))
		}
	}
	says, ok := source.GetScalar(m, "says", ds)
	if !ok {
		*ds = append(*ds, diag.New(m.Pos, "TS1", "test %s needs says:", e.Name))
	}
	o.Says = strings.TrimSpace(says)
	for _, p := range res.Problems {
		o.Failures = append(o.Failures, "problem: "+diag.Format(p))
	}
	en, ok := source.Get(m, "expect")
	if !ok {
		*ds = append(*ds, diag.New(m.Pos, "TS1", "test %s needs expect:", e.Name))
		return o
	}
	em, ok := source.AsMap(f.Path, en, ds)
	if !ok {
		return o
	}
	for _, p := range em.Pairs {
		if !slices.Contains([]string{"derived", "notDerived", "rejected", "matches"}, p.Key) {
			*ds = append(*ds, diag.New(p.Pos, "FL2", "%s is not allowed here; expect has derived, notDerived, rejected and matches", p.Key))
		}
	}
	noFacts := t.Facts == 0
	for _, key := range []string{"derived", "notDerived"} {
		n, ok := source.Get(em, key)
		if !ok {
			continue
		}
		for _, x := range expected(w, f, n, noFacts, ds) {
			switch {
			case x.fact == nil:
				o.Terms = true
			case key == "derived":
				o.Derived = append(o.Derived, *x.fact)
			default:
				o.NotDerived = append(o.NotDerived, *x.fact)
			}
			holds := x.holds(res.Graph)
			switch {
			case key == "derived" && !holds:
				o.Failures = append(o.Failures, "expected derived, but not: "+x.text)
			case key == "notDerived" && holds:
				o.Failures = append(o.Failures, "expected not derived, but was: "+x.text)
			}
		}
	}
	var want []string
	if p, ok := pair(em, "rejected"); ok {
		if noFacts {
			*ds = append(*ds, diag.New(p.Pos, "TS15", "a test with no facts lists only terms, and no rejected"))
		}
		want = rejections(w, f, p, ds)
	}
	o.Rejected = want
	var got []string
	violations := res.Violations
	if noFacts {
		// A test with no facts is about terms. A constraint rule with no
		// match would break even on no facts, so constraints are not checked
		// against such a test.
		violations = nil
	}
	for _, v := range violations {
		if !slices.Contains(got, v.Constraint.Name) {
			got = append(got, v.Constraint.Name)
		}
		if !slices.Contains(want, v.Constraint.Name) {
			o.Failures = append(o.Failures, "rejected unexpectedly by "+v.Constraint.Name+": "+v.Message)
		}
	}
	for _, name := range want {
		if !slices.Contains(got, name) {
			o.Failures = append(o.Failures, "expected rejection by "+name+", but nothing broke it")
		}
	}
	if p, ok := pair(em, "matches"); ok {
		if noFacts {
			*ds = append(*ds, diag.New(p.Pos, "TS15", "a test with no facts lists only terms, and no matches"))
		}
		o.Matches = runMatches(w, f, t, p, res.Graph, &o, ds)
	}
	return o
}

// runMatches runs each pattern under matches over the test's facts, after
// the derivatives have run, and compares the rows it finds with the rows
// under are. It returns the number of patterns.
func runMatches(w lang.World, f facts.File, t facts.Test, p source.Pair, g engine.Graph, o *Outcome, ds *[]diag.Diagnostic) int {
	if p.Value.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.New(p.Pos, "TS21", "matches is a list of patterns, each with match and are"))
		return 0
	}
	items := p.Value.Content
	for i, item := range items {
		m, ok := source.AsMap(f.Path, item, ds)
		if !ok {
			continue
		}
		st := load.Statement(lang.QName{Pkg: w.Root, Name: t.Entry.Name}, lang.RuleMatches, f.Path, m, f.Scope, ds)
		o.Patterns = append(o.Patterns, st)
		vars := engine.BlockVars(st.Match)
		*ds = append(*ds, check.Statement(w, st, vars)...)
		for _, id := range endIDs(st.Match) {
			if !engine.HasNode(t.Graph, id.ID) {
				*ds = append(*ds, diag.New(id.Pos, "TS6", "%s is not a kind, and not a fact of %s", id.ID, t.Entry.Name))
			}
		}
		ap, ok := pair(m, "are")
		if !ok {
			*ds = append(*ds, diag.New(m.Pos, "TS21", "a pattern under matches needs are: with the rows that it must find, or are: []"))
			continue
		}
		want, ok := expectedRows(f, ap, vars, ds)
		if !ok {
			continue
		}
		prefix := ""
		if len(items) > 1 {
			prefix = fmt.Sprintf("pattern %d of matches: ", i+1)
		}
		got := Rows(w, g, st, vars)
		for _, r := range want {
			if !slices.Contains(got, r) {
				o.Failures = append(o.Failures, prefix+"expected a match with "+r+", but there is none")
			}
		}
		for _, r := range got {
			if !slices.Contains(want, r) {
				o.Failures = append(o.Failures, prefix+"matched unexpectedly: "+r)
			}
		}
	}
	return len(items)
}

// expectedRows reads the rows under are. Each row gives every variable in
// the match the id of a fact.
func expectedRows(f facts.File, p source.Pair, vars []string, ds *[]diag.Diagnostic) ([]string, bool) {
	if p.Value.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.New(p.Pos, "TS9", "are is a list of rows, or [] when the pattern finds nothing"))
		return nil, false
	}
	var out []string
	ok := true
	for _, item := range p.Value.Content {
		m, isMap := source.AsMap(f.Path, item, ds)
		if !isMap {
			ok = false
			continue
		}
		ids := map[string]string{}
		for _, rp := range m.Pairs {
			if !slices.Contains(vars, rp.Key) {
				*ds = append(*ds, diag.New(rp.Pos, "TS9", "%s is not a variable of the match; a row gives each of %s", rp.Key, strings.Join(vars, ", ")))
				ok = false
				continue
			}
			id, isText := source.Scalar(f.Path, rp.Value, ds)
			if !isText {
				ok = false
				continue
			}
			ids[rp.Key] = id
		}
		if len(ids) != len(vars) {
			var missing []string
			for _, v := range vars {
				if _, set := ids[v]; !set {
					missing = append(missing, v)
				}
			}
			if len(missing) > 0 {
				*ds = append(*ds, diag.New(m.Pos, "TS9", "the row gives no %s; a row gives each variable of the match", strings.Join(missing, ", ")))
				ok = false
				continue
			}
		}
		if r := rowText(ids, vars); !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out, ok
}

// Rows returns the distinct rows a pattern finds in a set of facts, sorted
// and each written as rowText writes it. A row that the pattern's unless
// conditions hold for is left out.
func Rows(w lang.World, g engine.Graph, st lang.Statement, vars []string) []string {
	var out []string
	for _, env := range engine.Rows(w, g, st) {
		if r := rowText(env, vars); !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	slices.Sort(out)
	return out
}

// rowText writes a row as each variable, in the match's order, with its id:
// "$member: member/ana, $book: book/dune".
func rowText(ids map[string]string, vars []string) string {
	parts := make([]string, 0, len(vars))
	for _, v := range vars {
		parts = append(parts, v+": "+ids[v])
	}
	return strings.Join(parts, ", ")
}

// rejections reads the items under rejected. Each item is the name of a
// constraint rule, a kind and a link for a count the kind states, or a kind
// with id: true for a wrong id.
func rejections(w lang.World, f facts.File, p source.Pair, ds *[]diag.Diagnostic) []string {
	if p.Value.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.New(p.Pos, "TS18", "rejected is a list of constraints and counts"))
		return nil
	}
	var want []string
	for _, item := range p.Value.Content {
		pos := source.PosOf(f.Path, item)
		if item.Kind == yaml.ScalarNode {
			ref, ok := load.Resolve(f.Scope, item.Value, lang.SortRule, pos, "TS3", ds)
			if !ok {
				continue
			}
			if st, decoded := w.Statements[ref.Q]; decoded && st.Type != lang.RuleConstraint {
				*ds = append(*ds, diag.New(pos, "TS3", "%s is a %s rule; rejected names constraint rules and counts", item.Value, st.Type))
				continue
			}
			want = append(want, ref.Q.Name)
			continue
		}
		m, ok := source.AsMap(f.Path, item, ds)
		if !ok {
			continue
		}
		if _, hasID := source.Get(m, "id"); hasID {
			if name, ok := idRejection(w, f, m, pos, ds); ok {
				want = append(want, name)
			}
			continue
		}
		kn, ok1 := source.GetScalar(m, "kind", ds)
		ln, ok2 := source.GetScalar(m, "link", ds)
		if !ok1 || !ok2 || len(m.Pairs) != 2 {
			*ds = append(*ds, diag.New(pos, "TS18", "a count under rejected has kind and link"))
			continue
		}
		k, ok1 := load.Resolve(f.Scope, kn, lang.SortKind, pos, "TS3", ds)
		l, ok2 := load.Resolve(f.Scope, ln, lang.SortLink, pos, "TS3", ds)
		if !ok1 || !ok2 {
			continue
		}
		i := slices.IndexFunc(w.Kinds[k.Q].Links, func(c lang.LinkCount) bool { return c.Link == l.Q && c.Inverted == l.Inverted })
		if i < 0 {
			*ds = append(*ds, diag.New(pos, "TS18", "%s states no count for %s", kn, ln))
			continue
		}
		want = append(want, k.Q.Name+"."+w.Kinds[k.Q].Links[i].Name)
	}
	return want
}

// idRejection reads a wrong id under rejected: a kind with id: true and no
// other key (TS22). The kind must have an id form, either its own or one it
// gets from a kind it extends.
func idRejection(w lang.World, f facts.File, m source.Map, pos diag.Pos, ds *[]diag.Diagnostic) (string, bool) {
	kn, okK := source.GetScalar(m, "kind", ds)
	idText, okI := source.GetScalar(m, "id", ds)
	if !okK || !okI || idText != "true" || len(m.Pairs) != 2 {
		*ds = append(*ds, diag.New(pos, "TS22", "a wrong id under rejected has kind and id: true"))
		return "", false
	}
	k, ok := load.Resolve(f.Scope, kn, lang.SortKind, pos, "TS3", ds)
	if !ok {
		return "", false
	}
	_, owner, ok := world.IDOf(w, k.Q)
	if !ok {
		*ds = append(*ds, diag.New(pos, "TS22", "%s has no id form, and no kind that it extends has one", kn))
		return "", false
	}
	return owner.Name + engine.IDSuffix, true
}

// expectation is one fact or term under derived or notDerived.
type expectation struct {
	fact *engine.Fact
	term func() bool
	text string
}

func (x expectation) holds(g engine.Graph) bool {
	if x.fact != nil {
		return engine.Has(g, *x.fact)
	}
	return x.term()
}

func expected(w lang.World, f facts.File, n *yaml.Node, noFacts bool, ds *[]diag.Diagnostic) []expectation {
	if n.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.New(source.PosOf(f.Path, n), "TS15", "expected a list of facts and terms"))
		return nil
	}
	var out []expectation
	for _, item := range n.Content {
		m, ok := source.AsMap(f.Path, item, ds)
		if !ok {
			continue
		}
		x, isFact, ok := expectationOf(w, f, m, ds)
		if !ok {
			continue
		}
		if isFact && noFacts {
			*ds = append(*ds, diag.New(m.Pos, "TS15", "a test with no facts lists only terms"))
			continue
		}
		out = append(out, x)
	}
	return out
}

// expectationOf reads one item according to the keys it has, and reports
// whether the item is a fact rather than a term.
func expectationOf(w lang.World, f facts.File, m source.Map, ds *[]diag.Diagnostic) (expectation, bool, bool) {
	keys := make([]string, 0, len(m.Pairs))
	for _, p := range m.Pairs {
		keys = append(keys, p.Key)
	}
	slices.Sort(keys)
	shape := strings.Join(keys, ",")
	text := func(key string) string {
		s, _ := source.GetScalar(m, key, ds)
		return s
	}
	ref := func(key string, sort lang.Sort) (lang.Ref, bool) {
		return load.Resolve(f.Scope, text(key), sort, m.Pos, "TS3", ds)
	}
	switch shape {
	case "from,link,to":
		l, ok := ref("link", lang.SortLink)
		if !ok {
			return expectation{}, true, false
		}
		from, to := text("from"), text("to")
		if l.Inverted {
			from, to = to, from
		}
		return factExpectation(w, engine.LinkFact(from, l.Q, to)), true, true
	case "becomes,node":
		k, ok := ref("becomes", lang.SortKind)
		if !ok {
			return expectation{}, true, false
		}
		return factExpectation(w, engine.KindFact(text("node"), k.Q)), true, true
	case "field,node,set to":
		vn, _ := source.Get(m, "set to")
		vm, ok := source.AsMap(f.Path, vn, ds)
		if !ok {
			return expectation{}, true, false
		}
		n, ok := source.Get(vm, "value")
		if !ok || len(vm.Pairs) != 1 {
			*ds = append(*ds, diag.New(vm.Pos, "TS15", "set to in a test takes value:"))
			return expectation{}, true, false
		}
		v, ok := load.Value(f.Path, n, ds)
		if !ok {
			return expectation{}, true, false
		}
		return factExpectation(w, engine.FieldFact(text("node"), text("field"), v)), true, true
	case "is a,kind", "kind,never is":
		key := "is a"
		if shape == "kind,never is" {
			key = "never is"
		}
		a, ok1 := ref("kind", lang.SortKind)
		b, ok2 := ref(key, lang.SortKind)
		if !ok1 || !ok2 {
			return expectation{}, false, false
		}
		term := func() bool { return world.IsA(w, a.Q, b.Q) }
		if key == "never is" {
			term = func() bool { return neverShare(w, a.Q, b.Q) }
		}
		return expectation{term: term, text: a.Q.Name + " " + key + " " + b.Q.Name}, false, true
	case "can have,kind":
		k, ok1 := ref("kind", lang.SortKind)
		l, ok2 := ref("can have", lang.SortLink)
		if !ok1 || !ok2 {
			return expectation{}, false, false
		}
		term := func() bool {
			start, _ := world.LinkEnds(w, l.Q, l.Inverted)
			return world.IsA(w, k.Q, start)
		}
		return expectation{term: term, text: k.Q.Name + " can have " + text("can have")}, false, true
	case "implies,link", "inverse of,link":
		key := strings.TrimSuffix(shape, ",link")
		a, ok1 := ref("link", lang.SortLink)
		b, ok2 := ref(key, lang.SortLink)
		if !ok1 || !ok2 {
			return expectation{}, false, false
		}
		term := func() bool {
			if key == "inverse of" {
				return a.Q == b.Q && a.Inverted != b.Inverted
			}
			return a.Inverted == b.Inverted && slices.Contains(world.SuperLinks(w, a.Q), b.Q)
		}
		return expectation{term: term, text: text("link") + " " + key + " " + text(key)}, false, true
	case "chains,link":
		l, ok := ref("link", lang.SortLink)
		if !ok {
			return expectation{}, false, false
		}
		cn, _ := source.Get(m, "chains")
		want, ok := source.Bool(f.Path, cn, ds)
		if !ok || !want {
			*ds = append(*ds, diag.New(m.Pos, "TS15", "a chains term is written chains: true"))
			return expectation{}, false, false
		}
		return expectation{term: func() bool { return w.Links[l.Q].Chains }, text: text("link") + " chains"}, false, true
	default:
		*ds = append(*ds, diag.New(m.Pos, "TS15", "an expected item is a fact (link, from, to; node, becomes; node, field, set to) or a term (kind with is a, never is or can have; link with implies, chains or inverse of)"))
		return expectation{}, false, false
	}
}

func factExpectation(w lang.World, f engine.Fact) expectation {
	return expectation{fact: &f, text: engine.Sentence(w, f)}
}

// neverShare reports whether a union keeps two kinds apart: each one is, or
// extends, a different kind the union lists.
func neverShare(w lang.World, a, b lang.QName) bool {
	if world.IsA(w, a, b) || world.IsA(w, b, a) {
		return false
	}
	for _, u := range world.Unions(w) {
		for _, x := range u.OneOf {
			for _, y := range u.OneOf {
				if x != y && world.IsA(w, a, x) && world.IsA(w, b, y) {
					return true
				}
			}
		}
	}
	return false
}

// endIDs returns the link ends in a block and its nested blocks that name a
// fact by its id.
func endIDs(b lang.Block) []lang.End {
	var out []lang.End
	for _, li := range b.Links {
		for _, e := range []lang.End{li.From, li.To} {
			if e.ID != "" {
				out = append(out, e)
			}
		}
	}
	for _, c := range b.Filter {
		out = append(out, condIDs(c)...)
	}
	return out
}

func condIDs(c lang.Condition) []lang.End {
	var out []lang.End
	if c.Block != nil {
		out = append(out, endIDs(*c.Block)...)
	}
	for _, a := range c.Any {
		out = append(out, condIDs(a)...)
	}
	return out
}

func pair(m source.Map, key string) (source.Pair, bool) {
	for _, p := range m.Pairs {
		if p.Key == key {
			return p, true
		}
	}
	return source.Pair{}, false
}

// RuleCoverage describes how the tests cover one rule.
type RuleCoverage struct {
	Rule string `json:"rule"`
	Type string `json:"type"`
	// For a constraint: the tests that expect it to be broken, and the tests
	// whose facts it looks at and lets pass.
	BrokenBy []string `json:"brokenBy,omitzero"`
	PassedBy []string `json:"passedBy,omitzero"`
	// For a derivative: the tests that expect a fact it derives, and the
	// tests that expect such a fact not to be derived.
	DerivedBy    []string `json:"derivedBy,omitzero"`
	NotDerivedBy []string `json:"notDerivedBy,omitzero"`
	// For a derivative: the tests with a pattern under matches that uses
	// something it derives.
	MatchedBy []string `json:"matchedBy,omitzero"`
}

// Coverage reports, for each rule in the root package, which tests cover
// it.
func Coverage(w lang.World, outcomes []Outcome) []RuleCoverage {
	return coverage(w, outcomes)
}
