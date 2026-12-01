// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/facts"
	"github.com/openfjord/of-lang/cli/internal/load"
	"github.com/openfjord/of-lang/cli/internal/model"
	"github.com/openfjord/of-lang/cli/internal/value"
)

// cmdCheckFacts runs the rules over one file of facts, in the package that
// holds the file, and lists each problem.
func cmdCheckFacts(r reporter, opts load.Options, path string) (int, error) {
	dir, err := findPackage(filepath.Dir(path))
	if err != nil {
		return exitBroken, err
	}
	p, ds, err := prepare(opts, dir)
	if err != nil {
		return exitBroken, err
	}
	if len(ds) > 0 {
		return exitProblems, r.diagnostics(relative(ds))
	}
	f, ds, err := facts.Read(p.loaded, path)
	if err != nil {
		return exitBroken, err
	}
	var res engine.Result
	if len(facts.Blocking(f, ds)) == 0 {
		res = engine.Run(p.loaded.World, p.strata, f.Graph)
	}
	ds = relative(diag.Sorted(append(ds, res.Problems...)))
	n := len(ds) + len(res.Violations)
	if r.json {
		out := struct {
			Facts    int               `json:"facts"`
			Problems []diag.Diagnostic `json:"problems"`
			Rejected []jsonViolation   `json:"rejected"`
		}{Facts: f.Facts, Problems: ds, Rejected: []jsonViolation{}}
		if out.Problems == nil {
			out.Problems = []diag.Diagnostic{}
		}
		for _, v := range res.Violations {
			out.Rejected = append(out.Rejected, violationJSON(v))
		}
		if err := writeJSON(r.out, out); err != nil {
			return exitBroken, err
		}
	} else {
		var lines []string
		for _, d := range ds {
			lines = append(lines, "✗ "+diag.Format(d))
		}
		for _, v := range res.Violations {
			lines = append(lines, violationLines(p.loaded.World, v)...)
		}
		if n == 0 {
			lines = append(lines, plural(f.Facts, "fact", "0 facts")+", 0 problems")
		} else {
			lines = append(lines, plural(n, "problem", ""))
		}
		if err := writeLines(r.out, lines); err != nil {
			return exitBroken, err
		}
	}
	if n > 0 {
		return exitProblems, nil
	}
	return exitOK, nil
}

// violationLines tells what breaks a rule: the constraint and its message,
// or the thing that has the wrong number of a link.
func violationLines(w model.World, v engine.Violation) []string {
	if v.Count == nil {
		return []string{"✗ " + v.Constraint.Name, "  " + v.Message}
	}
	i := slices.IndexFunc(w.Kinds[v.Count.Kind].Links, func(c model.LinkCount) bool {
		return c.Link == v.Count.Link && c.Inverted == v.Count.Inverted
	})
	thing := ""
	if len(v.Bindings) > 0 {
		thing = v.Bindings[0].ID
	}
	if i < 0 {
		return []string{"✗ " + thing + ": " + v.Message}
	}
	c := w.Kinds[v.Count.Kind].Links[i]
	return []string{fmt.Sprintf("✗ %s must have %s %s, and has %d", thing, c.Text(), c.Name, len(v.Premises))}
}

// exampleFacts returns the facts that show and why look at: one file of
// facts when the command line names one, or else the files in examples/
// that the rules accept, together. rejected lists the files that the rules
// reject, which are left out.
func exampleFacts(p prepared, path string) (g engine.Graph, rejected []string, ds []diag.Diagnostic, err error) {
	if path != "" {
		f, ds, err := facts.Read(p.loaded, path)
		if err != nil || len(ds) > 0 {
			return g, nil, ds, err
		}
		return engine.Run(p.loaded.World, p.strata, f.Graph).Graph, nil, nil, nil
	}
	all := engine.NewGraph()
	for _, file := range p.loaded.World.Packages[p.loaded.World.Root].Examples {
		f, fds, err := facts.Read(p.loaded, file)
		if err != nil {
			return g, nil, nil, err
		}
		if len(fds) > 0 {
			ds = append(ds, fds...)
			continue
		}
		res := engine.Run(p.loaded.World, p.strata, f.Graph)
		if len(res.Violations) > 0 || len(res.Problems) > 0 {
			rejected = append(rejected, file)
			continue
		}
		for _, id := range f.Graph.Nodes {
			engine.AddNode(&all, id, f.Graph.Pos[id])
		}
		for _, fact := range f.Graph.Order {
			engine.Add(&all, fact, f.Graph.Reasons[engine.Key(fact)])
		}
	}
	if len(ds) > 0 {
		return g, nil, diag.Sorted(ds), nil
	}
	return engine.Run(p.loaded.World, p.strata, all).Graph, rejected, nil, nil
}

// notFound tells that the facts do not have a thing, and where else to look.
func notFound(p prepared, id, path string, rejected []string) error {
	if path != "" {
		return fmt.Errorf("%s is not a fact in %s", id, path)
	}
	for _, file := range rejected {
		f, _, err := facts.Read(p.loaded, file)
		if err == nil && engine.HasNode(f.Graph, id) {
			rel := relPath(file)
			return fmt.Errorf("%s is only in %s, which the rules reject; use --facts %s", id, rel, rel)
		}
	}
	return fmt.Errorf("%s is not a fact in the files of facts in examples/", id)
}

func cmdShow(r reporter, opts load.Options, path, id string) (int, error) {
	p, code, err := preparedHere(r, opts)
	if err != nil || code != exitOK {
		return code, err
	}
	g, rejected, ds, err := exampleFacts(p, path)
	if err != nil {
		return exitBroken, err
	}
	if len(ds) > 0 {
		return exitProblems, r.diagnostics(relative(ds))
	}
	if !engine.HasNode(g, id) {
		return exitBroken, notFound(p, id, path, rejected)
	}
	return exitOK, r.show(p.loaded.World, g, id)
}

// factLine is one line of show: a fact about the thing, and why it holds.
type factLine struct {
	fact   engine.Fact
	text   string
	reason engine.ReasonType
}

// aboutThing returns the facts about one thing: its kinds, its fields, and
// its links in both directions, each in the order the run added it.
func aboutThing(w model.World, g engine.Graph, id string) (kinds, fields, links []factLine) {
	for _, f := range g.Order {
		reason := g.Reasons[engine.Key(f)].Type
		switch {
		case f.Type == engine.FactKind && f.Node == id:
			kinds = append(kinds, factLine{f, id + " is a " + f.Kind.Name, reason})
		case f.Type == engine.FactField && f.Node == id:
			fields = append(fields, factLine{f, f.Field + ": " + value.Format(g.Fields[id][f.Field]), reason})
		case f.Type == engine.FactLink && f.Edge.From == id:
			links = append(links, factLine{f, engine.Sentence(w, f), reason})
		case f.Type == engine.FactLink && f.Edge.To == id:
			links = append(links, factLine{f, inverseSentence(w, f), reason})
		}
	}
	return kinds, fields, links
}

// inverseSentence renders a link from the side of the thing at its end: with
// the inverse name when the link has one, or else its reads sentence.
func inverseSentence(w model.World, f engine.Fact) string {
	link := w.Links[f.Edge.Link]
	if link.Inverse == "" {
		return engine.Sentence(w, f)
	}
	return f.Edge.To + " " + words(link.Inverse) + " " + f.Edge.From
}

// words splits a lowerCamelCase name into lowercase words: hasLoan is
// "has loan".
func words(name string) string {
	var b strings.Builder
	for i, c := range name {
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				b.WriteByte(' ')
			}
			c += 'a' - 'A'
		}
		b.WriteRune(c)
	}
	return b.String()
}

// reasonMark is what show writes after a fact that the file does not state.
func reasonMark(t engine.ReasonType) string {
	switch t {
	case engine.ReasonStated:
		return ""
	case engine.ReasonDefault:
		return "(default)"
	default:
		return "(derived)"
	}
}

type jsonShown struct {
	jsonFact
	Reason string `json:"reason"`
}

func (r reporter) show(w model.World, g engine.Graph, id string) error {
	kinds, fields, links := aboutThing(w, g, id)
	if r.json {
		out := struct {
			ID    string      `json:"id"`
			Facts []jsonShown `json:"facts"`
		}{ID: id, Facts: []jsonShown{}}
		for _, l := range slices.Concat(kinds, fields, links) {
			out.Facts = append(out.Facts, jsonShown{factJSON(w, l.fact), string(l.reason)})
		}
		return writeJSON(r.out, out)
	}
	var lines []string
	for i, k := range kinds {
		if i == 0 || k.reason != engine.ReasonStated {
			lines = append(lines, withMark(k.text, k.reason, len(k.text)))
		}
	}
	if len(kinds) == 0 {
		lines = append(lines, id)
	}
	width := 0
	for _, l := range slices.Concat(fields, links) {
		width = max(width, len(l.text))
	}
	for _, l := range slices.Concat(fields, links) {
		lines = append(lines, "  "+withMark(l.text, l.reason, width))
	}
	return writeLines(r.out, lines)
}

// withMark puts the mark of a reason six spaces after a column of text.
func withMark(text string, reason engine.ReasonType, width int) string {
	mark := reasonMark(reason)
	if mark == "" {
		return text
	}
	return text + strings.Repeat(" ", width-len(text)+6) + mark
}

func cmdWhy(r reporter, opts load.Options, path string, args []string) (int, error) {
	p, code, err := preparedHere(r, opts)
	if err != nil || code != exitOK {
		return code, err
	}
	g, rejected, ds, err := exampleFacts(p, path)
	if err != nil {
		return exitBroken, err
	}
	if len(ds) > 0 {
		return exitProblems, r.diagnostics(relative(ds))
	}
	subject, name := args[0], args[1]
	ref, ok := packageRef(p.loaded.World, name)
	if !ok {
		return exitBroken, fmt.Errorf("%s is not a link or a kind of the package", name)
	}
	var fact engine.Fact
	switch ref.Sort {
	case model.SortLink:
		if len(args) < 3 {
			return exitBroken, fmt.Errorf("%s is a link, so why needs the object too: %w", name, errUsage)
		}
		from, to := subject, args[2]
		if ref.Inverted {
			from, to = to, from
		}
		fact = engine.LinkFact(from, ref.Q, to)
	case model.SortKind:
		if len(args) > 2 {
			return exitBroken, fmt.Errorf("%s is a kind, so why takes no object: %w", name, errUsage)
		}
		fact = engine.KindFact(subject, ref.Q)
	default:
		return exitBroken, fmt.Errorf("%s is a %s; why takes a link or a kind", name, ref.Sort)
	}
	if !engine.HasNode(g, subject) {
		return exitBroken, notFound(p, subject, path, rejected)
	}
	if !engine.Has(g, fact) {
		if err := r.notHeld(p.loaded.World, fact); err != nil {
			return exitBroken, err
		}
		return exitProblems, nil
	}
	if err := r.explanation(p.loaded.World, g, fact); err != nil {
		return exitBroken, err
	}
	return exitOK, nil
}
