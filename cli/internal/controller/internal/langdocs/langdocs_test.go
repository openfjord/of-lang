// SPDX-License-Identifier: Apache-2.0

package langdocs

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// repoRoot is the root of the repository, from this source file.
func repoRoot() string {
	_, self, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(self), "..", "..", "..", "..", "..")
}

// TestCopyMatchesTheSources fails while the embedded pages differ from the
// pages they are copied from. scripts/copy_docs.sh makes them the same.
func TestCopyMatchesTheSources(t *testing.T) {
	root := repoRoot()
	sources := map[string]string{"cheatsheet.md": filepath.Join(root, "language", "cheatsheet.md")}
	add := func(dir, into string) {
		matches, err := filepath.Glob(filepath.Join(root, dir, "*.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range matches {
			if filepath.Base(m) != "README.md" {
				sources[into+"/"+filepath.Base(m)] = m
			}
		}
	}
	add(filepath.Join("language", "reference"), "reference")
	add(filepath.Join("docs", "by-example"), "by-example")

	embedded := map[string]bool{}
	for _, f := range folders {
		entries, err := pages.ReadDir(filepath.ToSlash(filepath.Join("pages", f.dir)))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if !e.IsDir() {
				embedded[strings.TrimPrefix(filepath.ToSlash(filepath.Join(f.dir, e.Name())), "./")] = true
			}
		}
	}

	const fix = "; run scripts/copy_docs.sh"
	for name, src := range sources {
		want, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		got, err := pages.ReadFile("pages/" + name)
		if err != nil {
			t.Errorf("%s is not in the tool%s", name, fix)
			continue
		}
		if string(got) != string(want) {
			t.Errorf("%s differs from %s%s", name, src, fix)
		}
	}
	for name := range embedded {
		if _, ok := sources[name]; !ok {
			t.Errorf("%s is in the tool but no longer in the docs%s", name, fix)
		}
	}
}

// TestNamesAreUnique checks that each page has a name of its own, so that
// of-lang docs <page> finds one page.
func TestNamesAreUnique(t *testing.T) {
	all, err := Pages()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, p := range all {
		if other, ok := seen[p.Name]; ok {
			t.Errorf("two pages are named %s: in %s and in %s", p.Name, other, p.Group)
		}
		seen[p.Name] = p.Group
		if p.Title == "" {
			t.Errorf("%s has no title", p.Name)
		}
		if IsRuleID(p.Name) {
			t.Errorf("the page %s has a name like a rule's id", p.Name)
		}
	}
}

// TestEveryRuleIsFound checks that each rule of the reference is found by
// its id, with its page and its section.
func TestEveryRuleIsFound(t *testing.T) {
	all, err := Pages()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, p := range all {
		if p.Group != Reference {
			continue
		}
		for _, line := range strings.Split(p.Text, "\n") {
			rest, ok := strings.CutPrefix(line, "- **")
			if !ok {
				continue
			}
			id, _, ok := strings.Cut(rest, ".**")
			if !ok || !IsRuleID(id) {
				continue
			}
			n++
			r, found, err := FindRule(id)
			if err != nil || !found {
				t.Errorf("%s: not found (%v)", id, err)
				continue
			}
			if r.Page != p.Name || r.Section == "" || !strings.HasPrefix(r.Text, "- **"+id+".** ") {
				t.Errorf("%s: found as %+v", id, r)
			}
		}
	}
	if n < 100 {
		t.Errorf("found only %d rules", n)
	}
}
