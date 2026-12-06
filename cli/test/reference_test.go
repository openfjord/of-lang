// SPDX-License-Identifier: Apache-2.0

package test

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// update writes RULES.md again from the reference and the rule cases.
var update = flag.Bool("update", false, "write cli/RULES.md again")

const (
	referenceDir = "../../language/reference"
	cliDir       = ".."
	rulesPage    = "../RULES.md"
)

// unenforced lists the rules that the tool does not check, with the reason.
// A MUST rule that has no case that breaks it and no case that keeps it
// must be here.
var unenforced = map[string]string{
	"CN14": "partly unbuilt: the tool reports each violation one time with its message, but shows no explanation: not the facts that the match used, and not the conditions under `unless` that failed",
	"FD3":  "SHOULD: the tool accepts a field with both `optional: true` and a `default`",
	"FD8":  "SHOULD: the tool does not ask for a part with a `const` in each choice of a `oneOf` of objects",
	"FL16": "SHOULD and MAY: the tool does not check free-form text against ASD-STE100",
	"PK2":  "permission only: the author chooses the layout of the folders",
	"PK3":  "SHOULD: the tool does not check that a definition is in the file of its topic",
	"PK14": "unbuilt: the change report, which tells the smallest version step for a pending change",
}

// partly notes what the tool does not check of a rule that it checks.
var partly = map[string]string{
	"PD4":  "`check` checks the version with the change and the version without it; `test` runs the tests of the version with the change only",
	"PK16": "the tool checks the name of the lock file; it does not write the lock file or read the versions in it",
	"FC5":  "`check` of a package checks that each link names a fact of the file; the kind of the fact at each end is checked when the rules run, as in `check <facts.yaml>`, because a derivative can give a thing the kind",
}

// rule is one numbered rule of the reference.
type rule struct {
	id, page, level string
	// text is the rule as the reference words it, on one line, with the
	// targets of its links left out.
	text string
}

var (
	ruleStart = regexp.MustCompile(`(?m)^- \*\*([A-Z]{2}[0-9]+)\.\*\*`)
	link      = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
)

// referenceRules reads the numbered rules of the reference, in the order of
// their pages and of each page.
func referenceRules(t *testing.T) []rule {
	t.Helper()
	pages, err := filepath.Glob(filepath.Join(referenceDir, "*.md"))
	if err != nil || len(pages) == 0 {
		t.Fatalf("read the reference: %v", err)
	}
	var out []rule
	for _, page := range pages {
		data, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		starts := ruleStart.FindAllStringSubmatchIndex(text, -1)
		for i, s := range starts {
			end := len(text)
			if i+1 < len(starts) {
				end = starts[i+1][0]
			}
			body := text[s[1]:end]
			// The rule ends at the first line that is not part of the item.
			if j := regexp.MustCompile(`\n\n[^ ]`).FindStringIndex(body); j != nil {
				body = body[:j[0]]
			}
			level := "—"
			for _, l := range []string{"MUST", "SHOULD", "MAY"} {
				if strings.Contains(body, l) {
					level = l
					break
				}
			}
			plain := strings.Join(strings.Fields(link.ReplaceAllString(body, "$1")), " ")
			out = append(out, rule{id: text[s[2]:s[3]], page: filepath.Base(page), level: level, text: plain})
		}
	}
	return out
}

// enforcedIn finds the Go files of the tool that name each rule.
func enforcedIn(t *testing.T) map[string][]string {
	t.Helper()
	code := regexp.MustCompile(`["(]([A-Z]{2}[0-9]+)[)"]`)
	out := map[string][]string{}
	err := filepath.WalkDir(cliDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(cliDir, path)
		for _, m := range code.FindAllStringSubmatch(string(data), -1) {
			if !slices.Contains(out[m[1]], rel) {
				out[m[1]] = append(out[m[1]], rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, files := range out {
		slices.Sort(files)
	}
	return out
}

// Each rule of the reference has a case that breaks it and a case that
// keeps it, or a reason why the tool does not check it; and RULES.md
// tells this for each rule.
func TestEveryRuleHasTests(t *testing.T) {
	t.Parallel()
	rules := referenceRules(t)
	known := map[string]bool{}
	for _, r := range rules {
		known[r.id] = true
	}
	broken, kept := map[string]int{}, map[string]int{}
	for _, c := range readRuleCases(t) {
		if !known[c.rule] {
			t.Errorf("%s is for %s, which the reference does not have", c.path, c.rule)
		}
		if len(c.want) == 0 {
			kept[c.rule]++
		} else {
			broken[c.rule]++
		}
	}
	for id := range unenforced {
		if !known[id] {
			t.Errorf("unenforced lists %s, which the reference does not have", id)
		}
		if broken[id] > 0 {
			t.Errorf("unenforced lists %s, but a case breaks it; take it out of unenforced", id)
		}
	}
	for id := range partly {
		if !known[id] {
			t.Errorf("partly lists %s, which the reference does not have", id)
		}
	}
	for _, r := range rules {
		_, skip := unenforced[r.id]
		switch {
		case skip:
		case r.level == "MUST" && (broken[r.id] == 0 || kept[r.id] == 0):
			t.Errorf("%s (%s) is a MUST rule with %d cases that break it and %d that keep it; give it one of each in rules/, or list it in unenforced", r.id, r.page, broken[r.id], kept[r.id])
		case broken[r.id]+kept[r.id] == 0:
			t.Errorf("%s (%s) has no case; give it one in rules/, or list it in unenforced", r.id, r.page)
		}
	}
	page := rulesTable(rules, enforcedIn(t), broken, kept)
	if *update {
		if err := os.WriteFile(rulesPage, []byte(page), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	data, err := os.ReadFile(rulesPage)
	if err != nil || string(data) != page {
		t.Errorf("cli/RULES.md is not up to date; write it again with: go test ./test -run TestEveryRuleHasTests -update")
	}
}

func rulesTable(rules []rule, code map[string][]string, broken, kept map[string]int) string {
	var b strings.Builder
	b.WriteString(`# The rules and their tests

<!-- Written by: go test ./test -run TestEveryRuleHasTests -update -->

This page tells, for each numbered rule of the
[reference](../language/README.md#reference), where the tool checks it and
how many cases of ` + "`TestRules`" + ` break it and keep it. The cases are in
` + "`test/rules/`" + `, one folder for each page. A rule that the tool does not check
has the reason in the last column, and a rule that the tool checks only in
part says what it leaves out; both come from ` + "`unenforced`" + ` and
` + "`partly`" + ` in ` + "`test/reference_test.go`" + `.

` + "`TestEveryRuleHasTests`" + ` fails when a MUST rule has no case that
breaks it and no case that keeps it, and is not in ` + "`unenforced`" + `,
or when this page is not up to date.

| Rule | Page | Level | Checked in | Breaks | Keeps | Note |
|---|---|---|---|---|---|---|
`)
	count := func(n int) string {
		if n == 0 {
			return "—"
		}
		return strconv.Itoa(n)
	}
	for _, r := range rules {
		files := "—"
		if fs := code[r.id]; len(fs) > 0 {
			files = "`" + strings.Join(fs, "`, `") + "`"
		}
		fmt.Fprintf(&b, "| %s | [%s](../language/reference/%s) | %s | %s | %s | %s | %s |\n",
			r.id, strings.TrimSuffix(r.page, ".md"), r.page, r.level, files, count(broken[r.id]), count(kept[r.id]), note(r.id))
	}
	return b.String()
}

// note is what RULES.md says of a rule that the tool does not check, or
// checks only in part.
func note(id string) string {
	if why, ok := unenforced[id]; ok {
		return "Not checked: " + why
	}
	if what, ok := partly[id]; ok {
		return "Checked in part: " + what
	}
	return ""
}

// quoteOf is the top of a case file: the rule, its page, and its text,
// wrapped.
func quoteOf(r rule) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s (language/reference/%s):\n", r.id, r.page)
	line := "#"
	for _, w := range strings.Fields(r.text) {
		if len(line)+1+len(w) > 76 && line != "#" {
			b.WriteString(line + "\n")
			line = "#"
		}
		line += " " + w
	}
	b.WriteString(line + "\n")
	return b.String()
}

// Each case file starts with the text of its rule, as the reference words
// it now.
func TestCasesQuoteTheirRule(t *testing.T) {
	t.Parallel()
	byID := map[string]rule{}
	for _, r := range referenceRules(t) {
		byID[r.id] = r
	}
	for _, c := range readRuleCases(t) {
		r, ok := byID[c.rule]
		if !ok {
			continue
		}
		want := quoteOf(r)
		if c.quote == want {
			continue
		}
		if !*update {
			t.Errorf("%s does not start with the text of %s; write it again with: go test ./test -run TestCasesQuoteTheirRule -update", c.path, c.rule)
			continue
		}
		data, err := os.ReadFile(c.path)
		if err != nil {
			t.Fatal(err)
		}
		rest := strings.TrimLeft(strings.TrimPrefix(string(data), c.quote), "\n")
		if err := os.WriteFile(c.path, []byte(want+"\n"+rest), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
