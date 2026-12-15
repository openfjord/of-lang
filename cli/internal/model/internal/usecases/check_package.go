// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"path"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/uimap"
)

// CheckPackageArgs gives the package to check.
type CheckPackageArgs struct {
	// Package is the package to work on.
	Package definitions.Package
}

// CheckPackageResult holds the problems the check found.
type CheckPackageResult struct {
	Diagnostics []definitions.Diagnostic
}

// CheckPackage checks a package: its definitions, its docs, the files of
// facts in its examples/ folder, and its views/, whose problems are
// warnings (VW5). If the package has a pending change, it is
// checked twice, once with the change and once without, and a problem that
// appears only without the change is marked as such.
func CheckPackage(deps definitions.Dependencies, ctx context.Context, args CheckPackageArgs) (CheckPackageResult, error) {
	l, ds, err := setup.CheckVersion(deps, ctx, args.Package, source.WithChange)
	if err != nil {
		return CheckPackageResult{}, err
	}
	if !diag.HasErrors(ds) {
		vs, err := checkViews(l, args.Package)
		if err != nil {
			return CheckPackageResult{}, err
		}
		ds = diag.Sort(append(ds, vs...))
	}
	if !l.HasChange {
		return CheckPackageResult{Diagnostics: ds}, nil
	}
	_, without, err := setup.CheckVersion(deps, ctx, args.Package, source.WithoutChange)
	if err != nil {
		return CheckPackageResult{}, err
	}
	all := ds
	for _, d := range without {
		if !slices.Contains(ds, d) {
			d.Message = "without the pending change: " + d.Message
			all = append(all, d)
		}
	}
	return CheckPackageResult{Diagnostics: diag.Sort(all)}, nil
}

// checkViews returns the problems of the views and stylesheets of a
// package, each as a warning (VW5).
func checkViews(l load.Loaded, pkg definitions.Package) ([]definitions.Diagnostic, error) {
	views, err := uimap.ReadViews(pkg.Files)
	if err != nil {
		return nil, err
	}
	dir := l.World.Packages[l.World.Root].Dir
	var out []definitions.Diagnostic
	for _, p := range uimap.Check(l, views) {
		d := diag.Make(definitions.Pos{File: path.Join(dir, p.File), Line: p.Line, Column: min(p.Line, 1)}, p.Rule, "%s", p.Message)
		d.Warning = true
		out = append(out, d)
	}
	return out, nil
}
