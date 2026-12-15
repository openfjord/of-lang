// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/controller/internal/langdocs"
)

// DocsArgs is what docs takes: a page or the id of a rule, or the text to
// find; or nothing, for the list of pages.
type DocsArgs struct {
	Name string
	Find string
}

// Docs prints the language's documentation that the tool embeds: the list
// of pages, one page, one rule, or the lines that hold a text. It needs no
// package.
func Docs(e Env, _ context.Context, c DocsArgs) (int, error) {
	switch {
	case c.Name != "" && c.Find != "":
		return ExitBroken, errors.New("docs takes a page, a rule or --find, not more than one")
	case c.Find != "":
		lines, err := langdocs.Find(c.Find)
		if err != nil {
			return ExitBroken, err
		}
		return ExitOK, printFound(e, c.Find, lines)
	case c.Name == "":
		all, err := langdocs.Pages()
		if err != nil {
			return ExitBroken, err
		}
		return ExitOK, printPageList(e, all)
	case langdocs.IsRuleID(c.Name):
		r, ok, err := langdocs.FindRule(c.Name)
		if err != nil {
			return ExitBroken, err
		}
		if !ok {
			return ExitBroken, fmt.Errorf("the reference has no rule %s", c.Name)
		}
		if e.JSON {
			return ExitOK, writeJSON(e.Out, r)
		}
		_, err = fmt.Fprintf(e.Out, "%s, in %s: %s\n\n%s\n", r.ID, r.Page, r.Section, r.Text)
		return ExitOK, err
	default:
		p, ok, err := langdocs.FindPage(c.Name)
		if err != nil {
			return ExitBroken, err
		}
		if !ok {
			return ExitBroken, fmt.Errorf("no page is named %s; of-lang docs lists the pages", c.Name)
		}
		if e.JSON {
			return ExitOK, writeJSON(e.Out, p)
		}
		_, err = io.WriteString(e.Out, p.Text)
		return ExitOK, err
	}
}

// printPageList prints each page by group, with its title.
func printPageList(e Env, all []langdocs.Page) error {
	if e.JSON {
		list := make([]langdocs.Page, 0, len(all))
		for _, p := range all {
			p.Text = ""
			list = append(list, p)
		}
		return writeJSON(e.Out, map[string]any{"pages": list})
	}
	width := 0
	for _, p := range all {
		width = max(width, len(p.Name)+2)
	}
	var out []string
	group := ""
	var rows [][]string
	flush := func() {
		out = append(out, alignRows(rows, 2, width)...)
		rows = nil
	}
	for _, p := range all {
		if p.Group != group {
			if group != "" {
				flush()
				out = append(out, "")
			}
			group = p.Group
			out = append(out, strings.ToUpper(group[:1])+group[1:]+":")
		}
		rows = append(rows, []string{"  " + p.Name, p.Title})
	}
	flush()
	out = append(out, "", "of-lang docs <page> shows a page; of-lang docs <rule>, such as FL22, a rule.")
	return writeLines(e.Out, out)
}

// printFound prints each line that holds the text, after its page and its
// line number.
func printFound(e Env, text string, lines []langdocs.Line) error {
	if e.JSON {
		return writeJSON(e.Out, map[string]any{"lines": defaultToEmpty(lines)})
	}
	if len(lines) == 0 {
		return writeLines(e.Out, []string{fmt.Sprintf("No page holds %q.", text)})
	}
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, fmt.Sprintf("%s:%d: %s", l.Page, l.Number, strings.TrimSpace(l.Text)))
	}
	return writeLines(e.Out, out)
}
