// SPDX-License-Identifier: Apache-2.0

package model

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/check"
	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/engine"
	"github.com/openfjord/of-lang/cli/internal/model/facts"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/load"
	"github.com/openfjord/of-lang/cli/internal/model/source"
)

// prepared is a loaded package ready to run.
type prepared struct {
	files  source.Files
	loaded load.Loaded
	strata [][]lang.QName
}

func loadOptions(deps Dependencies, searchDirs []string, v source.Version) load.Options {
	return load.Options{Files: files(deps), SearchDirs: searchDirs, Version: v}
}

// prepare loads and checks a package, as the version with its pending
// change. Diagnostics mean it cannot be run.
func prepare(deps Dependencies, dir string, searchDirs []string) (prepared, []diag.Diagnostic, error) {
	opts := loadOptions(deps, searchDirs, source.WithChange)
	l, ds, err := load.Package(dir, opts)
	if err != nil || len(ds) > 0 {
		return prepared{files: opts.Files, loaded: l}, ds, err
	}
	if ds := check.World(opts.Files, l.World); len(ds) > 0 {
		return prepared{files: opts.Files, loaded: l}, ds, nil
	}
	strata, ds := engine.Stratify(l.World)
	return prepared{files: opts.Files, loaded: l, strata: strata}, diag.Sorted(ds), nil
}

// prepareHere finds the package of the working folder, and prepares it.
func prepareHere(deps Dependencies, searchDirs []string) (prepared, []diag.Diagnostic, error) {
	dir, err := findPackage(deps, ".")
	if err != nil {
		return prepared{}, nil, err
	}
	return prepare(deps, dir, searchDirs)
}

// checkVersion loads and checks one version of a package: its definitions,
// and each file of facts in its examples/. It does not run the rules over
// the facts; RunFacts does.
func checkVersion(deps Dependencies, dir string, searchDirs []string, v source.Version) (load.Loaded, []diag.Diagnostic, error) {
	opts := loadOptions(deps, searchDirs, v)
	l, ds, err := load.Package(dir, opts)
	if err != nil || len(ds) > 0 {
		return l, ds, err
	}
	ds = check.World(opts.Files, l.World)
	for _, path := range l.World.Packages[l.World.Root].Examples {
		_, fds, err := facts.Read(opts.Files, l, path)
		if err != nil {
			return l, nil, err
		}
		ds = append(ds, fds...)
	}
	return l, diag.Sorted(ds), nil
}

// findPackage returns the nearest folder with a manifest, from start up.
func findPackage(deps Dependencies, start string) (string, error) {
	dir, err := deps.Abs(start)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", start, err)
	}
	for {
		for _, name := range load.ManifestNames {
			if deps.Exists(filepath.Join(dir, name)) {
				return dir, nil
			}
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", fmt.Errorf("%w in %s or a folder above it", ErrNoPackage, start)
		}
		dir = up
	}
}

// runFacts loads a package and one file of facts, then runs it. An import
// that the file does not use (FL20) does not keep the rules from running: it
// is among the problems of the result.
func runFacts(deps Dependencies, dir, path string, searchDirs []string) (prepared, facts.File, engine.Result, []diag.Diagnostic, error) {
	p, ds, err := prepare(deps, dir, searchDirs)
	if err != nil || len(ds) > 0 {
		return p, facts.File{}, engine.Result{}, ds, err
	}
	f, ds, err := facts.Read(p.files, p.loaded, path)
	if err != nil || len(facts.Blocking(f, ds)) > 0 {
		return p, f, engine.Result{}, diag.Sorted(ds), err
	}
	res := engine.Run(p.loaded.World, p.strata, f.Graph)
	res.Problems = diag.Sorted(append(slices.Clone(f.Unused), res.Problems...))
	return p, f, res, nil, nil
}
