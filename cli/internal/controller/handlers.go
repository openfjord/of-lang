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
	ctx        context.Context
	r          reporter
	in         io.Reader
	wd         string
	searchDirs []string
}

// handler runs one command and returns its exit code.
type handler func(env) (int, error)

// bind makes a handler from the handler function of a command and the
// arguments and flags that kong filled for it.
func bind[T any](h func(env, T) (int, error), cmd *T) handler {
	return func(e env) (int, error) { return h(e, *cmd) }
}

// routes maps each command, as kong names it without its arguments, to its
// handler. package is the long form of pkg.
func routes(c *cli) map[string]handler {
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
	h, ok := routes(&c)[req.Name]
	if !ok {
		return ExitBroken, fmt.Errorf("unknown command %q", req.Name)
	}
	searchDirs := make([]string, 0, len(c.Packages))
	for _, d := range c.Packages {
		searchDirs = append(searchDirs, resolve(io.WorkingDir, d))
	}
	return h(env{
		ctx:        ctx,
		r:          reporter{out: io.Out, json: c.Format == "json", wd: io.WorkingDir},
		in:         io.In,
		wd:         io.WorkingDir,
		searchDirs: searchDirs,
	})
}

// failed is the exit code and the error of a use case that could not run,
// in the words of the command line.
func failed(r reporter, err error) (int, error) {
	var nf model.NotFoundError
	switch {
	case errors.Is(err, dal.ErrNoPackage):
		return ExitBroken, fmt.Errorf("%w; of-lang pkg init makes one", err)
	case errors.As(err, &nf) && nf.OnlyIn != "":
		rel := r.relPath(nf.OnlyIn)
		return ExitBroken, fmt.Errorf("%s is only in %s, which the rules reject; use --facts %s", nf.ID, rel, rel)
	default:
		return ExitBroken, err
	}
}

// problems prints the diagnostics that kept a use case from running.
func problems(r reporter, ds []model.Diagnostic) (int, error) {
	return ExitProblems, r.diagnostics(r.relative(ds))
}

// question is one thing that pkg init asks, with the answer that Enter gives.
type question struct {
	prompt string
	answer string
}

func handlePkgInit(e env, c pkgInitCmd) (int, error) {
	dir := e.wd
	pkg, deps := localPackage(dir, e.searchDirs)
	d, err := model.InitDefaultsOf(model.InitDefaultsParams{
		Package: pkg, Author: dal.DefaultAuthor(e.ctx),
		Place: filepath.Base(dir), AroundPlace: filepath.Base(filepath.Dir(dir)),
	})
	if err != nil {
		return failed(e.r, err)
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
	ds, err := model.InitPackage(e.ctx, deps, model.InitPackageParams{
		Package: pkg,
		Name:    qs[0].answer, Version: qs[1].answer, Authors: authors, Namespace: qs[3].answer,
	})
	if err != nil {
		return failed(e.r, err)
	}
	if len(ds) > 0 {
		return problems(e.r, ds)
	}
	return ExitOK, e.r.made(qs[0].answer)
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

func handlePkgInfo(e env, _ pkgInfoCmd) (int, error) {
	pkg, deps, err := packageHere(e)
	if err != nil {
		return failed(e.r, err)
	}
	info, ds, err := model.PackageInfoOf(e.ctx, deps, model.PackageInfoParams{Package: pkg})
	switch {
	case err != nil:
		return failed(e.r, err)
	case len(ds) > 0:
		return problems(e.r, ds)
	}
	return ExitOK, e.r.packageInfo(info)
}

// handleCheck checks each package it is given, or else the package of the
// working folder.
func handleCheck(e env, c checkCmd) (int, error) {
	var dirs []string
	for _, d := range c.Dirs {
		dirs = append(dirs, resolve(e.wd, d))
	}
	if len(dirs) == 0 {
		found, err := findPackage(e, e.wd)
		if err != nil {
			return failed(e.r, err)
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
		pkg, deps := localPackage(d, e.searchDirs)
		ds, err := model.CheckPackage(e.ctx, deps, model.CheckPackageParams{Package: pkg})
		if err != nil {
			return failed(e.r, err)
		}
		all = append(all, ds...)
	}
	ds := model.SortedDiagnostics(all)
	if err := e.r.diagnostics(e.r.relative(ds)); err != nil {
		return ExitBroken, err
	}
	if len(ds) > 0 {
		return ExitProblems, nil
	}
	return ExitOK, nil
}

func handleTest(e env, c testCmd) (int, error) {
	pkg, deps, err := packageAt(e, c.Dir)
	if err != nil {
		return failed(e.r, err)
	}
	if c.Coverage {
		cs, ds, err := model.TestCoverage(e.ctx, deps, model.TestCoverageParams{Package: pkg})
		switch {
		case err != nil:
			return failed(e.r, err)
		case len(ds) > 0:
			return problems(e.r, ds)
		}
		return ExitOK, e.r.coverage(cs)
	}
	run, ds, err := model.TestPackage(e.ctx, deps, model.TestPackageParams{Package: pkg})
	switch {
	case err != nil:
		return failed(e.r, err)
	case len(ds) > 0:
		return problems(e.r, ds)
	}
	outcomes := run.Outcomes
	for i := range outcomes {
		outcomes[i].File = e.r.relPath(outcomes[i].File)
	}
	if err := e.r.tests(outcomes); err != nil {
		return ExitBroken, err
	}
	for _, o := range outcomes {
		if !model.Passed(o) {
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

func handleExplain(e env, c explainCmd) (int, error) {
	if err := explainForm(c); err != nil {
		return ExitBroken, err
	}
	pkg, deps, err := packageHere(e)
	if err != nil {
		return failed(e.r, err)
	}
	names := c.Names
	switch {
	case c.Rules:
		rules, ds, err := model.ListRules(e.ctx, deps, model.ListRulesParams{Package: pkg})
		return answer(e.r, ds, err, func() (int, error) { return ExitOK, e.r.rules(rules) })
	case len(names) == 0 && c.Tree:
		tree, ds, err := model.KindTreeOf(e.ctx, deps, model.KindTreeParams{Package: pkg})
		return answer(e.r, ds, err, func() (int, error) { return ExitOK, e.r.kindTree(tree) })
	case len(names) == 0:
		kinds, ds, err := model.ListKinds(e.ctx, deps, model.ListKindsParams{Package: pkg})
		return answer(e.r, ds, err, func() (int, error) { return ExitOK, e.r.kinds(kinds) })
	case len(names) == 2:
		rel, ds, err := model.RelateKinds(e.ctx, deps, model.RelateKindsParams{Package: pkg, Kind: names[0], Other: names[1]})
		return answer(e.r, ds, err, func() (int, error) { return e.r.relation(rel) })
	case c.Value != nil:
		vc, ds, err := model.CheckValue(e.ctx, deps, model.CheckValueParams{Package: pkg, ValueType: names[0], Text: *c.Value})
		return answer(e.r, ds, err, func() (int, error) { return e.r.valueCheck(vc) })
	default:
		x, ds, err := model.ExplainName(e.ctx, deps, model.ExplainNameParams{Package: pkg, Name: names[0]})
		return answer(e.r, ds, err, func() (int, error) { return ExitOK, e.r.explained(x) })
	}
}

// answer prints what a use case returned: its error, the diagnostics that
// kept it from running, or else its answer.
func answer(r reporter, ds []model.Diagnostic, err error, print func() (int, error)) (int, error) {
	switch {
	case err != nil:
		return failed(r, err)
	case len(ds) > 0:
		return problems(r, ds)
	default:
		return print()
	}
}

// handleRun runs a file of facts in the nearest package from the folder of
// the file up.
func handleRun(e env, c runCmd) (int, error) {
	pkg, deps, err := packageAround(e, filepath.Dir(c.Facts))
	if err != nil {
		return failed(e.r, err)
	}
	after, err := readFacts(e, c.Facts)
	if err != nil {
		return failed(e.r, err)
	}
	if c.Against != "" {
		before, err := readFacts(e, c.Against)
		if err != nil {
			return failed(e.r, err)
		}
		cmp, ds, err := model.CompareFacts(e.ctx, deps, model.CompareFactsParams{Package: pkg, Before: before, After: after})
		return answer(e.r, ds, err, func() (int, error) { return ExitOK, e.r.comparison(cmp) })
	}
	out, ds, err := model.RunFacts(e.ctx, deps, model.RunFactsParams{Package: pkg, Facts: after})
	return answer(e.r, ds, err, func() (int, error) {
		if err := e.r.result(out.World, out.Result); err != nil {
			return ExitBroken, err
		}
		if len(out.Result.Violations) > 0 || len(out.Result.Problems) > 0 {
			return ExitProblems, nil
		}
		return ExitOK, nil
	})
}

func handleWhy(e env, c whyCmd) (int, error) {
	pkg, deps, err := packageHere(e)
	if err != nil {
		return failed(e.r, err)
	}
	var given model.Content
	if c.Facts != "" {
		if given, err = readFacts(e, c.Facts); err != nil {
			return failed(e.r, err)
		}
	}
	if c.LinkOrKind == "" {
		t, ds, err := model.ShowThing(e.ctx, deps, model.ShowThingParams{Package: pkg, Thing: c.Thing, Facts: given})
		return answer(e.r, ds, err, func() (int, error) { return ExitOK, e.r.show(t) })
	}
	a, ds, err := model.WhyFact(e.ctx, deps, model.WhyFactParams{
		Package: pkg,
		Thing:   c.Thing, LinkOrKind: c.LinkOrKind, Object: c.Object, Facts: given,
	})
	return answer(e.r, ds, err, func() (int, error) {
		if !a.Holds {
			if err := e.r.notHeld(a.World, a.Fact); err != nil {
				return ExitBroken, err
			}
			return ExitProblems, nil
		}
		return ExitOK, e.r.explanation(a.World, a.Explanation)
	})
}
