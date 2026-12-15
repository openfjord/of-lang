// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/uimap"
)

// DescribePackageContentsArgs gives the package to describe.
type DescribePackageContentsArgs struct {
	// Package is the package to work on.
	Package definitions.Package
}

// DescribePackageContentsResult is what a package holds, for a tool that
// shows it and edits it: its files of definitions, its tags, its
// dependencies and the files of its views/, with a version of its files that
// changes with each change to them.
type DescribePackageContentsResult struct {
	Package      string
	Version      string
	FilesVersion string
	// DefsFiles are the files of defs/, as paths from the package's folder.
	DefsFiles []string
	Tags      []definitions.TagDecl
	DependsOn []definitions.Dependency
	Views     []ViewSummary
	// Diagnostics are the problems that the load found. A package with
	// problems is still described, as far as it can be read.
	Diagnostics []definitions.Diagnostic
}

// ViewSummary names one file of views/: a view or a stylesheet.
type ViewSummary struct {
	Name string
	// Is is uimap.IsView or uimap.IsStylesheet, or "" when the file does
	// not say.
	Is          string
	Title       string
	Description string
}

// DescribePackageContents describes what a package holds. Unlike the use
// cases that run the package, it does not stop at problems: a tool that
// edits the package must show it while it is broken.
func DescribePackageContents(deps definitions.Dependencies, ctx context.Context, args DescribePackageContentsArgs) (DescribePackageContentsResult, error) {
	l, ds, err := load.Read(args.Package, load.Options{
		ReadDependency: func(from definitions.Package, name string) (definitions.Package, error) {
			return deps.ReadDependency(ctx, from, name)
		},
		Version: source.WithChange,
	})
	if err != nil {
		return DescribePackageContentsResult{}, err
	}
	version, err := hashFiles(args.Package.Files)
	if err != nil {
		return DescribePackageContentsResult{}, err
	}
	views, err := listViews(args.Package.Files)
	if err != nil {
		return DescribePackageContentsResult{}, err
	}
	root := l.World.Packages[l.World.Root]
	man := root.Manifest
	return DescribePackageContentsResult{
		Package:      man.Package,
		Version:      man.Version,
		FilesVersion: version,
		DefsFiles:    listRelativePaths(root.Dir, root.Files),
		Tags:         slices.Clone(man.Tags),
		DependsOn:    listDependencies(man.DependsOn),
		Views:        views,
		Diagnostics:  diag.Sort(ds),
	}, nil
}

// listRelativePaths returns files as paths from the folder that holds them.
func listRelativePaths(dir string, files []string) []string {
	out := make([]string, 0, len(files))
	for _, f := range files {
		out = append(out, strings.TrimPrefix(f, dir+"/"))
	}
	return out
}

// listDependencies returns the dependencies of a manifest, by name.
func listDependencies(dependsOn map[string]string) []definitions.Dependency {
	out := make([]definitions.Dependency, 0, len(dependsOn))
	for _, name := range slices.Sorted(maps.Keys(dependsOn)) {
		out = append(out, definitions.Dependency{Package: name, Range: dependsOn[name]})
	}
	return out
}

// hashFiles returns a hash of every file of a package, its path and its
// bytes: it changes when any file changes, appears or goes.
func hashFiles(files fs.FS) (string, error) {
	version, _, err := hashEachFile(files)
	return version, err
}

// hashEachFile returns the version of all the files, and a hash of each
// file by its path, so a caller can tell which files changed.
func hashEachFile(files fs.FS) (string, map[string]string, error) {
	h := sha256.New()
	each := map[string]string{}
	err := fs.WalkDir(files, ".", func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && strings.HasPrefix(d.Name(), ".") && p != ".":
			return fs.SkipDir
		case d.IsDir():
			return nil
		}
		data, err := fs.ReadFile(files, p)
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", p, len(data))
		h.Write(data)
		sum := sha256.Sum256(data)
		each[p] = hex.EncodeToString(sum[:8])
		return nil
	})
	if err != nil {
		return "", nil, fmt.Errorf("read the files of the package: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil))[:16], each, nil
}

// listViews returns the files of views/, by name. A file that cannot be
// read is still listed, with its name as its title: what is wrong with it is
// for the check to say.
func listViews(files fs.FS) ([]ViewSummary, error) {
	views, err := uimap.ReadViews(files)
	if err != nil {
		return nil, err
	}
	out := []ViewSummary{}
	for _, name := range slices.Sorted(maps.Keys(views.Files)) {
		f := views.Files[name]
		title := f.Title
		if title == "" {
			title = name
		}
		out = append(out, ViewSummary{Name: name, Is: f.Is, Title: title, Description: f.Description})
	}
	return out, nil
}
