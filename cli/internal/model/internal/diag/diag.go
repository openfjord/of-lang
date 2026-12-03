// SPDX-License-Identifier: Apache-2.0

// Package diag holds the problems the tool reports about a user's files, so
// every stage can report several at once instead of stopping at the first.
package diag

import (
	"cmp"
	"fmt"
	"slices"
)

// Pos is a place in a file, kept so every problem points at what caused it.
type Pos struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// Diagnostic is one problem found in a user's files. Rule is the id of the
// rule in the language reference that the problem breaks, such as TS6, so a
// caller can link to it or filter by it. It is empty when the problem is not
// about a rule of the language, such as a file that is not valid YAML.
type Diagnostic struct {
	Pos     Pos    `json:"pos"`
	Rule    string `json:"rule,omitzero"`
	Message string `json:"message"`
}

// New builds a diagnostic for a rule, with a formatted message.
func New(pos Pos, rule, format string, args ...any) Diagnostic {
	return Diagnostic{Pos: pos, Rule: rule, Message: fmt.Sprintf(format, args...)}
}

// Format renders a diagnostic the way compilers do, for messages that quote
// a problem, such as a failing test that expected none.
func Format(d Diagnostic) string {
	msg := d.Message
	if d.Rule != "" {
		msg += " (" + d.Rule + ")"
	}
	if d.Pos.File == "" {
		return msg
	}
	return FormatPos(d.Pos) + ": " + msg
}

// FormatPos renders a place as file:line:column, or as the file alone when
// the line is not known. Messages that point at a second place use it.
func FormatPos(p Pos) string {
	if p.Line == 0 {
		return p.File
	}
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column)
}

// Sorted returns the diagnostics in file and line order, without duplicates,
// so output is stable from run to run.
func Sorted(ds []Diagnostic) []Diagnostic {
	out := slices.Clone(ds)
	slices.SortFunc(out, func(a, b Diagnostic) int {
		return cmp.Or(
			cmp.Compare(a.Pos.File, b.Pos.File),
			cmp.Compare(a.Pos.Line, b.Pos.Line),
			cmp.Compare(a.Pos.Column, b.Pos.Column),
			cmp.Compare(a.Message, b.Message),
			cmp.Compare(a.Rule, b.Rule),
		)
	})
	return slices.Compact(out)
}
