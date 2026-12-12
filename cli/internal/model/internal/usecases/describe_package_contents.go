// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
)

// DescribePackageContentsArgs gives the package to describe.
type DescribePackageContentsArgs struct {
	// Package is the package to work on.
	Package definitions.Package
}

// DescribePackageContentsResult is what a package holds, for a tool that
// shows it and edits it: its files of definitions, its tags, its
// dependencies and its stylesheets, with a version of its files that
// changes with each change to them.
type DescribePackageContentsResult struct {
	Package      string
	Version      string
	FilesVersion string
	// DefsFiles are the files of defs/, as paths from the package's folder.
	DefsFiles   []string
	Tags        []definitions.TagDecl
	DependsOn   []definitions.Dependency
	Stylesheets []StylesheetSummary
	// Diagnostics are the problems that the load found. A package with
	// problems is still described, as far as it can be read.
	Diagnostics []definitions.Diagnostic
}

// StylesheetSummary names one stylesheet in styles/.
type StylesheetSummary struct {
	Name        string
	Title       string
	Description string
}

// stylesDir is the folder of the stylesheets of of-lang ui.
const stylesDir = "styles"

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
	styles, err := listStylesheets(args.Package.Files)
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
		Stylesheets:  styles,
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

// listStylesheets returns the stylesheets in styles/, by name. A stylesheet
// that is not YAML is still listed, with its name as its title: what is wrong
// with it is for the map to show.
func listStylesheets(files fs.FS) ([]StylesheetSummary, error) {
	entries, err := fs.ReadDir(files, stylesDir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return []StylesheetSummary{}, nil
	case err != nil:
		return nil, fmt.Errorf("read %s/: %w", stylesDir, err)
	}
	out := []StylesheetSummary{}
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".yaml")
		if e.IsDir() || !ok {
			continue
		}
		data, err := fs.ReadFile(files, path.Join(stylesDir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s/%s: %w", stylesDir, e.Name(), err)
		}
		var head struct {
			Title       string `yaml:"title"`
			Description string `yaml:"description"`
		}
		if yaml.Unmarshal(data, &head) != nil || head.Title == "" {
			head.Title = name
		}
		out = append(out, StylesheetSummary{Name: name, Title: head.Title, Description: head.Description})
	}
	return out, nil
}
