// SPDX-License-Identifier: Apache-2.0

// Package setup gets a package ready for the use cases: it loads and checks
// the package, runs its rules or its tests, and gathers the facts in its
// examples/ folder.
package setup

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/check"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/facts"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/suite"
)

// Prepared is a loaded package ready to run.
type Prepared struct {
	// Loaded is the package and every package it depends on.
	Loaded load.Loaded
	// Strata are the package's rules, in the order they run.
	Strata [][]definitions.QName
}

// loadPackage reads the use case's package and every package it depends on.
func loadPackage(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package) (load.Loaded, []definitions.Diagnostic, error) {
	return load.Read(pkg, load.Options{
		ReadDependency: func(from definitions.Package, name string) (definitions.Package, error) {
			return deps.ReadDependency(ctx, from, name)
		},
	})
}

// Prepare loads and checks the package.
// Diagnostics mean the package cannot be run. They are errors only: a
// warning, which involves a future statement, does not stop the package
// from running (FU4), and the check reports it.
func Prepare(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package) (Prepared, []definitions.Diagnostic, error) {
	l, ds, err := loadPackage(deps, ctx, pkg)
	if err != nil || diag.HasErrors(ds) {
		return Prepared{Loaded: l}, diag.Errors(ds), err
	}
	if ds := l.Futures.Mark(examine(l)); diag.HasErrors(ds) {
		return Prepared{Loaded: l}, diag.Errors(ds), nil
	}
	strata, ds := engine.Stratify(l.World)
	return Prepared{Loaded: l, Strata: strata}, diag.Sort(diag.Errors(l.Futures.Mark(ds))), nil
}

// Check loads and checks the package: its definitions and each file of facts
// in its examples/ folder. It does not run the rules over the facts; RunRules
// does that.
func Check(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package) (load.Loaded, []definitions.Diagnostic, error) {
	l, ds, err := loadPackage(deps, ctx, pkg)
	if err != nil || diag.HasErrors(ds) {
		return l, ds, err
	}
	ds = append(ds, l.Futures.Mark(examine(l))...)
	for _, path := range l.World.Packages[l.World.Root].Examples {
		_, fds, err := facts.Read(l, path)
		if err != nil {
			return l, nil, err
		}
		ds = append(ds, fds...)
	}
	return l, diag.Sort(ds), nil
}

// RunRules prepares the package and runs the rules over one file of facts.
// An unused import in the file (FL20) does not stop the rules from running;
// it is reported among the result's problems.
func RunRules(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package, c definitions.Content) (Prepared, facts.File, definitions.Result, []definitions.Diagnostic, error) {
	p, ds, err := Prepare(deps, ctx, pkg)
	if err != nil || len(ds) > 0 {
		return p, facts.File{}, definitions.Result{}, ds, err
	}
	f, ds := facts.Parse(p.Loaded, c)
	if len(facts.FilterBlocking(f, ds)) > 0 {
		return p, f, definitions.Result{}, diag.Sort(ds), nil
	}
	res := f.Futures.MarkResult(engine.Run(p.Loaded.World, p.Strata, f.Graph))
	var warnings []definitions.Diagnostic
	for _, d := range ds {
		if d.Warning && !slices.Contains(f.Unused, d) {
			warnings = append(warnings, d)
		}
	}
	res.Problems = diag.Sort(slices.Concat(f.Unused, warnings, res.Problems))
	return p, f, res, nil, nil
}

// RunTests runs every test in the package and returns the package's world
// with the outcome of each test.
func RunTests(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package) (definitions.World, []definitions.Outcome, []definitions.Diagnostic, error) {
	pr, ds, err := Prepare(deps, ctx, pkg)
	if err != nil || len(ds) > 0 {
		return definitions.World{}, nil, ds, err
	}
	outcomes, ds, err := suite.Run(pr.Loaded, pr.Strata)
	if err != nil || diag.HasErrors(ds) {
		return definitions.World{}, nil, diag.Errors(ds), err
	}
	return pr.Loaded.World, outcomes, nil, nil
}

// LoadExampleFacts returns the facts that ShowThing and ExplainFact look in:
// the file of facts the user names, if any, or else all the files in examples/
// that the rules accept, merged. rejected lists the files the rules reject,
// which are left out.
func LoadExampleFacts(p Prepared, given definitions.Content) (g definitions.Graph, rejected []string, ds []definitions.Diagnostic, err error) {
	if given.Path != "" {
		f, ds := facts.Parse(p.Loaded, given)
		if diag.HasErrors(ds) {
			return g, nil, diag.Errors(ds), nil
		}
		return engine.Run(p.Loaded.World, p.Strata, f.Graph).Graph, nil, nil, nil
	}
	all := engine.MakeGraph()
	for _, file := range p.Loaded.World.Packages[p.Loaded.World.Root].Examples {
		f, fds, err := facts.Read(p.Loaded, file)
		if err != nil {
			return g, nil, nil, err
		}
		if diag.HasErrors(fds) {
			ds = append(ds, diag.Errors(fds)...)
			continue
		}
		res := f.Futures.MarkResult(engine.Run(p.Loaded.World, p.Strata, f.Graph))
		if hasErrorViolations(res) || diag.HasErrors(res.Problems) {
			rejected = append(rejected, file)
			continue
		}
		for _, id := range f.Graph.Nodes {
			engine.AddNode(&all, id, f.Graph.Pos[id])
		}
		for _, fact := range f.Graph.Order {
			engine.Add(&all, fact, f.Graph.Reasons[fact.Identify()])
		}
	}
	if len(ds) > 0 {
		return g, nil, diag.Sort(ds), nil
	}
	return engine.Run(p.Loaded.World, p.Strata, all).Graph, rejected, nil, nil
}

// ReportNotFound returns the error for a thing the facts do not have, naming a
// rejected file in examples/ that has it, if there is one.
func ReportNotFound(p Prepared, id string, given definitions.Content, rejected []string) error {
	if given.Path != "" {
		return definitions.NotFoundError{ID: id, Path: given.Path}
	}
	for _, file := range rejected {
		f, _, err := facts.Read(p.Loaded, file)
		if err == nil && engine.HasNode(f.Graph, id) {
			return definitions.NotFoundError{ID: id, OnlyIn: file}
		}
	}
	return definitions.NotFoundError{ID: id}
}

// ReportNotAPackage returns an error if the package already has a manifest,
// naming the manifest it has.
func ReportNotAPackage(pkg definitions.Package) error {
	for _, name := range load.ManifestNames {
		if _, err := fs.Stat(pkg.Files, name); err == nil {
			return fmt.Errorf("%s is already a package: it has %s", pkg.Origin, name)
		}
	}
	for _, old := range slices.Sorted(maps.Keys(load.OldManifestNames)) {
		if _, err := fs.Stat(pkg.Files, old); err == nil {
			return fmt.Errorf("%s is already a package: it has %s, the old name of the manifest; rename it to %s", pkg.Origin, old, load.OldManifestNames[old])
		}
	}
	return nil
}

// hasErrorViolations reports whether a run has a violation that is an error,
// not a warning.
func hasErrorViolations(res definitions.Result) bool {
	return slices.ContainsFunc(res.Violations, func(v definitions.Violation) bool { return !v.Warning })
}

// examine checks the definitions of the package, and finds the definitions
// that nothing connects to the rest of the package (PK21).
func examine(l load.Loaded) []definitions.Diagnostic {
	return diag.Sort(append(check.Examine(l.Source, l.World), check.FindOrphans(l)...))
}
