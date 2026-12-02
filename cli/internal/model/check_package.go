// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/source"
)

// CheckPackage checks the definitions, the docs and the files of facts in
// examples/ of the package. A package with a pending change is checked
// twice, with the change and without it; a problem that only the version
// without the change has says so.
func CheckPackage(ctx context.Context, deps Dependencies) ([]diag.Diagnostic, error) {
	l, ds, err := checkVersion(ctx, deps, source.WithChange)
	if err != nil {
		return nil, err
	}
	if !l.HasChange {
		return ds, nil
	}
	_, without, err := checkVersion(ctx, deps, source.WithoutChange)
	if err != nil {
		return nil, err
	}
	all := ds
	for _, d := range without {
		if !slices.Contains(ds, d) {
			d.Message = "without the pending change: " + d.Message
			all = append(all, d)
		}
	}
	return diag.Sorted(all), nil
}
