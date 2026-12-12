// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/uimap"
)

// ErrVersionConflict is the error of an edit made against a version of the
// files that is no longer the version on disk.
var ErrVersionConflict = errors.New("the files changed since this version")

// ErrNotFound is the error when a definition or a stylesheet does not
// exist.
var ErrNotFound = errors.New("not found")

// ErrReadOnly is the error of an edit to a definition of a dependency.
var ErrReadOnly = errors.New("a definition of a dependency, which of-lang ui does not edit")

// BadEditError is an edit that cannot apply, with why.
type BadEditError struct {
	Reason string
}

// Error returns why the edit cannot apply.
func (e BadEditError) Error() string {
	return e.Reason
}

// Problem is what is wrong with a package or a stylesheet, as of-lang ui
// shows it.
type Problem = uimap.Problem

// loadLeniently loads a package and its dependencies, even when it has
// problems: a tool that edits a package must show it while it is broken.
func loadLeniently(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package) (load.Loaded, []definitions.Diagnostic, error) {
	return load.Read(pkg, load.Options{
		ReadDependency: func(from definitions.Package, name string) (definitions.Package, error) {
			return deps.ReadDependency(ctx, from, name)
		},
		Version: source.WithChange,
	})
}

// checkVersion refuses an edit made against an older version of the files.
func checkVersion(pkg definitions.Package, base string) error {
	now, err := hashFiles(pkg.Files)
	if err != nil {
		return err
	}
	if base != now {
		return fmt.Errorf("%w: %s, now %s", ErrVersionConflict, base, now)
	}
	return nil
}

// ReadFilesVersion returns the version of the files of a package, which
// changes with each change to them.
func ReadFilesVersion(pkg definitions.Package) (string, error) {
	return hashFiles(pkg.Files)
}

// ReadFileVersions returns the version of the files of a package, and a
// hash of each file by its path.
func ReadFileVersions(pkg definitions.Package) (string, map[string]string, error) {
	return hashEachFile(pkg.Files)
}

// readPackageFile reads one file of a package.
func readPackageFile(pkg definitions.Package, file string) ([]byte, error) {
	data, err := fs.ReadFile(pkg.Files, file)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}
	return data, nil
}

// makeProblems turns diagnostics into problems, with paths from the
// package's folder.
func makeProblems(pkg definitions.Package, ds []definitions.Diagnostic) []Problem {
	out := make([]Problem, 0, len(ds))
	for _, d := range ds {
		sev := "error"
		if d.Warning {
			sev = "warning"
		}
		out = append(out, Problem{
			Severity: sev, Rule: d.Rule, Message: d.Message,
			File: strings.TrimPrefix(d.Pos.File, pkg.Origin+"/"), Line: d.Pos.Line,
		})
	}
	return out
}

// checkAfterEdit checks the package as it is now, and returns its version
// and problems: the answer to every edit.
func checkAfterEdit(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package) (EditResult, error) {
	version, err := hashFiles(pkg.Files)
	if err != nil {
		return EditResult{}, err
	}
	checked, err := CheckPackage(deps, ctx, CheckPackageArgs{Package: pkg})
	if err != nil {
		return EditResult{}, err
	}
	return EditResult{Version: version, Problems: makeProblems(pkg, checked.Diagnostics)}, nil
}

// EditResult is the answer to every edit: the version of the files after
// it, and what a check of the package finds.
type EditResult struct {
	Version  string
	Problems []Problem
}
