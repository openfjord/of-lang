// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/dal"
	"github.com/openfjord/of-lang/cli/internal/model"
)

// resolve makes a path from the command line absolute, from the working
// folder that the process gave the command. Nothing below the controller
// resolves a path against the working folder of the process.
func resolve(wd, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(wd, path)
}

// localPackage reads the package in a folder and binds the model's
// dependencies for it: the command line works in local package mode. The
// packages it depends on are looked for in searchDirs, or else in the folder
// that holds it. Every folder is absolute.
func localPackage(dir string, searchDirs []string) (model.Package, model.Dependencies) {
	dirs := searchDirs
	if len(dirs) == 0 {
		dirs = []string{filepath.Dir(dir)}
	}
	return dal.ReadLocalPackage(dir), model.Dependencies{
		ReadDependency: func(_ context.Context, name string) (model.Package, error) {
			return dal.ReadLocalDependency(dirs, name)
		},
		WritePackageFile: func(_ context.Context, pkg model.Package, file string, data []byte) error {
			return dal.WriteFile(inPackage(pkg, file), data)
		},
		MakePackageFolder: func(_ context.Context, pkg model.Package, folder string) error {
			return dal.MakeDir(inPackage(pkg, folder))
		},
	}
}

// inPackage is the path on disk of a file in a local package, whose origin
// is its folder.
func inPackage(pkg model.Package, file string) string {
	return filepath.Join(filepath.FromSlash(pkg.Origin), filepath.FromSlash(file))
}

// packageHere reads the package of the working folder: the nearest folder
// with a manifest, from there up.
func packageHere(e env) (model.Package, model.Dependencies, error) {
	return packageAround(e, e.wd)
}

// packageAt reads the package in a folder, or, with no folder, the package
// of the working folder.
func packageAt(e env, dir string) (model.Package, model.Dependencies, error) {
	if dir == "" {
		return packageHere(e)
	}
	pkg, deps := localPackage(resolve(e.wd, dir), e.searchDirs)
	return pkg, deps, nil
}

// packageAround reads the nearest package from a folder up.
func packageAround(e env, dir string) (model.Package, model.Dependencies, error) {
	found, err := findPackage(e, dir)
	if err != nil {
		return model.Package{}, model.Dependencies{}, err
	}
	pkg, deps := localPackage(found, e.searchDirs)
	return pkg, deps, nil
}

// findPackage finds the nearest folder with a manifest from a folder up, and
// names the folder the way the user would when there is none.
func findPackage(e env, dir string) (string, error) {
	abs := resolve(e.wd, dir)
	found, err := dal.FindLocalPackage(abs)
	if err != nil {
		return "", fmt.Errorf("%w in %s or a folder above it", err, e.r.relPath(abs))
	}
	return found, nil
}

// readFacts reads a file of facts that the command line names, to give it to
// the model whole. Its path is named as the model names the files of a local
// package.
func readFacts(e env, path string) (model.Content, error) {
	abs := resolve(e.wd, path)
	data, err := dal.ReadFile(abs)
	if err != nil {
		return model.Content{}, fmt.Errorf("read %s: %w", abs, err)
	}
	return model.Content{Path: filepath.ToSlash(abs), Data: data}, nil
}
