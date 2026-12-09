// SPDX-License-Identifier: Apache-2.0

// Package suite runs a package's tests: examples that expect facts and terms
// to be derived, constraints to reject, and patterns to find rows.
package suite

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/check"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/facts"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/world"
	"go.yaml.in/yaml/v3"
)

// Run runs every test file in the root package. Its diagnostics report
// problems in the test files themselves.
func Run(l load.Loaded, strata [][]definitions.QName) ([]definitions.Outcome, []definitions.Diagnostic, error) {
	var outcomes []definitions.Outcome
	var ds []definitions.Diagnostic
	for _, path := range l.World.Packages[l.World.Root].Tests {
		f, fds, err := facts.Read(l, path)
		if err != nil {
			return nil, nil, err
		}
		ds = append(ds, fds...)
		var fileDs []definitions.Diagnostic
		for _, t := range f.Tests {
			if !check.IsLowerCamel(t.Entry.Name) {
				fileDs = append(fileDs, diag.Make(t.Entry.Pos, "FL7", "%s is not lowerCamelCase", t.Entry.Name))
			}
		}
		for _, e := range f.Acceptance {
			if !check.IsLowerCamel(e.Name) {
				fileDs = append(fileDs, diag.Make(e.Pos, "FL7", "%s is not lowerCamelCase", e.Name))
			}
		}
		if len(f.Tests) == 0 && len(f.Acceptance) == 0 {
			fileDs = append(fileDs, diag.Make(definitions.Pos{File: f.Path, Line: 1, Column: 1}, "TS1", "a test file holds one or more Tests or AcceptanceTests"))
		}
		for _, t := range f.Tests {
			// Each test runs with only its own facts.
			res := engine.Run(l.World, strata, t.Graph)
			o := runTest(l.World, f, t, res, &fileDs)
			o.Future = f.Futures.Involves(t.Entry) || f.Futures.InvolvesAll(o.Failures)
			outcomes = append(outcomes, o)
		}
		for _, e := range f.Acceptance {
			// An acceptance test does not run: the tool checks how it is
			// written.
			o := readAcceptance(f, e, &fileDs)
			o.Future = f.Futures.Involves(e)
			outcomes = append(outcomes, o)
		}
		ds = append(ds, f.Futures.Mark(fileDs)...)
	}
	return outcomes, diag.Sort(ds), nil
}

func runTest(w definitions.World, f facts.File, t facts.Test, res definitions.Result, ds *[]definitions.Diagnostic) definitions.Outcome {
	e := t.Entry
	o := definitions.Outcome{Name: e.Name, Sort: string(definitions.SortTest), File: f.Path, Failures: []definitions.Failure{}, Facts: &t.Graph}
	m, ok := source.ReadMap(f.Path, e.Node, ds)
	if !ok {
		return o
	}
	for _, p := range m.Pairs {
		if !slices.Contains([]string{"is", "says", "facts", "expect"}, p.Key) {
			*ds = append(*ds, diag.Make(p.Pos, "FL2", "%s is not allowed here; a test has is, says, facts and expect", p.Key))
		}
	}
	says, ok := source.GetScalar(m, "says", ds)
	if !ok {
		*ds = append(*ds, diag.Make(m.Pos, "TS1", "test %s needs says:", e.Name))
	}
	o.Says = strings.TrimSpace(says)
	for _, p := range res.Problems {
		o.Failures = append(o.Failures, definitions.Failure{Pos: p.Pos, Rule: p.Rule, Message: p.Message, Problem: true})
	}
	en, ok := source.Get(m, "expect")
	if !ok {
		*ds = append(*ds, diag.Make(m.Pos, "TS1", "test %s needs expect:", e.Name))
		return o
	}
	em, ok := source.ReadMap(f.Path, en, ds)
	if !ok {
		return o
	}
	for _, p := range em.Pairs {
		if !slices.Contains([]string{"derived", "notDerived", "rejected", "matches"}, p.Key) {
			*ds = append(*ds, diag.Make(p.Pos, "FL2", "%s is not allowed here; expect has derived, notDerived, rejected and matches", p.Key))
		}
	}
	noFacts := t.Facts == 0 && !t.Listed
	for _, key := range []string{"derived", "notDerived"} {
		n, ok := source.Get(em, key)
		if !ok {
			continue
		}
		for _, x := range readExpected(w, f, n, noFacts, ds) {
			switch {
			case x.fact == nil:
				o.Terms = true
			case key == "derived":
				o.Derived = append(o.Derived, *x.fact)
			default:
				o.NotDerived = append(o.NotDerived, *x.fact)
			}
			holds := x.isMetIn(res.Graph)
			switch {
			case key == "derived" && !holds:
				o.Failures = append(o.Failures, definitions.Failure{Pos: x.pos, Message: "expected derived, but not: " + x.text})
			case key == "notDerived" && holds:
				o.Failures = append(o.Failures, definitions.Failure{Pos: x.pos, Message: "expected not derived, but was: " + x.text})
			}
		}
	}
	var want []string
	if p, ok := findPair(em, "rejected"); ok {
		if noFacts {
			*ds = append(*ds, diag.Make(p.Pos, "TS15", "a test with no facts lists only terms, and no rejected"))
		}
		want = readRejections(w, f, p, ds)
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
			o.Failures = append(o.Failures, definitions.Failure{Message: "rejected unexpectedly by " + v.Constraint.Name + ": " + v.Message})
		}
	}
	for _, name := range want {
		if !slices.Contains(got, name) {
			o.Failures = append(o.Failures, definitions.Failure{Message: "expected rejection by " + name + ", but nothing broke it"})
		}
	}
	if p, ok := findPair(em, "matches"); ok {
		if noFacts {
			*ds = append(*ds, diag.Make(p.Pos, "TS15", "a test with no facts lists only terms, and no matches"))
		}
		o.Matches = runMatches(w, f, t, p, res.Graph, &o, ds)
	}
	return o
}

// runMatches runs each pattern under matches over the test's facts, after
// the derivatives have run, and compares the rows it finds with the rows
// under are. It returns the number of patterns.
func runMatches(w definitions.World, f facts.File, t facts.Test, p source.Pair, g definitions.Graph, o *definitions.Outcome, ds *[]definitions.Diagnostic) int {
	if p.Value.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.Make(p.Pos, "TS21", "matches is a list of patterns, each with match and are"))
		return 0
	}
	items := p.Value.Content
	for i, item := range items {
		m, ok := source.ReadMap(f.Path, item, ds)
		if !ok {
			continue
		}
		st := load.DecodeStatement(definitions.QName{Pkg: w.Root, Name: t.Entry.Name}, definitions.RuleMatches, f.Path, m, f.Scope, ds)
		o.Patterns = append(o.Patterns, st)
		vars := engine.ListBlockVars(st.Match)
		*ds = append(*ds, check.ExamineStatement(w, st, vars)...)
		for _, id := range listEndIDs(st.Match) {
			if !engine.HasNode(t.Graph, id.ID) {
				*ds = append(*ds, diag.Make(id.Pos, "TS6", "%s is not a kind, and not a fact of %s", id.ID, t.Entry.Name))
			}
		}
		ap, ok := findPair(m, "are")
		if !ok {
			*ds = append(*ds, diag.Make(m.Pos, "TS21", "a pattern under matches needs are: with the rows that it must find, or are: []"))
			continue
		}
		if !canRun(st.Match) {
			// The match has a problem, so its rows cannot be read against it.
			continue
		}
		want, ok := readExpectedRows(f, ap, vars, ds)
		if !ok {
			continue
		}
		prefix := ""
		if len(items) > 1 {
			prefix = fmt.Sprintf("pattern %d of matches: ", i+1)
		}
		got := FindRows(w, g, st, vars)
		for _, r := range want {
			if !slices.Contains(got, r) {
				o.Failures = append(o.Failures, definitions.Failure{Pos: ap.Pos, Message: prefix + "expected a match with " + r + ", but there is none"})
			}
		}
		for _, r := range got {
			if !slices.Contains(want, r) {
				o.Failures = append(o.Failures, definitions.Failure{Pos: ap.Pos, Message: prefix + "matched unexpectedly: " + r})
			}
		}
	}
	return len(items)
}

// canRun says whether a pattern can run: its match has items, and each kind
// item has a kind and, outside a nested block, a variable.
func canRun(b definitions.Block) bool {
	if b.Unknown {
		return false
	}
	for _, ki := range b.Kinds {
		if ki.Broken || ki.Unnamed {
			return false
		}
	}
	return true
}

// readExpectedRows reads the rows under are. Each row gives every variable in
// the match the id of a fact.
func readExpectedRows(f facts.File, p source.Pair, vars []string, ds *[]definitions.Diagnostic) ([]string, bool) {
	if p.Value.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.Make(p.Pos, "TS9", "are is a list of rows, or [] when the pattern finds nothing"))
		return nil, false
	}
	var out []string
	ok := true
	for _, item := range p.Value.Content {
		m, isMap := source.ReadMap(f.Path, item, ds)
		if !isMap {
			ok = false
			continue
		}
		ids := map[string]string{}
		for _, rp := range m.Pairs {
			if !slices.Contains(vars, rp.Key) {
				*ds = append(*ds, diag.Make(rp.Pos, "TS9", "%s is not a variable of the match; a row gives each of %s", rp.Key, strings.Join(vars, ", ")))
				ok = false
				continue
			}
			id, isText := source.ReadScalar(f.Path, rp.Value, ds)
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
				*ds = append(*ds, diag.Make(m.Pos, "TS9", "the row gives no %s; a row gives each variable of the match", strings.Join(missing, ", ")))
				ok = false
				continue
			}
		}
		if r := formatRow(ids, vars); !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out, ok
}

// FindRows returns the distinct rows a pattern finds in a set of facts, sorted
// and each written as formatRow writes it. A row that the pattern's unless
// conditions hold for is left out.
func FindRows(w definitions.World, g definitions.Graph, st definitions.Statement, vars []string) []string {
	var out []string
	for _, env := range engine.FindRows(w, g, st) {
		if r := formatRow(env, vars); !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	slices.Sort(out)
	return out
}

// formatRow writes a row as each variable, in the match's order, with its id:
// "$member: member/ana, $book: book/dune".
func formatRow(ids map[string]string, vars []string) string {
	parts := make([]string, 0, len(vars))
	for _, v := range vars {
		parts = append(parts, v+": "+ids[v])
	}
	return strings.Join(parts, ", ")
}

// readRejections reads the items under rejected. Each item is the name of a
// constraint rule, a kind and a link for a count the kind states, or a kind
// with id: true for a wrong id.
func readRejections(w definitions.World, f facts.File, p source.Pair, ds *[]definitions.Diagnostic) []string {
	if p.Value.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.Make(p.Pos, "TS18", "rejected is a list of constraints and counts"))
		return nil
	}
	var want []string
	for _, item := range p.Value.Content {
		pos := source.Locate(f.Path, item)
		if item.Kind == yaml.ScalarNode {
			ref, ok := load.Resolve(f.Scope, item.Value, definitions.SortRule, pos, "TS3", ds)
			if !ok {
				continue
			}
			if st, decoded := w.Statements[ref.Q]; decoded && st.Type != definitions.RuleConstraint {
				*ds = append(*ds, diag.Make(pos, "TS3", "%s is a %s rule; rejected names constraint rules and counts", item.Value, st.Type))
				continue
			}
			want = append(want, ref.Q.Name)
			continue
		}
		m, ok := source.ReadMap(f.Path, item, ds)
		if !ok {
			continue
		}
		if _, hasID := source.Get(m, "id"); hasID {
			if name, ok := readIDRejection(w, f, m, pos, ds); ok {
				want = append(want, name)
			}
			continue
		}
		kn, ok1 := source.GetScalar(m, "kind", ds)
		ln, ok2 := source.GetScalar(m, "link", ds)
		if !ok1 || !ok2 || len(m.Pairs) != 2 {
			*ds = append(*ds, diag.Make(pos, "TS18", "a count under rejected has kind and link"))
			continue
		}
		k, ok1 := load.Resolve(f.Scope, kn, definitions.SortKind, pos, "TS3", ds)
		l, ok2 := load.Resolve(f.Scope, ln, definitions.SortLink, pos, "TS3", ds)
		if !ok1 || !ok2 {
			continue
		}
		i := slices.IndexFunc(w.Kinds[k.Q].Links, func(c definitions.LinkCount) bool { return c.Link == l.Q && c.Inverted == l.Inverted })
		if i < 0 {
			*ds = append(*ds, diag.Make(pos, "TS18", "%s states no count for %s", kn, ln))
			continue
		}
		want = append(want, k.Q.Name+"."+w.Kinds[k.Q].Links[i].Name)
	}
	return want
}

// readIDRejection reads a wrong id under rejected: a kind with id: true and no
// other key (TS22). The kind must have an id form, either its own or one it
// gets from a kind it extends.
func readIDRejection(w definitions.World, f facts.File, m source.Map, pos definitions.Pos, ds *[]definitions.Diagnostic) (string, bool) {
	kn, okK := source.GetScalar(m, "kind", ds)
	idText, okI := source.GetScalar(m, "id", ds)
	if !okK || !okI || idText != "true" || len(m.Pairs) != 2 {
		*ds = append(*ds, diag.Make(pos, "TS22", "a wrong id under rejected has kind and id: true"))
		return "", false
	}
	k, ok := load.Resolve(f.Scope, kn, definitions.SortKind, pos, "TS3", ds)
	if !ok {
		return "", false
	}
	_, owner, ok := world.FindIDForm(w, k.Q)
	if !ok {
		*ds = append(*ds, diag.Make(pos, "TS22", "%s has no id form, and no kind that it extends has one", kn))
		return "", false
	}
	return owner.Name + engine.IDSuffix, true
}

// expectation is one fact or term under derived or notDerived.
type expectation struct {
	fact *definitions.Fact
	term func() bool
	text string
	// pos is where the test states it.
	pos definitions.Pos
}

func (x expectation) isMetIn(g definitions.Graph) bool {
	if x.fact != nil {
		return engine.Has(g, *x.fact)
	}
	return x.term()
}

func readExpected(w definitions.World, f facts.File, n *yaml.Node, noFacts bool, ds *[]definitions.Diagnostic) []expectation {
	if n.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.Make(source.Locate(f.Path, n), "TS15", "expected a list of facts and terms"))
		return nil
	}
	var out []expectation
	for _, item := range n.Content {
		m, ok := source.ReadMap(f.Path, item, ds)
		if !ok {
			continue
		}
		x, isFact, ok := readExpectation(w, f, m, ds)
		if !ok {
			continue
		}
		if isFact && noFacts {
			*ds = append(*ds, diag.Make(m.Pos, "TS15", "a test with no facts lists only terms"))
			continue
		}
		x.pos = m.Pos
		out = append(out, x)
	}
	return out
}

// readExpectation reads one item according to the keys it has, and reports
// whether the item is a fact rather than a term.
func readExpectation(w definitions.World, f facts.File, m source.Map, ds *[]definitions.Diagnostic) (expectation, bool, bool) {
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
	ref := func(key string, sort definitions.Sort) (lang.Ref, bool) {
		return load.Resolve(f.Scope, text(key), sort, m.Pos, "TS3", ds)
	}
	switch shape {
	case "from,link,to":
		l, ok := ref("link", definitions.SortLink)
		if !ok {
			return expectation{}, true, false
		}
		from, to := text("from"), text("to")
		if l.Inverted {
			from, to = to, from
		}
		return buildFactExpectation(w, engine.MakeLinkFact(from, l.Q, to)), true, true
	case "becomes,node":
		k, ok := ref("becomes", definitions.SortKind)
		if !ok {
			return expectation{}, true, false
		}
		return buildFactExpectation(w, engine.MakeKindFact(text("node"), k.Q)), true, true
	case "field,node,set to":
		vn, _ := source.Get(m, "set to")
		vm, ok := source.ReadMap(f.Path, vn, ds)
		if !ok {
			return expectation{}, true, false
		}
		n, ok := source.Get(vm, "value")
		if !ok || len(vm.Pairs) != 1 {
			*ds = append(*ds, diag.Make(vm.Pos, "TS15", "set to in a test takes value:"))
			return expectation{}, true, false
		}
		v, ok := load.ReadValue(f.Path, n, ds)
		if !ok {
			return expectation{}, true, false
		}
		return buildFactExpectation(w, engine.MakeFieldFact(text("node"), text("field"), v)), true, true
	case "is a,kind", "kind,never is":
		key := "is a"
		if shape == "kind,never is" {
			key = "never is"
		}
		a, ok1 := ref("kind", definitions.SortKind)
		b, ok2 := ref(key, definitions.SortKind)
		if !ok1 || !ok2 {
			return expectation{}, false, false
		}
		term := func() bool { return world.IsA(w, a.Q, b.Q) }
		if key == "never is" {
			term = func() bool { return isKeptApart(w, a.Q, b.Q) }
		}
		return expectation{term: term, text: a.Q.Name + " " + key + " " + b.Q.Name}, false, true
	case "can have,kind":
		k, ok1 := ref("kind", definitions.SortKind)
		l, ok2 := ref("can have", definitions.SortLink)
		if !ok1 || !ok2 {
			return expectation{}, false, false
		}
		term := func() bool {
			start, _ := world.FindLinkEnds(w, l.Q, l.Inverted)
			return world.IsA(w, k.Q, start)
		}
		return expectation{term: term, text: k.Q.Name + " can have " + text("can have")}, false, true
	case "implies,link", "inverse of,link":
		key := strings.TrimSuffix(shape, ",link")
		a, ok1 := ref("link", definitions.SortLink)
		b, ok2 := ref(key, definitions.SortLink)
		if !ok1 || !ok2 {
			return expectation{}, false, false
		}
		term := func() bool {
			if key == "inverse of" {
				return a.Q == b.Q && a.Inverted != b.Inverted
			}
			return a.Inverted == b.Inverted && slices.Contains(world.ListSuperLinks(w, a.Q), b.Q)
		}
		return expectation{term: term, text: text("link") + " " + key + " " + text(key)}, false, true
	case "chains,link":
		l, ok := ref("link", definitions.SortLink)
		if !ok {
			return expectation{}, false, false
		}
		cn, _ := source.Get(m, "chains")
		want, ok := source.ReadBool(f.Path, cn, ds)
		if !ok || !want {
			*ds = append(*ds, diag.Make(m.Pos, "TS15", "a chains term is written chains: true"))
			return expectation{}, false, false
		}
		return expectation{term: func() bool { return w.Links[l.Q].Chains }, text: text("link") + " chains"}, false, true
	default:
		*ds = append(*ds, diag.Make(m.Pos, "TS15", "an expected item is a fact (link, from, to; node, becomes; node, field, set to) or a term (kind with is a, never is or can have; link with implies, chains or inverse of)"))
		return expectation{}, false, false
	}
}

func buildFactExpectation(w definitions.World, f definitions.Fact) expectation {
	return expectation{fact: &f, text: engine.DescribeFact(w, f)}
}

// isKeptApart reports whether a union keeps two kinds apart: each one is, or
// extends, a different kind the union lists.
func isKeptApart(w definitions.World, a, b definitions.QName) bool {
	if world.IsA(w, a, b) || world.IsA(w, b, a) {
		return false
	}
	for _, u := range world.ListUnions(w) {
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

// listEndIDs returns the link ends in a block and its nested blocks that name a
// fact by its id.
func listEndIDs(b definitions.Block) []definitions.End {
	var out []definitions.End
	for _, li := range b.Links {
		for _, e := range []definitions.End{li.From, li.To} {
			if e.ID != "" {
				out = append(out, e)
			}
		}
	}
	for _, c := range b.Filter {
		out = append(out, listConditionIDs(c)...)
	}
	return out
}

func listConditionIDs(c definitions.Condition) []definitions.End {
	var out []definitions.End
	if c.Block != nil {
		out = append(out, listEndIDs(*c.Block)...)
	}
	for _, a := range c.Any {
		out = append(out, listConditionIDs(a)...)
	}
	return out
}

func findPair(m source.Map, key string) (source.Pair, bool) {
	for _, p := range m.Pairs {
		if p.Key == key {
			return p, true
		}
	}
	return source.Pair{}, false
}

// MeasureCoverage reports, for each rule in the root package, which tests cover
// it.
func MeasureCoverage(w definitions.World, outcomes []definitions.Outcome) []definitions.RuleCoverage {
	return measureCoverage(w, outcomes)
}

// MeasureAcceptance reports, for each doc and each action in the root
// package, which acceptance tests cover it.
func MeasureAcceptance(w definitions.World, outcomes []definitions.Outcome) []definitions.AcceptanceCoverage {
	return measureAcceptance(w, outcomes)
}

// coverableSorts are the sorts of definition that an acceptance test can
// cover (AP2).
var coverableSorts = []definitions.Sort{definitions.SortKind, definitions.SortLink, definitions.SortRule, definitions.SortAction, definitions.SortActor, definitions.SortDoc}

// readAcceptance reads an acceptance test: what it covers, and its given,
// when and then (AP1-AP3).
func readAcceptance(f facts.File, e source.Entry, ds *[]definitions.Diagnostic) definitions.Outcome {
	o := definitions.Outcome{Name: e.Name, Sort: string(definitions.SortAcceptanceTest), File: f.Path, Failures: []definitions.Failure{}}
	m, ok := source.ReadMap(f.Path, e.Node, ds)
	if !ok {
		return o
	}
	keys := []string{"is", "says", "covers", "given", "when", "then"}
	for _, p := range m.Pairs {
		if !slices.Contains(keys, p.Key) {
			*ds = append(*ds, diag.Make(p.Pos, "AP1", "%s is not allowed here; an acceptance test has is, says, covers, given, when and then", p.Key))
		}
	}
	for _, key := range keys[1:] {
		if _, ok := source.Get(m, key); !ok {
			*ds = append(*ds, diag.Make(m.Pos, "AP1", "acceptance test %s needs %s:", e.Name, key))
		}
	}
	if says, ok := source.GetScalar(m, "says", ds); ok {
		o.Says = strings.TrimSpace(says)
	}
	if p, ok := findPair(m, "covers"); ok {
		o.Covers, o.CoversQ = readCovers(f, p, ds)
	}
	for _, key := range []string{"given", "then"} {
		p, ok := findPair(m, key)
		if !ok {
			continue
		}
		lines := readSentences(f, p, ds)
		if key == "given" {
			o.Given = lines
		} else {
			o.Then = lines
		}
	}
	if p, ok := findPair(m, "when"); ok {
		if p.Value.Kind != yaml.ScalarNode || strings.TrimSpace(p.Value.Value) == "" {
			*ds = append(*ds, diag.Make(p.Pos, "AP3", "when is one sentence"))
		} else {
			o.When = strings.TrimSpace(p.Value.Value)
		}
	}
	return o
}

// readCovers reads the names under covers. Each names a definition that the
// file imports, of a sort that an acceptance test can cover (AP2).
func readCovers(f facts.File, p source.Pair, ds *[]definitions.Diagnostic) ([]string, []definitions.QName) {
	if p.Value.Kind != yaml.SequenceNode || len(p.Value.Content) == 0 {
		*ds = append(*ds, diag.Make(p.Pos, "AP2", "covers is a list of one or more names"))
		return nil, nil
	}
	var names []string
	var qs []definitions.QName
	for _, item := range p.Value.Content {
		pos := source.Locate(f.Path, item)
		if item.Kind != yaml.ScalarNode {
			*ds = append(*ds, diag.Make(pos, "AP2", "covers is a list of one or more names"))
			continue
		}
		ref, ok := f.Scope[item.Value]
		switch {
		case !ok:
			*ds = append(*ds, diag.Make(pos, "AP2", "%s is not imported by this file", item.Value))
			continue
		case ref.Broken:
			continue
		case !slices.Contains(coverableSorts, ref.Sort):
			*ds = append(*ds, diag.Make(pos, "AP2", "%s is a %s; an acceptance test covers a kind, a link, a rule, an action, an actor or a doc", item.Value, ref.Sort))
			continue
		}
		names = append(names, item.Value)
		qs = append(qs, ref.Q)
	}
	return names, qs
}

// readSentences reads given or then: a list of one or more sentences (AP3).
func readSentences(f facts.File, p source.Pair, ds *[]definitions.Diagnostic) []string {
	if p.Value.Kind != yaml.SequenceNode || len(p.Value.Content) == 0 {
		*ds = append(*ds, diag.Make(p.Pos, "AP3", "%s is a list of one or more sentences", p.Key))
		return nil
	}
	var out []string
	for _, item := range p.Value.Content {
		if item.Kind != yaml.ScalarNode || strings.TrimSpace(item.Value) == "" {
			*ds = append(*ds, diag.Make(source.Locate(f.Path, item), "AP3", "%s is a list of one or more sentences", p.Key))
			continue
		}
		out = append(out, strings.TrimSpace(item.Value))
	}
	return out
}
