// SPDX-License-Identifier: Apache-2.0

// Package diag builds, formats and orders the problems the tool reports
// about a user's files. Every stage collects them, so it can report several
// at once instead of stopping at the first.
package diag

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

// Make builds a diagnostic for a rule, with a formatted message.
func Make(pos definitions.Pos, rule, format string, args ...any) definitions.Diagnostic {
	return definitions.Diagnostic{Pos: pos, Rule: rule, Message: fmt.Sprintf(format, args...)}
}

// HasErrors reports whether any of the diagnostics is an error, not a
// warning. Only errors stop the tool (FU4).
func HasErrors(ds []definitions.Diagnostic) bool {
	for _, d := range ds {
		if !d.Warning {
			return true
		}
	}
	return false
}

// Errors returns the diagnostics that are errors, leaving out the warnings.
func Errors(ds []definitions.Diagnostic) []definitions.Diagnostic {
	var out []definitions.Diagnostic
	for _, d := range ds {
		if !d.Warning {
			out = append(out, d)
		}
	}
	return out
}

// Format renders a diagnostic the way compilers do, for messages that quote
// a problem, such as a failing test that expected none.
func Format(d definitions.Diagnostic) string {
	msg := d.Message
	if d.Rule != "" {
		msg += " (" + d.Rule + ")"
	}
	if d.Warning {
		msg = "warning: " + msg
	}
	if d.Pos.File == "" {
		return msg
	}
	return FormatPos(d.Pos) + ": " + msg
}

// FormatPos renders a place as file:line:column, or as the file alone when
// the line is not known. Messages that point at a second place use it.
func FormatPos(p definitions.Pos) string {
	if p.Line == 0 {
		return p.File
	}
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column)
}

// Sort returns the diagnostics in file and line order, without duplicates,
// so output is stable from run to run.
func Sort(ds []definitions.Diagnostic) []definitions.Diagnostic {
	out := slices.Clone(ds)
	slices.SortFunc(out, func(a, b definitions.Diagnostic) int {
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
