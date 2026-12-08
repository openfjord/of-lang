// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/names"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
)

// DescribePackageArgs gives the package to describe.
type DescribePackageArgs struct {
	// Package is the package to work on.
	Package definitions.Package
}

// DescribePackageResult describes the package as a whole, as pkg info shows
// it.
type DescribePackageResult struct {
	Package     string
	Version     string
	Authors     []string
	Purpose     string
	Defines     map[definitions.Sort]int
	RuleTypes   map[definitions.RuleType]int
	Exports     definitions.Exports
	DependsOn   []definitions.Dependency
	Diagnostics []definitions.Diagnostic
}

// DescribePackage describes the package as a whole: its name, version and
// authors, what it defines and exports, and what it uses from each of its
// dependencies.
func DescribePackage(deps definitions.Dependencies, ctx context.Context, args DescribePackageArgs) (DescribePackageResult, error) {
	pr, ds, err := setup.Prepare(deps, ctx, args.Package)
	if err != nil || len(ds) > 0 {
		return DescribePackageResult{Diagnostics: ds}, err
	}
	w := pr.Loaded.World
	man := w.Packages[w.Root].Manifest
	info := DescribePackageResult{
		Package: man.Package, Version: man.Version, Authors: []string{}, Purpose: man.Purpose,
		Defines: map[definitions.Sort]int{}, RuleTypes: map[definitions.RuleType]int{},
		Exports: man.Exports, DependsOn: []definitions.Dependency{},
	}
	for _, a := range man.Authors {
		info.Authors = append(info.Authors, formatAuthor(a))
	}
	for _, r := range names.ListDefined(pr.Loaded) {
		info.Defines[r.Sort]++
		if r.Sort == definitions.SortRule {
			info.RuleTypes[w.Statements[r.Q].Type]++
		}
	}
	for _, name := range names.SortKeys(man.DependsOn) {
		uses, err := listUses(pr, name)
		if err != nil {
			return DescribePackageResult{}, err
		}
		if uses == nil {
			uses = []string{}
		}
		info.DependsOn = append(info.DependsOn, definitions.Dependency{Package: name, Range: man.DependsOn[name], Uses: uses})
	}
	return info, nil
}

func formatAuthor(a definitions.Author) string {
	s := a.Name
	if a.Email != "" {
		s += " <" + a.Email + ">"
	}
	if a.URL != "" {
		s += " (" + a.URL + ")"
	}
	return s
}

// listUses returns the names that the root package's files (definitions,
// examples and tests) import from another package, in file order.
func listUses(pr setup.Prepared, pkg string) ([]string, error) {
	w := pr.Loaded.World
	root := w.Packages[w.Root]
	var out []string
	for _, path := range slices.Concat(root.Files, root.Examples, root.Tests) {
		f, ok := pr.Loaded.Files[path]
		if !ok {
			read, _, err := source.ReadFile(pr.Loaded.Source, path)
			if err != nil {
				return nil, err
			}
			f = read
		}
		for _, imp := range f.Imports {
			if imp.From != "pkg:"+pkg {
				continue
			}
			for _, u := range imp.Uses {
				if !slices.Contains(out, u.Name) {
					out = append(out, u.Name)
				}
			}
		}
	}
	return out, nil
}
