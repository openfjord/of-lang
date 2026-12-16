// SPDX-License-Identifier: Apache-2.0

// Package rules has the helpers for the rule specs. Each page of
// language/reference/ has a folder of specs next to this package, with one
// file per rule. A spec builds a small of-lang package, runs of-lang on it,
// and checks the problems that it reports.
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
	"slices"
	"strings"

	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/onsi/gomega/types"

	"github.com/openfjord/of-lang/cli/internal/controller"
	"github.com/openfjord/of-lang/cli/internal/operator"
)

const (
	// DefsPath is the path of the definitions file. Most specs need only
	// this file.
	DefsPath = "defs/library.of.yaml"
	// ManifestPath is the path of the package manifest.
	ManifestPath = "package.of.yaml"
)

// referenceDir returns the folder that holds the reference. The path is
// relative to this source file, so specs in any folder can find it.
func referenceDir() string {
	_, self, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(self), "..", "..", "..", "language", "reference")
}

// defaultManifest is the manifest that a package gets when a spec does not
// give one.
const defaultManifest = `
package: "@acme/library"
version: 0.1.0
authors:
  - Ana Lima <ana@acme.example>
rdfNamespace: library
`

// Rule returns the ID and text of a rule, as the reference writes it, with
// Markdown links replaced by their text. For example, Rule("AC1") returns
// "AC1: An action MUST have a `definition`." Specs use it as their name, so
// the name always matches the reference.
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

// PackageFile is one file of a package. A path that ends in / is an empty
// folder.
type PackageFile struct {
	path string
	text string
}

// File returns a package file. The text can be indented to match the Go
// code around it; File removes that indentation (see dedent).
func File(path, text string) PackageFile {
	return PackageFile{path: path, text: dedent(text)}
}

// dedent removes the parts of a raw string that are there only to format
// the Go code: the newline after the opening backquote, the indentation
// before the closing backquote, and the indentation that all lines share.
// Any indentation past that is kept, so YAML nesting is not changed.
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

// Package is a small of-lang package that a spec runs the tool on.
type Package struct {
	files []PackageFile
	// noReadme is true when the package and the packages next to it get no
	// README.md unless a spec gives one.
	noReadme bool
}

// OmitReadme returns the package without the README.md that each package
// gets when a spec does not give one (PK19).
func OmitReadme(p Package) Package {
	return Package{files: p.files, noReadme: true}
}

// Pkg returns a package with the given files. If none of them is a manifest
// (package.of.yaml or package.of.yml) or has an old name of the manifest
// (package.yaml or package.yml), Pkg adds the default manifest.
func Pkg(files ...PackageFile) Package {
	for _, f := range files {
		if slices.Contains([]string{ManifestPath, "package.of.yml", "package.yaml", "package.yml"}, f.path) {
			return Package{files: files}
		}
	}
	return Package{files: append([]PackageFile{File(ManifestPath, defaultManifest)}, files...)}
}

// Defs returns a package with one file, defs/library.of.yaml, and the
// default manifest.
func Defs(text string) Package {
	return Pkg(File(DefsPath, text))
}

// problem is one problem that the tool reports: a broken rule, facts that a
// constraint rejects, or a failed test.
type problem struct {
	// rule is the ID of the broken rule, or "" if there is none.
	rule string
	// rejectedBy is the name of the constraint that rejected the facts.
	rejectedBy string
	// test is the name of the failed test.
	test    string
	message string
	// warning is true when the tool reports the problem as a warning: it
	// involves a future statement.
	warning bool
	// file and line say where the problem is: the path of the file inside
	// the package, and the line number. file is "" when the problem is not
	// in a file. line is 0 when the problem is about the whole file.
	file string
	line int
}

// String writes the problem the way specs expect it: "AC1: message",
// "rejected by NAME: message" or "test NAME: message". A warning starts with
// "warning ".
func (p problem) String() string {
	if p.warning {
		q := p
		q.warning = false
		return "warning " + q.String()
	}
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

// Outcome is the result of running the tool on a package: the command, its
// exit code, and the problems that it reported.
type Outcome struct {
	command  string
	code     int
	problems []problem
	pkg      Package
}

// Check runs "of-lang check" on a package.
func Check(ctx context.Context, p Package) Outcome {
	ginkgo.GinkgoHelper()
	return runCommand(ctx, p, "check")
}

// Test runs "of-lang test" on a package.
func Test(ctx context.Context, p Package) Outcome {
	ginkgo.GinkgoHelper()
	return runCommand(ctx, p, "test")
}

// Run runs "of-lang run" on one file of facts in a package. path is the
// path of that file inside the package.
func Run(ctx context.Context, p Package, path string) Outcome {
	ginkgo.GinkgoHelper()
	return runCommand(ctx, p, "run", path)
}

// runCommand writes the package to a temporary folder, runs an of-lang
// command on it with --format json, and returns the problems that it
// reports. paths are files inside the package. With no paths, the command
// runs on the whole package.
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

// writePackage writes a package to a new temporary folder named library and
// returns its path. A file with a path such as ../org/package.of.yaml is
// written next to that folder, as a second package. Each package that has
// no README.md gets a short one (PK19), unless OmitReadme made p.
func writePackage(p Package) string {
	ginkgo.GinkgoHelper()
	dir := filepath.Join(ginkgo.GinkgoT().TempDir(), "library")
	gomega.Expect(os.MkdirAll(dir, 0o750)).To(gomega.Succeed())
	for _, f := range addReadmes(p) {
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

// addReadmes returns the files of a package, with a README.md next to
// each manifest that has none, unless OmitReadme made p.
func addReadmes(p Package) []PackageFile {
	if p.noReadme {
		return p.files
	}
	given := map[string]bool{}
	for _, f := range p.files {
		given[f.path] = true
	}
	files := slices.Clone(p.files)
	for _, f := range p.files {
		if name := filepath.Base(f.path); name != ManifestPath && name != "package.of.yml" {
			continue
		}
		readme := filepath.Join(filepath.Dir(f.path), "README.md")
		if !given[readme] {
			given[readme] = true
			files = append(files, File(readme, "# A package of a spec\n"))
		}
	}
	return files
}

// jsonOutput is the part of the --format json output of check, run and test
// that the specs read.
type jsonOutput struct {
	Problems []jsonProblem `json:"problems"`
	Rejected []struct {
		Constraint string `json:"constraint"`
		Message    string `json:"message"`
		Warning    bool   `json:"warning"`
	} `json:"rejected"`
	Tests []struct {
		Name     string        `json:"name"`
		Failures []jsonProblem `json:"failures"`
		Future   bool          `json:"future"`
	} `json:"tests"`
}

type jsonProblem struct {
	Pos struct {
		File string `json:"file"`
		Line int    `json:"line"`
	} `json:"pos"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
	Warning bool   `json:"warning"`
}

// readProblems reads the problems from the JSON output of a command that ran
// on the package in dir. It changes the paths in messages to what specs
// expect: a file of the package by its path inside the package, and the
// folder around the package as "..".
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
		ps = append(ps, problem{rule: j.Rule, message: local.Replace(j.Message), warning: j.Warning, file: path, line: line})
	}
	for _, r := range o.Rejected {
		ps = append(ps, problem{rejectedBy: r.Constraint, message: local.Replace(r.Message), warning: r.Warning})
	}
	for _, t := range o.Tests {
		for _, j := range t.Failures {
			path, line := place(j)
			p := problem{rule: j.Rule, message: local.Replace(j.Message), warning: t.Future, file: path, line: line}
			if p.rule == "" {
				p.test = t.Name
			}
			ps = append(ps, p)
		}
	}
	return ps
}

// Pass succeeds when the command exits with no error and reports no
// problems.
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

// Warn succeeds when the command exits with no error and reports exactly the
// given problems, in the given order, each as a warning. It also checks that
// every line with a problem has a "# warns" comment, and every line with that
// comment has a problem.
func Warn(problems ...string) types.GomegaMatcher {
	return warnMatcher{want: problems}
}

type warnMatcher struct {
	want []string
}

func (m warnMatcher) Match(actual any) (bool, error) {
	o, ok := actual.(Outcome)
	if !ok {
		return false, fmt.Errorf("Warn expects an Outcome, not %T", actual)
	}
	return len(m.faults(o)) == 0, nil
}

func (m warnMatcher) FailureMessage(actual any) string {
	o, _ := actual.(Outcome)
	return fmt.Sprintf("%s:\n%s", o.command, strings.Join(m.faults(o), "\n"))
}

func (m warnMatcher) NegatedFailureMessage(actual any) string {
	o, _ := actual.(Outcome)
	return fmt.Sprintf("%s: warns, want it not to", o.command)
}

func (m warnMatcher) faults(o Outcome) []string {
	var out []string
	if o.code != controller.ExitOK {
		out = append(out, fmt.Sprintf("exit %d, want %d", o.code, controller.ExitOK))
	}
	got := make([]string, 0, len(o.problems))
	for _, p := range o.problems {
		got = append(got, p.String())
	}
	same := gomega.BeComparableTo(got)
	if ok, err := same.Match(m.want); err != nil || !ok {
		out = append(out, "the problems differ: "+same.FailureMessage(m.want))
	}
	marks, hit := markedLines(o.pkg, regexp.MustCompile(`# warns\b`)), map[string]bool{}
	for _, p := range o.problems {
		if !p.warning {
			out = append(out, fmt.Sprintf("%q is an error, want a warning", p.String()))
		}
		if p.line == 0 {
			continue
		}
		at := fmt.Sprintf("%s:%d", p.file, p.line)
		if !marks[at] {
			out = append(out, fmt.Sprintf("line %s has the problem %q and no mark # warns", at, p.String()))
		}
		hit[at] = true
	}
	for at := range marks {
		if !hit[at] {
			out = append(out, fmt.Sprintf("line %s has the mark # warns and no problem", at))
		}
	}
	return out
}

// BreakRule succeeds when the command fails and reports exactly the given
// problems, in the given order. It also checks that:
//   - every line with a problem has a "# breaks RULE" comment, and every
//     line with that comment has a problem; for a warning, the comment is
//     "# warns";
//   - all the problems name the same rule, or no rule.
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

// faults lists each way in which the outcome does not match. The list is
// empty when it matches.
func (m breakMatcher) faults(o Outcome) []string {
	var out []string
	if o.code != controller.ExitProblems {
		out = append(out, fmt.Sprintf("exit %d, want %d", o.code, controller.ExitProblems))
	}
	got := make([]string, 0, len(o.problems))
	for _, p := range o.problems {
		got = append(got, p.String())
	}
	// Compared in this order, the diff shows the expected problems with -
	// and the actual ones with +.
	same := gomega.BeComparableTo(got)
	if ok, err := same.Match(m.want); err != nil || !ok {
		out = append(out, "the problems differ: "+same.FailureMessage(m.want))
	}
	marks, hit := m.marked(o.pkg), map[string]bool{}
	warns := markedLines(o.pkg, regexp.MustCompile(`# warns\b`))
	for _, p := range o.problems {
		if p.line == 0 {
			continue
		}
		at := fmt.Sprintf("%s:%d", p.file, p.line)
		switch {
		case p.warning && !warns[at]:
			out = append(out, fmt.Sprintf("line %s has the warning %q and no mark # warns", at, p.String()))
		case !p.warning && !marks[at]:
			out = append(out, fmt.Sprintf("line %s has the problem %q and no mark # breaks %s", at, p.String(), m.rule))
		}
		if !p.warning {
			hit[at] = true
		}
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

// marked returns the lines that have a "breaks RULE" comment, as
// "file:line". It matches whole IDs, so CN1 does not match CN10.
func (m breakMatcher) marked(p Package) map[string]bool {
	return markedLines(p, regexp.MustCompile(`breaks `+regexp.QuoteMeta(m.rule)+`\b`))
}

// markedLines returns the lines that match a mark, as "file:line". A mark
// that is followed by "on the first line" marks the first line of its file
// instead of its own line. The first line of a doc with front matter is
// "---", which has no room for a mark.
func markedLines(p Package, mark *regexp.Regexp) map[string]bool {
	out := map[string]bool{}
	first := regexp.MustCompile(mark.String() + ` on the first line\b`)
	for _, f := range p.files {
		for i, line := range strings.Split(f.text, "\n") {
			switch {
			case first.MatchString(line):
				out[f.path+":1"] = true
			case mark.MatchString(line):
				out[fmt.Sprintf("%s:%d", f.path, i+1)] = true
			}
		}
	}
	return out
}

// list writes the problems one per line, indented.
func list(ps []problem) string {
	var b strings.Builder
	for _, p := range ps {
		b.WriteString("  " + p.String() + "\n")
	}
	return b.String()
}
