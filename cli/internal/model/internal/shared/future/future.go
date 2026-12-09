// SPDX-License-Identifier: Apache-2.0

// Package future finds the problems that involve a future statement, and
// marks them as warnings (FU3).
package future

import (
	"slices"
	"strings"
	"unicode"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"go.yaml.in/yaml/v3"
)

// span is the lines of one statement in a file.
type span struct {
	file     string
	from, to int
}

// Set holds the future statements of a world: their names, and the lines of
// each statement whose problems are warnings.
type Set struct {
	names map[string]bool
	spans []span
}

// Collect gathers the future statements in the files of definitions.
func Collect(files map[string]source.File) Set {
	s := Set{names: map[string]bool{}}
	for _, f := range files {
		for _, e := range f.Entries {
			if e.Future {
				s.names[e.Name] = true
				s.spans = append(s.spans, span{file: f.Path, from: e.Pos.Line, to: e.End})
			}
		}
	}
	return s
}

// IsEmpty reports whether there are no future statements at all.
func (s Set) IsEmpty() bool {
	return len(s.names) == 0 && len(s.spans) == 0
}

// Extend adds a file of facts or a test file: each statement in it that is
// future, or that names a future statement, such as a fact whose kind is
// future or a test that covers one.
func (s Set) Extend(f source.File) Set {
	out := Set{names: s.names, spans: slices.Clone(s.spans)}
	for _, e := range f.Entries {
		if out.Involves(e) {
			out.spans = append(out.spans, span{file: f.Path, from: e.Pos.Line, to: e.End})
		}
	}
	return out
}

// Involves reports whether a statement in a file of facts or a test file
// involves a future statement: it is future, or it names one.
func (s Set) Involves(e source.Entry) bool {
	return e.Future || s.mentions(e.Node)
}

// mentions reports whether a key or a value in a node is the name of a future
// statement.
func (s Set) mentions(n *yaml.Node) bool {
	if n == nil {
		return false
	}
	if n.Kind == yaml.ScalarNode && s.names[n.Value] {
		return true
	}
	return slices.ContainsFunc(n.Content, s.mentions)
}

// InvolvesAll reports whether a test failed only in ways that involve a
// future statement: each failure is in the lines of one, or names one, such
// as a rejection by a future rule.
func (s Set) InvolvesAll(fs []definitions.Failure) bool {
	return len(fs) > 0 && !slices.ContainsFunc(fs, func(f definitions.Failure) bool {
		return !s.covers(f.Pos) && !s.namedIn(f.Message)
	})
}

// Mark marks as warnings the diagnostics that involve a future statement:
// those in the lines of one, and those whose message names one. A problem
// in future itself (FU1) stays an error.
func (s Set) Mark(ds []definitions.Diagnostic) []definitions.Diagnostic {
	if s.IsEmpty() || len(ds) == 0 {
		return ds
	}
	out := slices.Clone(ds)
	for i, d := range out {
		if d.Rule != "FU1" && (s.covers(d.Pos) || s.namedIn(d.Message)) {
			out[i].Warning = true
		}
	}
	return out
}

// MarkResult marks as warnings the violations and problems of a run that
// involve a future statement: a violation of a future constraint or count,
// or one in the lines of a statement that involves one.
func (s Set) MarkResult(res definitions.Result) definitions.Result {
	if s.IsEmpty() {
		return res
	}
	res.Problems = s.Mark(res.Problems)
	res.Violations = slices.Clone(res.Violations)
	for i, v := range res.Violations {
		involved := s.names[v.Constraint.Name] || s.covers(v.Pos) || s.namedIn(v.Message)
		if v.Count != nil {
			involved = involved || s.names[v.Count.Kind.Name] || s.names[v.Count.Link.Name]
		}
		res.Violations[i].Warning = involved
	}
	return res
}

func (s Set) covers(p definitions.Pos) bool {
	return slices.ContainsFunc(s.spans, func(sp span) bool {
		return sp.file == p.File && p.Line >= sp.from && p.Line <= sp.to
	})
}

// namedIn reports whether a message names a future statement, as a whole
// word.
func (s Set) namedIn(msg string) bool {
	if len(s.names) == 0 {
		return false
	}
	words := strings.FieldsFunc(msg, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_'
	})
	return slices.ContainsFunc(words, func(w string) bool { return s.names[w] })
}
