// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"encoding/json"
	"fmt"
	"github.com/openfjord/of-lang/cli/internal/model"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

// reporter writes answers as text for people or JSON for tools. Paths in
// them are shortened to the working folder.
type reporter struct {
	out  io.Writer
	json bool
	wd   string
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	return nil
}

func writeLines(w io.Writer, lines []string) error {
	if len(lines) == 0 {
		return nil
	}
	if _, err := io.WriteString(w, strings.Join(lines, "\n")+"\n"); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}

// shortenPath shortens a path to the working folder, so output reads the way
// the user typed the paths. A path outside the working folder stays as it is.
func (r reporter) shortenPath(path string) string {
	if path == "" || r.wd == "" {
		return path
	}
	rel, err := filepath.Rel(r.wd, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return path
	}
	return rel
}

// shortenDiagnosticPaths shortens the paths of diagnostics to the working
// folder.
func (r reporter) shortenDiagnosticPaths(ds []model.Diagnostic) []model.Diagnostic {
	out := slices.Clone(ds)
	for i := range out {
		out[i].Pos.File = r.shortenPath(out[i].Pos.File)
	}
	return out
}

func (r reporter) printDiagnostics(ds []model.Diagnostic) error {
	if r.json {
		if ds == nil {
			ds = []model.Diagnostic{}
		}
		return writeJSON(r.out, map[string]any{"problems": ds})
	}
	lines := make([]string, 0, len(ds)+1)
	for _, d := range ds {
		lines = append(lines, formatDiagnostic(d))
	}
	if len(ds) == 0 {
		lines = append(lines, "ok")
	}
	return writeLines(r.out, lines)
}

// alignRows lines up rows of cells: each column but the last is as wide as its
// widest cell, or as the column's minimum in mins, and then gap spaces.
func alignRows(rows [][]string, gap int, mins ...int) []string {
	var widths []int
	for _, row := range rows {
		for i, cell := range row {
			for len(widths) <= i {
				w := 0
				if len(widths) < len(mins) {
					w = mins[len(widths)]
				}
				widths = append(widths, w)
			}
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		var b strings.Builder
		for i, cell := range row {
			b.WriteString(cell)
			if i < len(row)-1 {
				b.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell)+gap))
			}
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	return out
}

// pluralize counts things: "1 test", "2 tests", or "none" for zero when none is
// set.
func pluralize(n int, one string, none string) string {
	switch {
	case n == 0 && none != "":
		return none
	case n == 1:
		return "1 " + one
	default:
		return fmt.Sprintf("%d %ss", n, one)
	}
}

// joinAnd joins words with commas and a last "and".
func joinAnd(words []string) string {
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	default:
		return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
	}
}

// defaultToEmpty gives an empty list for nil, so JSON shows [] and not null.
func defaultToEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// formatDiagnostic writes a diagnostic the way compilers do, so editors can
// jump to it: file:line:column, the message, then the rule it breaks.
func formatDiagnostic(d model.Diagnostic) string {
	msg := d.Message
	if d.Rule != "" {
		msg += " (" + d.Rule + ")"
	}
	if d.Warning {
		msg = "warning: " + msg
	}
	switch {
	case d.Pos.File == "":
		return msg
	case d.Pos.Line == 0:
		return d.Pos.File + ": " + msg
	}
	return fmt.Sprintf("%s:%d:%d: %s", d.Pos.File, d.Pos.Line, d.Pos.Column, msg)
}

// hasErrors reports whether any of the diagnostics is an error. A warning,
// which involves a future statement, does not make a command fail.
func hasErrors(ds []model.Diagnostic) bool {
	return slices.ContainsFunc(ds, func(d model.Diagnostic) bool { return !d.Warning })
}

// addArticle puts "a" or "an" before a word.
func addArticle(word string) string {
	if word != "" && strings.ContainsRune("AEIOUaeiou", rune(word[0])) {
		return "an " + word
	}
	return "a " + word
}
