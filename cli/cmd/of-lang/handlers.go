// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"os"

	"github.com/openfjord/of-lang/cli/internal/model/load"
)

// env is what every handler gets, whatever its command: where to write,
// where to read answers from, and where to look for dependencies.
type env struct {
	r    reporter
	in   io.Reader
	opts load.Options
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

// handlePkgInit makes a package in the current folder.
func handlePkgInit(e env, c pkgInitCmd) (int, error) {
	return initPackage(e.r, e.in, e.opts, c.Yes)
}

// handlePkgInfo tells about the package of the current folder.
func handlePkgInfo(e env, _ pkgInfoCmd) (int, error) {
	return packageInfo(e.r, e.opts)
}

// handleCheck checks packages. With no folder, it checks the package of the
// current folder. A file of facts is for run.
func handleCheck(e env, c checkCmd) (int, error) {
	if len(c.Dirs) == 0 {
		dir, err := findPackage(".")
		if err != nil {
			return exitBroken, err
		}
		return checkPackages(e.r, e.opts, []string{relPath(dir)})
	}
	for _, d := range c.Dirs {
		if info, err := os.Stat(d); err == nil && !info.IsDir() {
			return exitBroken, fmt.Errorf("check takes package folders; of-lang run %s runs the rules over a file of facts: %w", d, errUsage)
		}
	}
	return checkPackages(e.r, e.opts, c.Dirs)
}

// handleTest runs the tests of a package.
func handleTest(e env, c testCmd) (int, error) {
	return testPackage(e.r, e.opts, c.Dir, c.Coverage)
}

// handleExplain tells about the terms of the package of the current folder.
func handleExplain(e env, c explainCmd) (int, error) {
	return explainTerms(e.r, e.opts, c)
}

// handleRun runs the rules over a file of facts, or, with --against, tells
// what changes from the other file.
func handleRun(e env, c runCmd) (int, error) {
	if c.Against != "" {
		return runAgainst(e.r, e.opts, c.Against, c.Facts)
	}
	return runFile(e.r, e.opts, c.Facts)
}

// handleWhy tells about one thing, or why one fact about it holds.
func handleWhy(e env, c whyCmd) (int, error) {
	if c.LinkOrKind == "" {
		return showThing(e.r, e.opts, c.Facts, c.Thing)
	}
	args := []string{c.Thing, c.LinkOrKind}
	if c.Object != "" {
		args = append(args, c.Object)
	}
	return whyFact(e.r, e.opts, c.Facts, args)
}
