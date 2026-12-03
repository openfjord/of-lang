// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/source"
)

func checkPackage(ctx context.Context, deps definitions.Dependencies, args definitions.CheckPackageArgs) ([]definitions.Diagnostic, error) {
	l, ds, err := checkVersion(ctx, deps, args.Package, source.WithChange)
	if err != nil {
		return nil, err
	}
	if !l.HasChange {
		return ds, nil
	}
	_, without, err := checkVersion(ctx, deps, args.Package, source.WithoutChange)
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
