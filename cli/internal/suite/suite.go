// SPDX-License-Identifier: Apache-2.0

// Package suite runs a package's tests: examples that expect facts and terms
// to be derived and constraints to reject, and questions that expect answers.
package suite

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/check"
	"github.com/openfjord/of-lang/cli/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/facts"
	"github.com/openfjord/of-lang/cli/internal/load"
	"github.com/openfjord/of-lang/cli/internal/model"
	"github.com/openfjord/of-lang/cli/internal/source"
	"github.com/openfjord/of-lang/cli/internal/world"
)

// Outcome is the result of one test or question.
type Outcome struct {
	Name     string   `json:"name"`
	Sort     string   `json:"sort"`
	File     string   `json:"file"`
	Says     string   `json:"says"`
	Failures []string `json:"failures"`
	// Rejected names the constraints and counts that a test expects to
	// break, as Kind.link for a count.
	Rejected []string `json:"rejected,omitzero"`
	// Derived and NotDerived are the facts that a test expects to hold and
	// not to hold. Terms are not among them.
	Derived    []engine.Fact `json:"-"`
	NotDerived []engine.Fact `json:"-"`
	// Terms says whether a test expects terms.
	Terms bool `json:"-"`
	// Facts holds the facts of a test, or the given facts of a question.
	Facts *engine.Graph `json:"-"`
	// Uses is what the match of a question reads: its links and kinds.
	Uses []model.QName `json:"-"`
	// Answers is, for each variable that a question expects, what it
	// represents, in the order of expect.
	Answers []Answer `json:"answers,omitzero"`
}

// Answer is what one variable of a question represents.
type Answer struct {
	Var string   `json:"var"`
	IDs []string `json:"ids"`
}

// Passed says whether a test or question met every expectation.
func Passed(o Outcome) bool { return len(o.Failures) == 0 }

// Run runs every test file of the root package. Diagnostics are problems in
// the test files themselves.
func Run(l load.Loaded, strata [][]model.QName) ([]Outcome, []diag.Diagnostic, error) {
	var outcomes []Outcome
	var ds []diag.Diagnostic
	for _, path := range l.World.Packages[l.World.Root].Tests {
		f, fds, err := facts.Read(l, path)
		if err != nil {
			return nil, nil, err
		}
		ds = append(ds, fds...)
		entries := slices.Clone(f.Questions)
		for _, t := range f.Tests {
			entries = append(entries, t.Entry)
		}
		for _, e := range entries {
			if !check.LowerCamel(e.Name) {
				ds = append(ds, diag.New(e.Pos, "%s is not lowerCamelCase (FL7)", e.Name))
			}
		}
		if len(entries) == 0 {
			ds = append(ds, diag.New(diag.Pos{File: f.Path, Line: 1, Column: 1}, "a test file holds one or more Tests and Questions (TS1)"))
		}
		for _, t := range f.Tests {
			// Each test runs with only its own facts.
			res := engine.Run(l.World, strata, t.Graph)
			outcomes = append(outcomes, runTest(l.World, f, t, res, &ds))
		}
		for _, q := range f.Questions {
			o, err := runQuestion(l, strata, f, q, &ds)
			if err != nil {
				return nil, nil, err
			}
			outcomes = append(outcomes, o)
		}
	}
	return outcomes, diag.Sorted(ds), nil
}

// Ask runs the question with a name, from the test files of the root
// package. found is false when no test file has it. Diagnostics are problems
// in the file that holds the question.
func Ask(l load.Loaded, strata [][]model.QName, name string) (o Outcome, found bool, ds []diag.Diagnostic, err error) {
	for _, path := range l.World.Packages[l.World.Root].Tests {
		f, fds, err := facts.Read(l, path)
		if err != nil {
			return o, false, nil, err
		}
		for _, q := range f.Questions {
			if q.Name != name {
				continue
			}
			ds = fds
			o, err := runQuestion(l, strata, f, q, &ds)
			return o, true, diag.Sorted(ds), err
		}
	}
	return o, false, nil, nil
}

func runTest(w model.World, f facts.File, t facts.Test, res engine.Result, ds *[]diag.Diagnostic) Outcome {
	e := t.Entry
	o := Outcome{Name: e.Name, Sort: string(model.SortTest), File: f.Path, Failures: []string{}, Facts: &t.Graph}
	m, ok := source.AsMap(f.Path, e.Node, ds)
	if !ok {
		return o
	}
	for _, p := range m.Pairs {
		if !slices.Contains([]string{"is", "says", "facts", "expect"}, p.Key) {
			*ds = append(*ds, diag.New(p.Pos, "%s is not allowed here; a test has is, says, facts and expect (FL2)", p.Key))
		}
	}
	says, ok := source.GetScalar(m, "says", ds)
	if !ok {
		*ds = append(*ds, diag.New(m.Pos, "test %s needs says: (TS1)", e.Name))
	}
	o.Says = strings.TrimSpace(says)
	for _, p := range res.Problems {
		o.Failures = append(o.Failures, "problem: "+diag.Format(p))
	}
	en, ok := source.Get(m, "expect")
	if !ok {
		*ds = append(*ds, diag.New(m.Pos, "test %s needs expect: (TS1)", e.Name))
		return o
	}
	em, ok := source.AsMap(f.Path, en, ds)
	if !ok {
		return o
	}
	for _, p := range em.Pairs {
		if !slices.Contains([]string{"derived", "notDerived", "rejected"}, p.Key) {
			*ds = append(*ds, diag.New(p.Pos, "%s is not allowed here; expect has derived, notDerived and rejected (FL2)", p.Key))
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
			*ds = append(*ds, diag.New(p.Pos, "a test with no facts lists only terms, and no rejected (TS15)"))
		}
		want = rejections(w, f, p, ds)
	}
	o.Rejected = want
	var got []string
	for _, v := range res.Violations {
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
	return o
}

// rejections reads the items under rejected: the name of a constraint, or a
// kind and a link for a count that the kind states.
func rejections(w model.World, f facts.File, p source.Pair, ds *[]diag.Diagnostic) []string {
	if p.Value.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.New(p.Pos, "rejected is a list of constraints and counts (TS18)"))
		return nil
	}
	var want []string
	for _, item := range p.Value.Content {
		pos := source.PosOf(f.Path, item)
		if item.Kind == yaml.ScalarNode {
			if ref, ok := load.Resolve(f.Scope, item.Value, model.SortConstraint, pos, "TS3", ds); ok {
				want = append(want, ref.Q.Name)
			}
			continue
		}
		m, ok := source.AsMap(f.Path, item, ds)
		if !ok {
			continue
		}
		kn, ok1 := source.GetScalar(m, "kind", ds)
		ln, ok2 := source.GetScalar(m, "link", ds)
		if !ok1 || !ok2 || len(m.Pairs) != 2 {
			*ds = append(*ds, diag.New(pos, "a count under rejected has kind and link (TS18)"))
			continue
		}
		k, ok1 := load.Resolve(f.Scope, kn, model.SortKind, pos, "TS3", ds)
		l, ok2 := load.Resolve(f.Scope, ln, model.SortLink, pos, "TS3", ds)
		if !ok1 || !ok2 {
			continue
		}
		i := slices.IndexFunc(w.Kinds[k.Q].Links, func(c model.LinkCount) bool { return c.Link == l.Q && c.Inverted == l.Inverted })
		if i < 0 {
			*ds = append(*ds, diag.New(pos, "%s states no count for %s (TS18)", kn, ln))
			continue
		}
		want = append(want, k.Q.Name+"."+w.Kinds[k.Q].Links[i].Name)
	}
	return want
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

func expected(w model.World, f facts.File, n *yaml.Node, noFacts bool, ds *[]diag.Diagnostic) []expectation {
	if n.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.New(source.PosOf(f.Path, n), "expected a list of facts and terms (TS15)"))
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
			*ds = append(*ds, diag.New(m.Pos, "a test with no facts lists only terms (TS15)"))
			continue
		}
		out = append(out, x)
	}
	return out
}

// expectationOf reads one item by the keys it has, and says whether it is a
// fact rather than a term.
func expectationOf(w model.World, f facts.File, m source.Map, ds *[]diag.Diagnostic) (expectation, bool, bool) {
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
	ref := func(key string, sort model.Sort) (model.Ref, bool) {
		return load.Resolve(f.Scope, text(key), sort, m.Pos, "TS3", ds)
	}
	switch shape {
	case "from,link,to":
		l, ok := ref("link", model.SortLink)
		if !ok {
			return expectation{}, true, false
		}
		from, to := text("from"), text("to")
		if l.Inverted {
			from, to = to, from
		}
		return factExpectation(w, engine.LinkFact(from, l.Q, to)), true, true
	case "becomes,node":
		k, ok := ref("becomes", model.SortKind)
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
			*ds = append(*ds, diag.New(vm.Pos, "set to in a test takes value: (TS15)"))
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
		a, ok1 := ref("kind", model.SortKind)
		b, ok2 := ref(key, model.SortKind)
		if !ok1 || !ok2 {
			return expectation{}, false, false
		}
		term := func() bool { return world.IsA(w, a.Q, b.Q) }
		if key == "never is" {
			term = func() bool { return neverShare(w, a.Q, b.Q) }
		}
		return expectation{term: term, text: a.Q.Name + " " + key + " " + b.Q.Name}, false, true
	case "can have,kind":
		k, ok1 := ref("kind", model.SortKind)
		l, ok2 := ref("can have", model.SortLink)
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
		a, ok1 := ref("link", model.SortLink)
		b, ok2 := ref(key, model.SortLink)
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
		l, ok := ref("link", model.SortLink)
		if !ok {
			return expectation{}, false, false
		}
		cn, _ := source.Get(m, "chains")
		want, ok := source.Bool(f.Path, cn, ds)
		if !ok || !want {
			*ds = append(*ds, diag.New(m.Pos, "a chains term is written chains: true (TS15)"))
			return expectation{}, false, false
		}
		return expectation{term: func() bool { return w.Links[l.Q].Chains }, text: text("link") + " chains"}, false, true
	default:
		*ds = append(*ds, diag.New(m.Pos, "an expected item is a fact (link, from, to; node, becomes; node, field, set to) or a term (kind with is a, never is or can have; link with implies, chains or inverse of) (TS15)"))
		return expectation{}, false, false
	}
}

func factExpectation(w model.World, f engine.Fact) expectation {
	return expectation{fact: &f, text: engine.Sentence(w, f)}
}

// neverShare says whether a union keeps two kinds apart: each is, or
// extends, a different kind that the union lists.
func neverShare(w model.World, a, b model.QName) bool {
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

func runQuestion(l load.Loaded, strata [][]model.QName, f facts.File, e source.Entry, ds *[]diag.Diagnostic) (Outcome, error) {
	o := Outcome{Name: e.Name, Sort: string(model.SortQuestion), File: f.Path, Failures: []string{}}
	m, ok := source.AsMap(f.Path, e.Node, ds)
	if !ok {
		return o, nil
	}
	st := load.Statement(model.QName{Pkg: l.World.Root, Name: e.Name}, model.SortQuestion, f.Path, m, f.Scope, ds)
	o.Says = st.Says
	ep, ok := pair(m, "expect")
	if !ok {
		*ds = append(*ds, diag.New(m.Pos, "question %s needs expect: (TS9)", e.Name))
		return o, nil
	}
	em, ok := source.AsMap(f.Path, ep.Value, ds)
	if !ok {
		return o, nil
	}
	matchVars := engine.BlockVars(st.Match)
	var vars []string
	for _, p := range em.Pairs {
		if !slices.Contains(matchVars, p.Key) {
			*ds = append(*ds, diag.New(p.Pos, "%s is not a variable of the match of %s (TS9)", p.Key, e.Name))
			continue
		}
		vars = append(vars, p.Key)
	}
	*ds = append(*ds, check.Statement(l.World, st, vars)...)
	given, where, ok, err := givenFacts(l, f, e.Name, m, ds)
	if err != nil || !ok {
		return o, err
	}
	for _, id := range endIDs(st.Match) {
		if !engine.HasNode(given, id.ID) {
			*ds = append(*ds, diag.New(id.Pos, "%s is not a kind, and not a fact %s (TS6)", id.ID, where))
		}
	}
	o.Facts = &given
	o.Uses = blockUses(st.Match)
	res := engine.Run(l.World, strata, given)
	answers := Answers(l.World, res.Graph, st, vars)
	for _, v := range vars {
		o.Answers = append(o.Answers, Answer{Var: v, IDs: append([]string{}, answers[v]...)})
	}
	for _, p := range em.Pairs {
		if !slices.Contains(vars, p.Key) {
			continue
		}
		want, _ := source.Strings(f.Path, p.Value, ds)
		slices.Sort(want)
		want = slices.Compact(want)
		if got := answers[p.Key]; !slices.Equal(want, got) {
			o.Failures = append(o.Failures, fmt.Sprintf("%s: expected [%s], got [%s]", p.Key, strings.Join(want, ", "), strings.Join(got, ", ")))
		}
	}
	return o, nil
}

// givenFacts reads what a question is given: file: and a file of facts in
// examples/, or a list of facts that belong to the question alone. where
// tells where the facts are, for messages.
func givenFacts(l load.Loaded, f facts.File, name string, m source.Map, ds *[]diag.Diagnostic) (g engine.Graph, where string, ok bool, err error) {
	n, ok := source.Get(m, "given")
	if !ok {
		*ds = append(*ds, diag.New(m.Pos, "question %s needs given: file: and a file of facts in examples/, or a list of facts (TS20)", name))
		return g, "", false, nil
	}
	if n.Kind == yaml.SequenceNode {
		g, _ = facts.ReadList(l, f, name, "given", n, ds)
		return g, "given to " + name, true, nil
	}
	const want = "given: is file: and the path of a file of facts in the examples/ folder of the package, or a list of facts"
	if n.Kind != yaml.ScalarNode {
		*ds = append(*ds, diag.New(source.PosOf(f.Path, n), "%s (TS20)", want))
		return g, "", false, nil
	}
	rel, found := strings.CutPrefix(n.Value, "file:")
	path := filepath.Join(filepath.Dir(f.Path), rel)
	if !found || !facts.InExamples(l.World.Packages[l.World.Root], path) {
		*ds = append(*ds, diag.New(source.PosOf(f.Path, n), "%s, not %q (TS20)", want, n.Value))
		return g, "", false, nil
	}
	file, gds, err := facts.Read(l, path)
	if err != nil {
		return g, "", false, err
	}
	*ds = append(*ds, gds...)
	return file.Graph, "in " + n.Value, true, nil
}

// blockUses returns the links and kinds that a block and its nested blocks
// read.
func blockUses(b model.Block) []model.QName {
	var out []model.QName
	for _, k := range b.Kinds {
		out = append(out, k.Kind)
	}
	for _, li := range b.Links {
		out = append(out, li.Link)
	}
	var conds func(cs []model.Condition)
	conds = func(cs []model.Condition) {
		for _, c := range cs {
			if c.Block != nil {
				out = append(out, blockUses(*c.Block)...)
			}
			conds(c.Any)
		}
	}
	conds(b.Filter)
	return out
}

// endIDs returns the link ends of a block, and of its nested blocks, that
// name a fact by its id.
func endIDs(b model.Block) []model.End {
	var out []model.End
	for _, li := range b.Links {
		for _, e := range []model.End{li.From, li.To} {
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

func condIDs(c model.Condition) []model.End {
	var out []model.End
	if c.Block != nil {
		out = append(out, endIDs(*c.Block)...)
	}
	for _, a := range c.Any {
		out = append(out, condIDs(a)...)
	}
	return out
}

// Answers returns, for each variable, the sorted distinct things it stands for
// across every match of a question.
func Answers(w model.World, g engine.Graph, st model.Statement, vars []string) map[string][]string {
	out := map[string][]string{}
	for _, m := range engine.Find(w, g, st.Match, nil, false) {
		for _, v := range vars {
			if id, ok := m.Env[v]; ok && !slices.Contains(out[v], id) {
				out[v] = append(out[v], id)
			}
		}
	}
	for v := range out {
		slices.Sort(out[v])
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
