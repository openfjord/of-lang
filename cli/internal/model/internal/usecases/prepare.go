// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/check"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/facts"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/source"
)

// prepared is a loaded package ready to run.
type prepared struct {
	loaded load.Loaded
	strata [][]definitions.QName
}

// loadPackage reads the use case's package and every package it depends on,
// in one version: with or without the pending change.
func loadPackage(ctx context.Context, deps definitions.Dependencies, pkg definitions.Package, v source.Version) (load.Loaded, []definitions.Diagnostic, error) {
	return load.Package(pkg, load.Options{
		ReadDependency: func(name string) (definitions.Package, error) { return deps.ReadDependency(ctx, name) },
		Version:        v,
	})
}

// prepare loads and checks the package, with its pending change applied.
// Diagnostics mean the package cannot be run.
func prepare(ctx context.Context, deps definitions.Dependencies, pkg definitions.Package) (prepared, []definitions.Diagnostic, error) {
	l, ds, err := loadPackage(ctx, deps, pkg, source.WithChange)
	if err != nil || len(ds) > 0 {
		return prepared{loaded: l}, ds, err
	}
	if ds := check.World(l.Source, l.World); len(ds) > 0 {
		return prepared{loaded: l}, ds, nil
	}
	strata, ds := engine.Stratify(l.World)
	return prepared{loaded: l, strata: strata}, diag.Sorted(ds), nil
}

// checkVersion loads and checks one version of the package: its definitions
// and each file of facts in its examples/ folder. It does not run the rules
// over the facts; RunFacts does that.
func checkVersion(ctx context.Context, deps definitions.Dependencies, pkg definitions.Package, v source.Version) (load.Loaded, []definitions.Diagnostic, error) {
	l, ds, err := loadPackage(ctx, deps, pkg, v)
	if err != nil || len(ds) > 0 {
		return l, ds, err
	}
	ds = check.World(l.Source, l.World)
	for _, path := range l.World.Packages[l.World.Root].Examples {
		_, fds, err := facts.Read(l, path)
		if err != nil {
			return l, nil, err
		}
		ds = append(ds, fds...)
	}
	return l, diag.Sorted(ds), nil
}

// runRulesOver prepares the package and runs the rules over one file of
// facts. An unused import in the file (FL20) does not stop the rules from
// running; it is reported among the result's problems.
func runRulesOver(ctx context.Context, deps definitions.Dependencies, pkg definitions.Package, c definitions.Content) (prepared, facts.File, definitions.Result, []definitions.Diagnostic, error) {
	p, ds, err := prepare(ctx, deps, pkg)
	if err != nil || len(ds) > 0 {
		return p, facts.File{}, definitions.Result{}, ds, err
	}
	f, ds := facts.Parse(p.loaded, c)
	if len(facts.Blocking(f, ds)) > 0 {
		return p, f, definitions.Result{}, diag.Sorted(ds), nil
	}
	res := engine.Run(p.loaded.World, p.strata, f.Graph)
	res.Problems = diag.Sorted(append(slices.Clone(f.Unused), res.Problems...))
	return p, f, res, nil, nil
}
