// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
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

// CheckPackage checks a package: its definitions, its docs, and the files of
// facts in its examples/ folder. If the package has a pending change, it is
// checked twice, once with the change and once without, and a problem that
// appears only without the change is marked as such.
func CheckPackage(ctx context.Context, deps definitions.Dependencies, args CheckPackageArgs) (CheckPackageResult, error) {
	l, ds, err := setup.CheckVersion(ctx, deps, args.Package, source.WithChange)
	if err != nil {
		return CheckPackageResult{}, err
	}
	if !l.HasChange {
		return CheckPackageResult{Diagnostics: ds}, nil
	}
	_, without, err := setup.CheckVersion(ctx, deps, args.Package, source.WithoutChange)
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
