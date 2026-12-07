// SPDX-License-Identifier: Apache-2.0

// Package rules runs the cases that test the numbered rules of the language
// reference. Each page of the reference has a folder of specs beside this
// package, one file for each rule; this package builds a case's package,
// runs the tool on it, and matches what it reports.
package rules

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/onsi/gomega/types"

	"github.com/openfjord/of-lang/cli/internal/controller"
	"github.com/openfjord/of-lang/cli/internal/operator"
)

const (
	// DefsPath is the file of definitions that most cases need alone.
	DefsPath = "defs/library.of.yaml"
	// ManifestPath is the manifest of a package.
	ManifestPath = "package.yaml"
)

// referenceDir is the folder of the reference, which words each rule. It is
// found from this file, so a folder of specs at any depth finds it.
func referenceDir() string {
	_, self, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(self), "..", "..", "..", "language", "reference")
}

// defaultManifest is the manifest of a case that has none of its own.
const defaultManifest = `
package: "@acme/library"
version: 0.1.0
authors:
  - Ana Lima <ana@acme.example>
rdfNamespace: library
`

// Rule is the text of a numbered rule, as its page of the reference words
// it, with links replaced by their text: "AC1: An action MUST have a
// `definition`." A spec names its rule with it, so the two never differ.
func Rule(id string) string {
	link := regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	marker := "- **" + id + ".** "
	pages, err := filepath.Glob(filepath.Join(referenceDir(), "*.md"))
	if err != nil || len(pages) == 0 {
		panic(fmt.Sprintf("read the reference in %s: %v", referenceDir(), err))
	}
	for _, page := range pages {
		data, err := os.ReadFile(page)
		if err != nil {
			panic(err)
		}
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			first, ok := strings.CutPrefix(line, marker)
			if !ok {
				continue
			}
			parts := []string{first}
			for _, next := range lines[i+1:] {
				more, indented := strings.CutPrefix(next, "  ")
				if !indented || strings.TrimSpace(more) == "" {
					break
				}
				parts = append(parts, strings.TrimSpace(more))
			}
			return id + ": " + link.ReplaceAllString(strings.Join(parts, " "), "$1")
		}
	}
	panic(fmt.Sprintf("rule %s is not in the reference", id))
}

// PackageFile is one file of the package that a case runs on. A path that ends
// in / is a folder with no files.
type PackageFile struct {
	path string
	text string
}

// File is a file of a case's package. Its text may be indented to sit with
// the code around it; see dedent.
func File(path, text string) PackageFile {
	return PackageFile{path: path, text: dedent(text)}
}

// dedent removes from a raw string what only serves the Go code around it:
// the newline after the opening backquote, the indentation before the
// closing one, and the indentation that all the lines share. A YAML file
// keeps its own indentation, which comes after the shared part.
func dedent(text string) string {
	lines := strings.Split(strings.TrimPrefix(text, "\n"), "\n")
	if strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	shared, found := "", false
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		if !found {
			shared, found = indent, true
			continue
		}
		for !strings.HasPrefix(indent, shared) {
			shared = shared[:len(shared)-1]
		}
	}
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		out = append(out, strings.TrimPrefix(line, shared))
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, "\n") + "\n"
}

// Package is the package that a case runs on.
type Package struct {
	files []PackageFile
}

// Pkg is a package of the given files. A package with no manifest, named
// package.yaml or package.yml, gets the default one.
func Pkg(files ...PackageFile) Package {
	for _, f := range files {
		if f.path == ManifestPath || f.path == "package.yml" {
			return Package{files: files}
		}
	}
	return Package{files: append([]PackageFile{File(ManifestPath, defaultManifest)}, files...)}
}

// Defs is a package whose only file, apart from the manifest, is
// defs/library.of.yaml.
func Defs(text string) Package {
	return Pkg(File(DefsPath, text))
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

// String is the problem as a spec expects it: the rule, the constraint or
// the test, and then the message.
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

// Outcome is what a command did with a case's package.
type Outcome struct {
	command  string
	code     int
	problems []problem
	pkg      Package
}

// Check runs check on a package.
func Check(ctx context.Context, p Package) Outcome {
	ginkgo.GinkgoHelper()
	return runCommand(ctx, p, "check")
}

// Test runs the tests of a package.
func Test(ctx context.Context, p Package) Outcome {
	ginkgo.GinkgoHelper()
	return runCommand(ctx, p, "test")
}

// Run runs a file of facts of a package, given by its path in the package.
func Run(ctx context.Context, p Package, path string) Outcome {
	ginkgo.GinkgoHelper()
	return runCommand(ctx, p, "run", path)
}

// runCommand writes a package to a temporary folder, runs a command on it
// with --format json, and reads the problems that it reports. An argument
// is a path in the package; with none, the command runs on the package.
func runCommand(ctx context.Context, p Package, command string, paths ...string) Outcome {
	ginkgo.GinkgoHelper()
	dir := writePackage(p)
	args := []string{"--format", "json", command}
	for _, path := range paths {
		args = append(args, filepath.Join(dir, path))
	}
	if len(paths) == 0 {
		args = append(args, dir)
	}
	var out, errOut bytes.Buffer
	code := operator.Run(ctx, args, strings.NewReader(""), &out, &errOut, "dev")
	gomega.Expect(errOut.String()).To(gomega.BeEmpty(), "of-lang %s wrote to stderr", strings.Join(args, " "))
	return Outcome{
		command:  strings.Join(append([]string{command}, paths...), " "),
		code:     code,
		problems: readProblems(out.Bytes(), dir),
		pkg:      p,
	}
}

// writePackage writes the files of a package to a temporary folder named
// library, so that a path such as ../org/package.yaml is a package next to
// it.
func writePackage(p Package) string {
	ginkgo.GinkgoHelper()
	dir := filepath.Join(ginkgo.GinkgoT().TempDir(), "library")
	gomega.Expect(os.MkdirAll(dir, 0o750)).To(gomega.Succeed())
	for _, f := range p.files {
		path := filepath.Join(dir, f.path)
		if strings.HasSuffix(f.path, "/") {
			gomega.Expect(os.MkdirAll(path, 0o750)).To(gomega.Succeed())
			continue
		}
		gomega.Expect(os.MkdirAll(filepath.Dir(path), 0o750)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(path, []byte(f.text), 0o600)).To(gomega.Succeed())
	}
	return dir
}

// jsonOutput is what check, run and test write with --format json, as far
// as a spec needs it.
type jsonOutput struct {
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

// readProblems reads the problems in the JSON output of a command on the
// package in dir. A message names a file of the package by its path in the
// package, and the folder that holds the package as "..".
func readProblems(out []byte, dir string) []problem {
	ginkgo.GinkgoHelper()
	var o jsonOutput
	gomega.Expect(json.Unmarshal(out, &o)).To(gomega.Succeed(), "the output is not JSON:\n%s", out)
	local := strings.NewReplacer(dir+string(filepath.Separator), "", filepath.Dir(dir), "..")
	place := func(j jsonProblem) (string, int) {
		if j.Pos.File == "" {
			return "", 0
		}
		abs, err := filepath.Abs(j.Pos.File)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		rel, err := filepath.Rel(dir, abs)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		return filepath.ToSlash(rel), j.Pos.Line
	}
	var ps []problem
	for _, j := range o.Problems {
		path, line := place(j)
		ps = append(ps, problem{rule: j.Rule, message: local.Replace(j.Message), file: path, line: line})
	}
	for _, r := range o.Rejected {
		ps = append(ps, problem{rejectedBy: r.Constraint, message: local.Replace(r.Message)})
	}
	for _, t := range o.Tests {
		for _, j := range t.Failures {
			path, line := place(j)
			p := problem{rule: j.Rule, message: local.Replace(j.Message), file: path, line: line}
			if p.rule == "" {
				p.test = t.Name
			}
			ps = append(ps, p)
		}
	}
	return ps
}

// Pass succeeds when the command passed and reported no problem.
func Pass() types.GomegaMatcher {
	return passMatcher{}
}

type passMatcher struct{}

func (passMatcher) Match(actual any) (bool, error) {
	o, ok := actual.(Outcome)
	if !ok {
		return false, fmt.Errorf("Pass expects an Outcome, not %T", actual)
	}
	return o.code == controller.ExitOK && len(o.problems) == 0, nil
}

func (passMatcher) FailureMessage(actual any) string {
	o, _ := actual.(Outcome)
	return fmt.Sprintf("%s: exit %d, want %d and no problem; the problems:\n%s",
		o.command, o.code, controller.ExitOK, list(o.problems))
}

func (passMatcher) NegatedFailureMessage(actual any) string {
	o, _ := actual.(Outcome)
	return fmt.Sprintf("%s: passed, want problems", o.command)
}

// BreakRule succeeds when the command reported exactly these problems, in
// this order, and the package breaks only the given rule:
//   - each line that a problem points at carries the mark "breaks RULE",
//     and each line with that mark has a problem;
//   - the problems all name one rule, or none.
func BreakRule(id string, problems ...string) types.GomegaMatcher {
	return breakMatcher{rule: id, want: problems}
}

type breakMatcher struct {
	rule string
	want []string
}

func (m breakMatcher) Match(actual any) (bool, error) {
	o, ok := actual.(Outcome)
	if !ok {
		return false, fmt.Errorf("BreakRule expects an Outcome, not %T", actual)
	}
	return len(m.faults(o)) == 0, nil
}

func (m breakMatcher) FailureMessage(actual any) string {
	o, _ := actual.(Outcome)
	return fmt.Sprintf("%s:\n%s", o.command, strings.Join(m.faults(o), "\n"))
}

func (m breakMatcher) NegatedFailureMessage(actual any) string {
	o, _ := actual.(Outcome)
	return fmt.Sprintf("%s: breaks %s, want it not to", o.command, m.rule)
}

// faults are the ways in which an Outcome differs from what the matcher
// wants; none when it matches.
func (m breakMatcher) faults(o Outcome) []string {
	var out []string
	if o.code != controller.ExitProblems {
		out = append(out, fmt.Sprintf("exit %d, want %d", o.code, controller.ExitProblems))
	}
	got := make([]string, 0, len(o.problems))
	for _, p := range o.problems {
		got = append(got, p.String())
	}
	// Matched this way round, the diff reads -want +got.
	same := gomega.BeComparableTo(got)
	if ok, err := same.Match(m.want); err != nil || !ok {
		out = append(out, "the problems differ: "+same.FailureMessage(m.want))
	}
	marks, hit := m.marked(o.pkg), map[string]bool{}
	for _, p := range o.problems {
		if p.line == 0 {
			continue
		}
		at := fmt.Sprintf("%s:%d", p.file, p.line)
		if !marks[at] {
			out = append(out, fmt.Sprintf("line %s has the problem %q and no mark # breaks %s", at, p.String(), m.rule))
		}
		hit[at] = true
	}
	for at := range marks {
		if !hit[at] {
			out = append(out, fmt.Sprintf("line %s has the mark # breaks %s and no problem", at, m.rule))
		}
	}
	rules := map[string]bool{}
	for _, p := range o.problems {
		rules[p.rule] = true
	}
	if len(rules) > 1 {
		out = append(out, "the problems name more than one rule:\n"+list(o.problems))
	}
	return out
}

// marked finds the lines of a package that carry the mark "breaks RULE", as
// file:line. The mark for CN1 is not the mark for CN10.
func (m breakMatcher) marked(p Package) map[string]bool {
	mark := regexp.MustCompile(`breaks ` + regexp.QuoteMeta(m.rule) + `\b`)
	out := map[string]bool{}
	for _, f := range p.files {
		for i, line := range strings.Split(f.text, "\n") {
			if mark.MatchString(line) {
				out[fmt.Sprintf("%s:%d", f.path, i+1)] = true
			}
		}
	}
	return out
}

// list writes problems one on each line, indented.
func list(ps []problem) string {
	var b strings.Builder
	for _, p := range ps {
		b.WriteString("  " + p.String() + "\n")
	}
	return b.String()
}
