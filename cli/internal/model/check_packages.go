// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/source"
)

// CheckPackagesParams names the packages to check. With no folder, it is the
// package of the working folder.
type CheckPackagesParams struct {
	Dirs       []string
	SearchDirs []string
}

// CheckPackages checks the definitions, the docs and the files of facts in
// examples/ of each package. A package with a pending change is checked
// twice, with the change and without it; a problem that only the version
// without the change has says so.
func CheckPackages(_ context.Context, deps Dependencies, p CheckPackagesParams) ([]diag.Diagnostic, error) {
	dirs := p.Dirs
	if len(dirs) == 0 {
		dir, err := findPackage(deps, ".")
		if err != nil {
			return nil, err
		}
		dirs = []string{dir}
	}
	for _, d := range dirs {
		if deps.IsFile(d) {
			return nil, NotAFolderError{Path: d}
		}
	}
	var all []diag.Diagnostic
	for _, dir := range dirs {
		l, ds, err := checkVersion(deps, dir, p.SearchDirs, source.WithChange)
		if err != nil {
			return nil, err
		}
		all = append(all, ds...)
		if !l.HasChange {
			continue
		}
		_, without, err := checkVersion(deps, dir, p.SearchDirs, source.WithoutChange)
		if err != nil {
			return nil, err
		}
		for _, d := range without {
			if !slices.Contains(ds, d) {
				d.Message = "without the pending change: " + d.Message
				all = append(all, d)
			}
		}
	}
	return diag.Sorted(all), nil
}
