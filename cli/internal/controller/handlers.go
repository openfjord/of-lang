// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/dal"
	"github.com/openfjord/of-lang/cli/internal/model"
)

// env is what every handler gets, whatever its command. Its working folder
// and its search folders are absolute.
type env struct {
	r          reporter
	in         io.Reader
	wd         string
	searchDirs []string
}

// handler runs one command and returns its exit code.
type handler func(env, context.Context) (int, error)

// bind makes a handler from the handler function of a command and the
// arguments and flags that kong filled for it.
func bind[T any](h func(env, context.Context, T) (int, error), cmd *T) handler {
	return func(e env, ctx context.Context) (int, error) { return h(e, ctx, *cmd) }
}

// buildRoutes maps each command, as kong names it without its arguments, to its
// handler. package is the long form of pkg.
func buildRoutes(c *cli) map[string]handler {
	return map[string]handler{
		"pkg init":     bind(handlePkgInit, &c.Pkg.Init),
		"package init": bind(handlePkgInit, &c.Package.Init),
		"pkg info":     bind(handlePkgInfo, &c.Pkg.Info),
		"package info": bind(handlePkgInfo, &c.Package.Info),
		"check":        bind(handleCheck, &c.Check),
		"test":         bind(handleTest, &c.Test),
		"explain":      bind(handleExplain, &c.Explain),
		"run":          bind(handleRun, &c.Run),
		"why":          bind(handleWhy, &c.Why),
	}
}

func serve(ctx context.Context, req Request, io IO) (int, error) {
	c := req.cli
	h, ok := buildRoutes(&c)[req.Name]
	if !ok {
		return ExitBroken, fmt.Errorf("unknown command %q", req.Name)
	}
	searchDirs := make([]string, 0, len(c.Packages))
	for _, d := range c.Packages {
		searchDirs = append(searchDirs, resolve(io.WorkingDir, d))
	}
	return h(env{
		r:          reporter{out: io.Out, json: c.Format == "json", wd: io.WorkingDir},
		in:         io.In,
		wd:         io.WorkingDir,
		searchDirs: searchDirs,
	}, ctx)
}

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

func handlePkgInit(e env, ctx context.Context, c pkgInitCmd) (int, error) {
	dir := e.wd
	pkg, deps := bindLocalPackage(dir, e.searchDirs)
	d, err := model.SuggestInitDefaults(deps, ctx, model.SuggestInitDefaultsArgs{
		Package: pkg, Author: dal.FindDefaultAuthor(ctx),
		Place: filepath.Base(dir), AroundPlace: filepath.Base(filepath.Dir(dir)),
	})
	if err != nil {
		return describeFailure(e.r, err)
	}
	qs := []question{
		{"package name", d.Name},
		{"version", d.Version},
		{"authors", d.Authors},
		{"rdf namespace", d.Namespace},
	}
	if !c.Yes {
		lines := bufio.NewScanner(e.in)
		for i := range qs {
			if err := ask(e.r.out, lines, &qs[i]); err != nil {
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
		return describeFailure(e.r, err)
	}
	if len(made.Diagnostics) > 0 {
		return printProblems(e.r, made.Diagnostics)
	}
	return ExitOK, e.r.printMadePackage(qs[0].answer)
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

func handlePkgInfo(e env, ctx context.Context, _ pkgInfoCmd) (int, error) {
	pkg, deps, err := readPackageHere(e)
	if err != nil {
		return describeFailure(e.r, err)
	}
	info, err := model.DescribePackage(deps, ctx, model.DescribePackageArgs{Package: pkg})
	switch {
	case err != nil:
		return describeFailure(e.r, err)
	case len(info.Diagnostics) > 0:
		return printProblems(e.r, info.Diagnostics)
	}
	return ExitOK, e.r.printPackageInfo(info)
}

// handleCheck checks each package it is given, or else the package of the
// working folder.
func handleCheck(e env, ctx context.Context, c checkCmd) (int, error) {
	var dirs []string
	for _, d := range c.Dirs {
		dirs = append(dirs, resolve(e.wd, d))
	}
	if len(dirs) == 0 {
		found, err := findPackage(e, e.wd)
		if err != nil {
			return describeFailure(e.r, err)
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
		pkg, deps := bindLocalPackage(d, e.searchDirs)
		checked, err := model.CheckPackage(deps, ctx, model.CheckPackageArgs{Package: pkg})
		if err != nil {
			return describeFailure(e.r, err)
		}
		all = append(all, checked.Diagnostics...)
	}
	ds := model.SortDiagnostics(all)
	if err := e.r.printDiagnostics(e.r.shortenDiagnosticPaths(ds)); err != nil {
		return ExitBroken, err
	}
	if len(ds) > 0 {
		return ExitProblems, nil
	}
	return ExitOK, nil
}

func handleTest(e env, ctx context.Context, c testCmd) (int, error) {
	pkg, deps, err := readPackageAt(e, c.Dir)
	if err != nil {
		return describeFailure(e.r, err)
	}
	if c.Coverage {
		cov, err := model.MeasureTestCoverage(deps, ctx, model.MeasureTestCoverageArgs{Package: pkg})
		switch {
		case err != nil:
			return describeFailure(e.r, err)
		case len(cov.Diagnostics) > 0:
			return printProblems(e.r, cov.Diagnostics)
		}
		return ExitOK, e.r.printCoverage(cov.Coverage)
	}
	run, err := model.TestPackage(deps, ctx, model.TestPackageArgs{Package: pkg})
	switch {
	case err != nil:
		return describeFailure(e.r, err)
	case len(run.Diagnostics) > 0:
		return printProblems(e.r, run.Diagnostics)
	}
	outcomes := run.Outcomes
	for i := range outcomes {
		outcomes[i].File = e.r.shortenPath(outcomes[i].File)
	}
	if err := e.r.printTests(outcomes); err != nil {
		return ExitBroken, err
	}
	for _, o := range outcomes {
		if !o.HasPassed() {
			return ExitProblems, nil
		}
	}
	return ExitOK, nil
}

// explainForm refuses the flags that do not fit the arguments of explain.
func explainForm(c explainCmd) error {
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

func handleExplain(e env, ctx context.Context, c explainCmd) (int, error) {
	if err := explainForm(c); err != nil {
		return ExitBroken, err
	}
	pkg, deps, err := readPackageHere(e)
	if err != nil {
		return describeFailure(e.r, err)
	}
	names := c.Names
	switch {
	case c.Rules:
		rules, err := model.ListRules(deps, ctx, model.ListRulesArgs{Package: pkg})
		return printAnswer(e.r, rules.Diagnostics, err, func() (int, error) { return ExitOK, e.r.printRules(rules.Rules) })
	case len(names) == 0 && c.Tree:
		tree, err := model.BuildKindTree(deps, ctx, model.BuildKindTreeArgs{Package: pkg})
		return printAnswer(e.r, tree.Diagnostics, err, func() (int, error) { return ExitOK, e.r.printKindTree(tree) })
	case len(names) == 0:
		kinds, err := model.ListKinds(deps, ctx, model.ListKindsArgs{Package: pkg})
		return printAnswer(e.r, kinds.Diagnostics, err, func() (int, error) { return ExitOK, e.r.printKinds(kinds.Kinds) })
	case len(names) == 2:
		rel, err := model.RelateKinds(deps, ctx, model.RelateKindsArgs{Package: pkg, Kind: names[0], Other: names[1]})
		return printAnswer(e.r, rel.Diagnostics, err, func() (int, error) { return e.r.printRelation(rel) })
	case c.Value != nil:
		vc, err := model.CheckValue(deps, ctx, model.CheckValueArgs{Package: pkg, ValueType: names[0], Text: *c.Value})
		return printAnswer(e.r, vc.Diagnostics, err, func() (int, error) { return e.r.printValueCheck(vc) })
	default:
		x, err := model.ExplainName(deps, ctx, model.ExplainNameArgs{Package: pkg, Name: names[0]})
		return printAnswer(e.r, x.Diagnostics, err, func() (int, error) { return ExitOK, e.r.printExplained(x) })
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

// handleRun runs a file of facts in the nearest package from the folder of
// the file up.
func handleRun(e env, ctx context.Context, c runCmd) (int, error) {
	pkg, deps, err := readPackageAround(e, filepath.Dir(c.Facts))
	if err != nil {
		return describeFailure(e.r, err)
	}
	after, err := readFacts(e, c.Facts)
	if err != nil {
		return describeFailure(e.r, err)
	}
	if c.Against != "" {
		before, err := readFacts(e, c.Against)
		if err != nil {
			return describeFailure(e.r, err)
		}
		cmp, err := model.CompareFacts(deps, ctx, model.CompareFactsArgs{Package: pkg, Before: before, After: after})
		return printAnswer(e.r, cmp.Diagnostics, err, func() (int, error) { return ExitOK, e.r.printComparison(cmp) })
	}
	out, err := model.RunFacts(deps, ctx, model.RunFactsArgs{Package: pkg, Facts: after})
	return printAnswer(e.r, out.Diagnostics, err, func() (int, error) {
		if err := e.r.printResult(out.World, out.Result); err != nil {
			return ExitBroken, err
		}
		if len(out.Result.Violations) > 0 || len(out.Result.Problems) > 0 {
			return ExitProblems, nil
		}
		return ExitOK, nil
	})
}

func handleWhy(e env, ctx context.Context, c whyCmd) (int, error) {
	pkg, deps, err := readPackageHere(e)
	if err != nil {
		return describeFailure(e.r, err)
	}
	var given model.Content
	if c.Facts != "" {
		if given, err = readFacts(e, c.Facts); err != nil {
			return describeFailure(e.r, err)
		}
	}
	if c.LinkOrKind == "" {
		t, err := model.ShowThing(deps, ctx, model.ShowThingArgs{Package: pkg, Thing: c.Thing, Facts: given})
		return printAnswer(e.r, t.Diagnostics, err, func() (int, error) { return ExitOK, e.r.show(t) })
	}
	a, err := model.ExplainFact(deps, ctx, model.ExplainFactArgs{
		Package: pkg,
		Thing:   c.Thing, LinkOrKind: c.LinkOrKind, Object: c.Object, Facts: given,
	})
	return printAnswer(e.r, a.Diagnostics, err, func() (int, error) {
		if !a.Holds {
			if err := e.r.printNotHeld(a.World, a.Fact); err != nil {
				return ExitBroken, err
			}
			return ExitProblems, nil
		}
		return ExitOK, e.r.printExplanation(a.World, a.Explanation)
	})
}
