// SPDX-License-Identifier: Apache-2.0

// Package setup gets a package ready for the use cases: it loads and checks
// the package, runs its rules or its tests, and gathers the facts in its
// docs/examples/ folder.
package setup

import (
	"context"
	"errors"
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
// in its docs/examples/ folder. It does not run the rules over the facts; RunRules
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

// ErrNoFacts is the error for why and explain with no file of facts. The
// files in docs/examples/ describe particular cases, not the package, so
// they are not looked in.
var ErrNoFacts = errors.New("name a file of facts with --facts: the package has no facts of its own")

// LoadFacts returns the facts that ShowThing and ExplainFact look in: the
// file of facts the user names, with what the rules derive from it.
func LoadFacts(p Prepared, given definitions.Content) (g definitions.Graph, ds []definitions.Diagnostic, err error) {
	if given.Path == "" {
		return g, nil, ErrNoFacts
	}
	f, ds := facts.Parse(p.Loaded, given)
	if diag.HasErrors(ds) {
		return g, diag.Errors(ds), nil
	}
	return engine.Run(p.Loaded.World, p.Strata, f.Graph).Graph, nil, nil
}

// ReportNotFound returns the error for a thing that the facts do not have.
func ReportNotFound(id string, given definitions.Content) error {
	return definitions.NotFoundError{ID: id, Path: given.Path}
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

// examine checks the definitions of the package, and finds the definitions
// that nothing connects to the rest of the package (PK21).
func examine(l load.Loaded) []definitions.Diagnostic {
	return diag.Sort(append(check.Examine(l.Source, l.World), check.FindOrphans(l)...))
}
