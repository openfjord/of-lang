// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/dal"
	"github.com/openfjord/of-lang/cli/internal/model"
)

// describeFailure returns the exit code and the error of a use case that could
// not run, in the words of the command line.
func describeFailure(r reporter, err error) (int, error) {
	var nf model.NotFoundError
	switch {
	case errors.Is(err, dal.ErrNoPackage):
		return ExitBroken, fmt.Errorf("%w; of-lang pkg init makes one", err)
	case errors.As(err, &nf) && nf.OnlyIn != "":
		rel := r.shortenPath(nf.OnlyIn)
		return ExitBroken, fmt.Errorf("%s is only in %s, which the rules reject; use --facts %s", nf.ID, rel, rel)
	default:
		return ExitBroken, err
	}
}

// printProblems prints the diagnostics that kept a use case from running.
func printProblems(r reporter, ds []model.Diagnostic) (int, error) {
	return ExitProblems, r.printDiagnostics(r.shortenDiagnosticPaths(ds))
}

// question is one thing that pkg init asks, with the answer that Enter gives.
type question struct {
	prompt string
	answer string
}

// PkgInitArgs is what pkg init takes.
type PkgInitArgs struct {
	// Yes takes the default answers.
	Yes bool
}

// PkgInit makes a package in the working folder, asking for each answer
// that it does not take by default.
func PkgInit(e Env, ctx context.Context, c PkgInitArgs) (int, error) {
	r := reporter{out: e.Out, json: e.JSON, wd: e.WorkingDir}
	dir := e.WorkingDir
	pkg, deps := bindLocalPackage(dir, e)
	d, err := model.SuggestInitDefaults(deps, ctx, model.SuggestInitDefaultsArgs{
		Package: pkg, Author: dal.FindDefaultAuthor(ctx),
		Place: filepath.Base(dir), AroundPlace: filepath.Base(filepath.Dir(dir)),
	})
	if err != nil {
		return describeFailure(r, err)
	}
	qs := []question{
		{"package name", d.Name},
		{"version", d.Version},
		{"authors", d.Authors},
		{"rdf namespace", d.Namespace},
	}
	if !c.Yes {
		lines := bufio.NewScanner(e.In)
		for i := range qs {
			if err := ask(e.Out, lines, &qs[i]); err != nil {
				return ExitBroken, err
			}
		}
	}
	if qs[2].answer == "" {
		return ExitBroken, errors.New("a package needs one author or more; run of-lang pkg init without -y, and give them")
	}
	var authors []string
	for _, a := range strings.Split(qs[2].answer, ",") {
		if a = strings.TrimSpace(a); a != "" {
			authors = append(authors, a)
		}
	}
	made, err := model.InitPackage(deps, ctx, model.InitPackageArgs{
		Package: pkg,
		Name:    qs[0].answer, Version: qs[1].answer, Authors: authors, Namespace: qs[3].answer,
	})
	if err != nil {
		return describeFailure(r, err)
	}
	if len(made.Diagnostics) > 0 {
		return printProblems(r, made.Diagnostics)
	}
	return ExitOK, r.printMadePackage(qs[0].answer)
}

// ask asks one question. Enter, or the end of the input, takes the default.
func ask(out io.Writer, lines *bufio.Scanner, q *question) error {
	prompt := q.prompt + ": "
	if q.answer != "" {
		prompt += "(" + q.answer + ") "
	}
	if _, err := io.WriteString(out, prompt); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	if lines.Scan() {
		if a := strings.TrimSpace(lines.Text()); a != "" {
			q.answer = a
		}
		return nil
	}
	if err := lines.Err(); err != nil {
		return fmt.Errorf("read the answer: %w", err)
	}
	_, err := io.WriteString(out, "\n")
	return err
}

// PkgInfoArgs is what pkg info takes: nothing.
type PkgInfoArgs struct{}

// PkgInfo tells about the package of the working folder.
func PkgInfo(e Env, ctx context.Context, _ PkgInfoArgs) (int, error) {
	r := reporter{out: e.Out, json: e.JSON, wd: e.WorkingDir}
	pkg, deps, err := readPackageHere(e)
	if err != nil {
		return describeFailure(r, err)
	}
	info, err := model.DescribePackage(deps, ctx, model.DescribePackageArgs{Package: pkg})
	switch {
	case err != nil:
		return describeFailure(r, err)
	case len(info.Diagnostics) > 0:
		return printProblems(r, info.Diagnostics)
	}
	return ExitOK, r.printPackageInfo(info)
}

// CheckArgs is what check takes: the folders of the packages to check.
type CheckArgs struct {
	Dirs []string
}

// Check checks each package it is given, or else the package of the
// working folder.
func Check(e Env, ctx context.Context, c CheckArgs) (int, error) {
	r := reporter{out: e.Out, json: e.JSON, wd: e.WorkingDir}
	var dirs []string
	for _, d := range c.Dirs {
		dirs = append(dirs, resolve(e.WorkingDir, d))
	}
	if len(dirs) == 0 {
		found, err := findPackage(e, e.WorkingDir)
		if err != nil {
			return describeFailure(r, err)
		}
		dirs = []string{found}
	}
	for i, d := range dirs {
		if dal.IsFile(d) {
			return ExitBroken, fmt.Errorf("check takes package folders; of-lang run %s runs the rules over a file of facts", c.Dirs[i])
		}
	}
	var all []model.Diagnostic
	for _, d := range dirs {
		pkg, deps := bindLocalPackage(d, e)
		checked, err := model.CheckPackage(deps, ctx, model.CheckPackageArgs{Package: pkg})
		if err != nil {
			return describeFailure(r, err)
		}
		all = append(all, checked.Diagnostics...)
	}
	ds := model.SortDiagnostics(all)
	if err := r.printDiagnostics(r.shortenDiagnosticPaths(ds)); err != nil {
		return ExitBroken, err
	}
	if hasErrors(ds) {
		return ExitProblems, nil
	}
	return ExitOK, nil
}

// TestArgs is what test takes.
type TestArgs struct {
	Dir      string
	Coverage bool
}

// Test runs the tests of a package, or measures what they cover.
func Test(e Env, ctx context.Context, c TestArgs) (int, error) {
	r := reporter{out: e.Out, json: e.JSON, wd: e.WorkingDir}
	pkg, deps, err := readPackageAt(e, c.Dir)
	if err != nil {
		return describeFailure(r, err)
	}
	if c.Coverage {
		cov, err := model.MeasureTestCoverage(deps, ctx, model.MeasureTestCoverageArgs{Package: pkg})
		switch {
		case err != nil:
			return describeFailure(r, err)
		case len(cov.Diagnostics) > 0:
			return printProblems(r, cov.Diagnostics)
		}
		return ExitOK, r.printCoverage(cov.Coverage, cov.Acceptance)
	}
	run, err := model.TestPackage(deps, ctx, model.TestPackageArgs{Package: pkg})
	switch {
	case err != nil:
		return describeFailure(r, err)
	case len(run.Diagnostics) > 0:
		return printProblems(r, run.Diagnostics)
	}
	outcomes := run.Outcomes
	for i := range outcomes {
		outcomes[i].File = r.shortenPath(outcomes[i].File)
	}
	if err := r.printTests(outcomes); err != nil {
		return ExitBroken, err
	}
	for _, o := range outcomes {
		if !o.HasPassed() && !o.Future {
			return ExitProblems, nil
		}
	}
	return ExitOK, nil
}

// explainForm refuses the flags that do not fit the arguments of explain.
func explainForm(c ExplainArgs) error {
	switch args := c.Names; {
	case len(args) > 2:
		return errors.New("explain takes one name or two")
	case c.Rules && (len(args) > 0 || c.Tree || c.Value != nil):
		return errors.New("explain --rules takes no name and no other flag")
	case c.Tree && len(args) > 0:
		return errors.New("explain --tree takes no name")
	case c.Value != nil && len(args) != 1:
		return errors.New("explain --value takes the name of one value type")
	}
	return nil
}

// ExplainArgs is what explain takes.
type ExplainArgs struct {
	Names []string
	Tree  bool
	Rules bool
	Value *string
}

// Explain answers a question about the terms of the package of the working
// folder.
func Explain(e Env, ctx context.Context, c ExplainArgs) (int, error) {
	r := reporter{out: e.Out, json: e.JSON, wd: e.WorkingDir}
	if err := explainForm(c); err != nil {
		return ExitBroken, err
	}
	pkg, deps, err := readPackageHere(e)
	if err != nil {
		return describeFailure(r, err)
	}
	names := c.Names
	switch {
	case c.Rules:
		rules, err := model.ListRules(deps, ctx, model.ListRulesArgs{Package: pkg})
		return printAnswer(r, rules.Diagnostics, err, func() (int, error) { return ExitOK, r.printRules(rules.Rules) })
	case len(names) == 0 && c.Tree:
		tree, err := model.BuildKindTree(deps, ctx, model.BuildKindTreeArgs{Package: pkg})
		return printAnswer(r, tree.Diagnostics, err, func() (int, error) { return ExitOK, r.printKindTree(tree) })
	case len(names) == 0:
		kinds, err := model.ListKinds(deps, ctx, model.ListKindsArgs{Package: pkg})
		return printAnswer(r, kinds.Diagnostics, err, func() (int, error) { return ExitOK, r.printKinds(kinds.Kinds) })
	case len(names) == 2:
		rel, err := model.RelateKinds(deps, ctx, model.RelateKindsArgs{Package: pkg, Kind: names[0], Other: names[1]})
		return printAnswer(r, rel.Diagnostics, err, func() (int, error) { return r.printRelation(rel) })
	case c.Value != nil:
		vc, err := model.CheckValue(deps, ctx, model.CheckValueArgs{Package: pkg, ValueType: names[0], Text: *c.Value})
		return printAnswer(r, vc.Diagnostics, err, func() (int, error) { return r.printValueCheck(vc) })
	default:
		x, err := model.ExplainName(deps, ctx, model.ExplainNameArgs{Package: pkg, Name: names[0]})
		return printAnswer(r, x.Diagnostics, err, func() (int, error) { return ExitOK, r.printExplained(x) })
	}
}

// printAnswer prints what a use case returned: its error, the diagnostics that
// kept it from running, or else its answer.
func printAnswer(r reporter, ds []model.Diagnostic, err error, print func() (int, error)) (int, error) {
	switch {
	case err != nil:
		return describeFailure(r, err)
	case len(ds) > 0:
		return printProblems(r, ds)
	default:
		return print()
	}
}

// RunArgs is what run takes.
type RunArgs struct {
	Facts   string
	Against string
}

// Run runs a file of facts in the nearest package from the folder of
// the file up.
func Run(e Env, ctx context.Context, c RunArgs) (int, error) {
	r := reporter{out: e.Out, json: e.JSON, wd: e.WorkingDir}
	pkg, deps, err := readPackageAround(e, filepath.Dir(c.Facts))
	if err != nil {
		return describeFailure(r, err)
	}
	after, err := readFacts(e, c.Facts)
	if err != nil {
		return describeFailure(r, err)
	}
	if c.Against != "" {
		before, err := readFacts(e, c.Against)
		if err != nil {
			return describeFailure(r, err)
		}
		cmp, err := model.CompareFacts(deps, ctx, model.CompareFactsArgs{Package: pkg, Before: before, After: after})
		return printAnswer(r, cmp.Diagnostics, err, func() (int, error) { return ExitOK, r.printComparison(cmp) })
	}
	out, err := model.RunFacts(deps, ctx, model.RunFactsArgs{Package: pkg, Facts: after})
	return printAnswer(r, out.Diagnostics, err, func() (int, error) {
		if err := r.printResult(out.World, out.Result); err != nil {
			return ExitBroken, err
		}
		rejected := slices.ContainsFunc(out.Result.Violations, func(v model.Violation) bool { return !v.Warning })
		if rejected || hasErrors(out.Result.Problems) {
			return ExitProblems, nil
		}
		return ExitOK, nil
	})
}

// WhyArgs is what why takes.
type WhyArgs struct {
	Thing      string
	LinkOrKind string
	Object     string
	Facts      string
}

// Why shows one thing and the facts about it, or why one fact holds.
func Why(e Env, ctx context.Context, c WhyArgs) (int, error) {
	r := reporter{out: e.Out, json: e.JSON, wd: e.WorkingDir}
	pkg, deps, err := readPackageHere(e)
	if err != nil {
		return describeFailure(r, err)
	}
	var given model.Content
	if c.Facts != "" {
		if given, err = readFacts(e, c.Facts); err != nil {
			return describeFailure(r, err)
		}
	}
	if c.LinkOrKind == "" {
		t, err := model.ShowThing(deps, ctx, model.ShowThingArgs{Package: pkg, Thing: c.Thing, Facts: given})
		return printAnswer(r, t.Diagnostics, err, func() (int, error) { return ExitOK, r.show(t) })
	}
	a, err := model.ExplainFact(deps, ctx, model.ExplainFactArgs{
		Package: pkg,
		Thing:   c.Thing, LinkOrKind: c.LinkOrKind, Object: c.Object, Facts: given,
	})
	return printAnswer(r, a.Diagnostics, err, func() (int, error) {
		if !a.Holds {
			if err := r.printNotHeld(a.World, a.Fact); err != nil {
				return ExitBroken, err
			}
			return ExitProblems, nil
		}
		return ExitOK, r.printExplanation(a.World, a.Explanation)
	})
}

// UIArgs is what ui takes.
type UIArgs struct {
	// Port is the port to listen on, at 127.0.0.1; 0 takes a free one.
	Port int
	// NoWindow is true when ui only serves, and opens no window.
	NoWindow bool
}

// UI serves the web app of of-lang ui and its API for the package of the
// working folder, until the context ends.
func UI(e Env, ctx context.Context, c UIArgs) (int, error) {
	r := reporter{out: e.Out, json: e.JSON, wd: e.WorkingDir}
	pkg, deps, err := readPackageHere(e)
	if err != nil {
		return describeFailure(r, err)
	}
	return serveUI(e, ctx, pkg, deps, c)
}
