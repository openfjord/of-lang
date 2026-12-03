// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/source"
)

func packageInfoOf(ctx context.Context, deps definitions.Dependencies, args definitions.PackageInfoArgs) (definitions.PackageInfo, []diag.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return definitions.PackageInfo{}, ds, err
	}
	w := pr.loaded.World
	man := w.Packages[w.Root].Manifest
	info := definitions.PackageInfo{
		Package: man.Package, Version: man.Version, Authors: []string{},
		Defines: map[lang.Sort]int{}, RuleTypes: map[lang.RuleType]int{},
		Exports: man.Exports, DependsOn: []definitions.Dependency{},
	}
	for _, a := range man.Authors {
		info.Authors = append(info.Authors, authorText(a))
	}
	for _, r := range defined(pr.loaded) {
		info.Defines[r.Sort]++
		if r.Sort == lang.SortRule {
			info.RuleTypes[w.Statements[r.Q].Type]++
		}
	}
	for _, name := range sortedNames(man.DependsOn) {
		uses, err := uses(pr, name)
		if err != nil {
			return definitions.PackageInfo{}, nil, err
		}
		if uses == nil {
			uses = []string{}
		}
		info.DependsOn = append(info.DependsOn, definitions.Dependency{Package: name, Range: man.DependsOn[name], Uses: uses})
	}
	return info, nil, nil
}

func authorText(a lang.Author) string {
	s := a.Name
	if a.Email != "" {
		s += " <" + a.Email + ">"
	}
	if a.URL != "" {
		s += " (" + a.URL + ")"
	}
	return s
}

// uses returns the names that the root package's files (definitions,
// examples and tests) import from another package, in file order.
func uses(pr prepared, pkg string) ([]string, error) {
	w := pr.loaded.World
	root := w.Packages[w.Root]
	var out []string
	for _, path := range slices.Concat(root.Files, root.Examples, root.Tests) {
		f, ok := pr.loaded.Files[path]
		if !ok {
			read, _, err := source.ReadFile(pr.loaded.Source, path)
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
