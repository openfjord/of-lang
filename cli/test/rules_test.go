// SPDX-License-Identifier: Apache-2.0

package test

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/openfjord/of-lang/cli/internal/controller"
)

// showRules logs the output of each rule case, to help write the problems
// that the case expects.
var showRules = flag.Bool("rules.show", false, "log the JSON output of each rule case")

// casesDir holds the rule cases: one folder for each page of the reference,
// one file for each case.
const casesDir = "rules"

// defaultManifest is the manifest of a case that has none of its own.
const defaultManifest = `package: "@acme/library"
version: 0.1.0
authors:
  - Ana Lima <ana@acme.example>
rdfNamespace: library
`

// ruleCase is one test of a numbered rule of the reference: a small package
// and a command to run on it. A case that breaks the rule expects the exit
// code for problems and the exact problems; a case that keeps the rule
// expects the package to pass.
type ruleCase struct {
	rule, name, path string
	// what says what the case does.
	what string
	// quote is the text of the rule, at the top of the file.
	quote string
	// command is the command and its arguments; an argument with a / is a
	// path in the package, and a command with no argument runs on the
	// package.
	command string
	// want is each problem that the command must report, as problem.String
	// writes it, in the order of the output; empty when the case keeps the
	// rule.
	want []string
	// files are the files of the package, by their paths in it. A path
	// that ends in / is a folder with no files.
	files map[string]string
}

// readRuleCase reads a case: a header, then each file after a line
// -- path --. The header starts with the text of the rule, on lines that
// start with #. Then it has rule, case and command, and either passes or
// fails with and, on the lines under it, each problem.
func readRuleCase(path string) (ruleCase, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ruleCase{}, err
	}
	c := ruleCase{
		name:  strings.TrimSuffix(filepath.Base(path), ".txtar"),
		path:  path,
		files: map[string]string{},
	}
	file, passes, fails := "", false, false
	for _, line := range strings.SplitAfter(string(data), "\n") {
		if f, ok := strings.CutPrefix(strings.TrimRight(line, "\n"), "-- "); ok && strings.HasSuffix(f, " --") {
			file = strings.TrimSuffix(f, " --")
			c.files[file] = ""
			continue
		}
		if file != "" {
			c.files[file] += line
			continue
		}
		if strings.HasPrefix(line, "#") {
			c.quote += line
			continue
		}
		if p, ok := strings.CutPrefix(strings.TrimRight(line, "\n"), "  "); ok && fails {
			c.want = append(c.want, p)
			continue
		}
		key, value, found := strings.Cut(strings.TrimSpace(line), ": ")
		switch trimmed := strings.TrimSpace(line); {
		case trimmed == "":
		case trimmed == "passes":
			passes = true
		case trimmed == "fails with:":
			fails = true
		case !found:
			return c, fmt.Errorf("%s: %q is not key: value", path, line)
		case key == "rule":
			c.rule = value
		case key == "case":
			c.what = value
		case key == "command":
			c.command = value
		default:
			return c, fmt.Errorf("%s: unknown key %s", path, key)
		}
	}
	switch {
	case c.rule == "" || c.what == "" || c.command == "":
		return c, fmt.Errorf("%s: a case needs rule, case and command", path)
	case passes == fails:
		return c, fmt.Errorf("%s: a case either passes or fails with problems", path)
	case fails && len(c.want) == 0:
		return c, fmt.Errorf("%s: fails with needs a problem on each line under it, indented by two spaces", path)
	}
	// The blank line before a file marker separates the files; it is not
	// part of the file before it.
	for f, text := range c.files {
		if strings.HasSuffix(f, "/") || strings.TrimSpace(text) == "" {
			c.files[f] = ""
			continue
		}
		c.files[f] = strings.TrimRight(text, "\n") + "\n"
	}
	_, yaml := c.files["package.yaml"]
	_, yml := c.files["package.yml"]
	if !yaml && !yml {
		c.files["package.yaml"] = defaultManifest
	}
	return c, nil
}

// readRuleCases reads every case, in the order of their folders and names.
func readRuleCases(t *testing.T) []ruleCase {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(casesDir, "*", "*.txtar"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("read the rule cases: %v", err)
	}
	out := make([]ruleCase, 0, len(paths))
	for _, p := range paths {
		c, err := readRuleCase(p)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	return out
}

// writeCase writes the files of a case to a temporary folder named library,
// so that a path such as ../org/package.yaml is a package next to it.
func writeCase(t *testing.T, c ruleCase) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "library")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for name, text := range c.files {
		path := filepath.Join(dir, name)
		if strings.HasSuffix(name, "/") {
			if err := os.MkdirAll(path, 0o750); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// problem is one problem that a command reports: a problem with a rule of
// the reference, a constraint that rejects facts, or a test that fails.
type problem struct {
	// rule is the rule that the problem names; "" for none.
	rule string
	// rejectedBy is the constraint that rejects the facts.
	rejectedBy string
	// test is the test that fails.
	test    string
	message string
	// file is the path of the file in the package, and line its line; ""
	// when the problem has no place, and 0 when it is about the whole file.
	file string
	line int
}

// String is the problem as a case lists it: the rule, the constraint or the
// test, and then the message.
func (p problem) String() string {
	switch {
	case p.rule != "":
		return p.rule + ": " + p.message
	case p.rejectedBy != "":
		return "rejected by " + p.rejectedBy + ": " + p.message
	case p.test != "":
		return "test " + p.test + ": " + p.message
	default:
		return "problem: " + p.message
	}
}

// output is what check, run and test write with --format json, as far as a
// rule case needs it.
type output struct {
	Problems []jsonProblem `json:"problems"`
	Rejected []struct {
		Constraint string `json:"constraint"`
		Message    string `json:"message"`
	} `json:"rejected"`
	Tests []struct {
		Name     string        `json:"name"`
		Failures []jsonProblem `json:"failures"`
	} `json:"tests"`
}

type jsonProblem struct {
	Pos struct {
		File string `json:"file"`
		Line int    `json:"line"`
	} `json:"pos"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// runCase runs the command of a case on its package, written to dir, and
// reads the problems that it reports.
func runCase(t *testing.T, c ruleCase, dir string) (int, []problem, string) {
	t.Helper()
	args := strings.Fields(c.command)
	for i, a := range args[1:] {
		if strings.Contains(a, "/") {
			args[i+1] = filepath.Join(dir, a)
		}
	}
	if len(args) == 1 {
		args = append(args, dir)
	}
	code, out := runTool(t, append([]string{"--format", "json"}, args...)...)
	var o output
	if err := json.Unmarshal([]byte(out), &o); err != nil {
		t.Fatalf("%s: %s: the output is not JSON: %v\n%s", c.path, c.command, err, out)
	}
	// A message names a file of the package by its path in the package, and
	// the folder that holds the package as ..
	local := strings.NewReplacer(dir+string(filepath.Separator), "", filepath.Dir(dir), "..")
	place := func(j jsonProblem) (string, int) {
		if j.Pos.File == "" {
			return "", 0
		}
		abs := j.Pos.File
		if !filepath.IsAbs(abs) {
			wd, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			abs = filepath.Join(wd, abs)
		}
		rel, err := filepath.Rel(dir, abs)
		if err != nil {
			t.Fatal(err)
		}
		return filepath.ToSlash(rel), j.Pos.Line
	}
	var ps []problem
	for _, j := range o.Problems {
		file, line := place(j)
		ps = append(ps, problem{rule: j.Rule, message: local.Replace(j.Message), file: file, line: line})
	}
	for _, r := range o.Rejected {
		ps = append(ps, problem{rejectedBy: r.Constraint, message: local.Replace(r.Message)})
	}
	for _, tc := range o.Tests {
		for _, j := range tc.Failures {
			file, line := place(j)
			p := problem{rule: j.Rule, message: local.Replace(j.Message), file: file, line: line}
			if p.rule == "" {
				p.test = tc.Name
			}
			ps = append(ps, p)
		}
	}
	return code, ps, out
}

// marked finds the lines of a case that carry the mark "breaks RULE", as
// file:line.
func marked(c ruleCase) map[string]bool {
	out := map[string]bool{}
	for name, text := range c.files {
		for i, line := range strings.Split(text, "\n") {
			if strings.Contains(line, "breaks "+c.rule) {
				out[fmt.Sprintf("%s:%d", name, i+1)] = true
			}
		}
	}
	return out
}

func TestRules(t *testing.T) {
	t.Parallel()
	for _, c := range readRuleCases(t) {
		t.Run(strings.TrimSuffix(strings.TrimPrefix(filepath.ToSlash(c.path), casesDir+"/"), ".txtar"), func(t *testing.T) {
			t.Parallel()
			dir := writeCase(t, c)
			code, ps, out := runCase(t, c, dir)
			if *showRules {
				t.Logf("output:\n%s", out)
			}
			got := make([]string, 0, len(ps))
			for _, p := range ps {
				got = append(got, p.String())
			}
			if len(c.want) == 0 {
				if code != controller.ExitOK || len(got) > 0 {
					t.Errorf("%s: %s: exit %d, want %d and no problem; the problems:\n  %s", c.path, c.command, code, controller.ExitOK, strings.Join(got, "\n  "))
				}
				return
			}
			if code != controller.ExitProblems || !slices.Equal(got, c.want) {
				t.Errorf("%s: %s: exit %d, want %d; the problems:\n  %s\nwant:\n  %s", c.path, c.command, code, controller.ExitProblems, strings.Join(got, "\n  "), strings.Join(c.want, "\n  "))
			}
			// Each line that a problem points at is marked, and each marked
			// line has a problem.
			marks, hit := marked(c), map[string]bool{}
			for _, p := range ps {
				if p.line == 0 {
					continue
				}
				at := fmt.Sprintf("%s:%d", p.file, p.line)
				if !marks[at] {
					t.Errorf("%s: %s: line %s has the problem %q and no mark # breaks %s", c.path, c.command, at, p.String(), c.rule)
				}
				hit[at] = true
			}
			for at := range marks {
				if !hit[at] {
					t.Errorf("%s: %s: line %s has the mark # breaks %s and no problem", c.path, c.command, at, c.rule)
				}
			}
			// A failing case breaks only its rule: its problems all name one
			// rule, or none.
			codes := map[string]bool{}
			for _, p := range ps {
				codes[p.rule] = true
			}
			if len(codes) > 1 {
				t.Errorf("%s: %s: the problems name more than one rule:\n  %s", c.path, c.command, strings.Join(got, "\n  "))
			}
		})
	}
}
