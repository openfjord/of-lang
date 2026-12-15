// SPDX-License-Identifier: Apache-2.0

// Package langdocs holds the language's documentation, embedded in the
// binary for of-lang docs: the cheat sheet, the pages of the reference and
// the pages of the language by example. scripts/copy_docs.sh copies them
// into pages/ from language/ and docs/by-example/; a test fails while the
// copy differs from them.
package langdocs

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
)

//go:embed pages
var pages embed.FS

// The groups of pages, in the order that the list shows them.
const (
	Cheatsheet = "cheat sheet"
	Reference  = "reference"
	ByExample  = "by example"
)

// Page is one page of the documentation. Text is the page without its front
// matter.
type Page struct {
	Name  string `json:"name"`
	Group string `json:"group"`
	Title string `json:"title"`
	Text  string `json:"text,omitempty"`
}

// Rule is one numbered rule of the reference, such as FL22. Section is the
// heading of the part of the page that holds it.
type Rule struct {
	ID      string `json:"id"`
	Page    string `json:"page"`
	Section string `json:"section"`
	Text    string `json:"text"`
}

// Line is one line of a page that holds the text that --find looks for.
// Number counts from 1, in the page as Text gives it.
type Line struct {
	Page   string `json:"page"`
	Number int    `json:"line"`
	Text   string `json:"text"`
}

// folders maps each folder of pages/ to its group.
var folders = []struct{ dir, group string }{
	{".", Cheatsheet},
	{"reference", Reference},
	{"by-example", ByExample},
}

// Pages returns every page, in the order of the list: the cheat sheet, then
// the reference, then the language by example, each by name.
func Pages() ([]Page, error) {
	var all []Page
	for _, f := range folders {
		entries, err := fs.ReadDir(pages, path.Join("pages", f.dir))
		if err != nil {
			return nil, fmt.Errorf("read the embedded docs: %w", err)
		}
		var names []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, n := range names {
			data, err := fs.ReadFile(pages, path.Join("pages", f.dir, n))
			if err != nil {
				return nil, fmt.Errorf("read the embedded docs: %w", err)
			}
			text := stripFrontMatter(string(data))
			all = append(all, Page{
				Name:  strings.TrimSuffix(n, ".md"),
				Group: f.group,
				Title: title(text),
				Text:  text,
			})
		}
	}
	return all, nil
}

// FindPage returns the page with the name, and whether there is one.
func FindPage(name string) (Page, bool, error) {
	all, err := Pages()
	if err != nil {
		return Page{}, false, err
	}
	for _, p := range all {
		if p.Name == name {
			return p, true, nil
		}
	}
	return Page{}, false, nil
}

// ruleID is the form of a rule's id, such as FL22.
var ruleID = regexp.MustCompile(`^[A-Z]+[0-9]+[a-z]?$`)

// IsRuleID says whether a name has the form of a rule's id.
func IsRuleID(name string) bool {
	return ruleID.MatchString(name)
}

// FindRule returns the rule with the id, and whether the reference has it.
// The rule is its item of the list: the line that starts with its id, and
// the indented lines after it.
func FindRule(id string) (Rule, bool, error) {
	all, err := Pages()
	if err != nil {
		return Rule{}, false, err
	}
	marker := "- **" + id + ".** "
	for _, p := range all {
		if p.Group != Reference {
			continue
		}
		section := ""
		inCode := false
		lines := strings.Split(p.Text, "\n")
		for i, line := range lines {
			if strings.HasPrefix(line, "```") {
				inCode = !inCode
				continue
			}
			if inCode {
				continue
			}
			if strings.HasPrefix(line, "#") {
				section = strings.TrimSpace(strings.TrimLeft(line, "#"))
				continue
			}
			if !strings.HasPrefix(line, marker) {
				continue
			}
			text := []string{line}
			for _, next := range lines[i+1:] {
				if !strings.HasPrefix(next, "  ") || strings.TrimSpace(next) == "" {
					break
				}
				text = append(text, next)
			}
			return Rule{ID: id, Page: p.Name, Section: section, Text: strings.Join(text, "\n")}, true, nil
		}
	}
	return Rule{}, false, nil
}

// Find returns each line of each page that holds the text, in any case.
func Find(text string) ([]Line, error) {
	all, err := Pages()
	if err != nil {
		return nil, err
	}
	want := strings.ToLower(text)
	var found []Line
	for _, p := range all {
		for i, line := range strings.Split(p.Text, "\n") {
			if strings.Contains(strings.ToLower(line), want) {
				found = append(found, Line{Page: p.Name, Number: i + 1, Text: line})
			}
		}
	}
	return found, nil
}

// stripFrontMatter removes the block between two lines of --- at the start
// of a page, which the site uses for the page's title.
func stripFrontMatter(text string) string {
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return text
	}
	_, after, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return text
	}
	return strings.TrimLeft(after, "\n")
}

// title is the text of the first heading of a page.
func title(text string) string {
	inCode := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "```") {
			inCode = !inCode
		}
		if h, ok := strings.CutPrefix(line, "# "); ok && !inCode {
			return strings.TrimSpace(h)
		}
	}
	return ""
}
