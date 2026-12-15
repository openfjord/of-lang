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

// bindLocalPackage reads the package in a folder and binds the model's
// dependencies for it: the command line works in local package mode. A
// dependency is looked for in the packages/ folders of the package that
// needs it and of the package that embeds that one, then in .of-lang/packages/
// of the root package and of the home folder, then in the folders of
// --packages (PK9). Every folder is absolute.
func bindLocalPackage(dir string, e Env) (model.Package, model.Dependencies) {
	places := dal.DependencyPlaces{Root: dal.FindRootPackage(dir), Home: e.Home, Folders: e.Packages}
	return dal.ReadLocalPackage(dir), model.Dependencies{
		ReadDependency: func(_ context.Context, from model.Package, name string) (model.Package, error) {
			return dal.ReadLocalDependency(places, filepath.FromSlash(from.Origin), name)
		},
		WritePackageFile: func(_ context.Context, pkg model.Package, file string, data []byte) error {
			return dal.WriteFile(resolvePackageFile(pkg, file), data)
		},
		MakePackageFolder: func(_ context.Context, pkg model.Package, folder string) error {
			return dal.MakeDir(resolvePackageFile(pkg, folder))
		},
		RemovePackageFile: func(_ context.Context, pkg model.Package, file string) error {
			return dal.RemoveFile(resolvePackageFile(pkg, file))
		},
		ReadJournal: func(_ context.Context, pkg model.Package) ([]byte, error) {
			return dal.ReadJournal(filepath.FromSlash(pkg.Origin))
		},
		WriteJournal: func(_ context.Context, pkg model.Package, data []byte) error {
			return dal.WriteJournal(filepath.FromSlash(pkg.Origin), data)
		},
	}
}

// resolvePackageFile returns the path on disk of a file in a local package,
// whose origin is its folder.
func resolvePackageFile(pkg model.Package, file string) string {
	return filepath.Join(filepath.FromSlash(pkg.Origin), filepath.FromSlash(file))
}

// readPackageHere reads the package of the working folder: the nearest folder
// with a manifest, from there up.
func readPackageHere(e Env) (model.Package, model.Dependencies, error) {
	return readPackageAround(e, e.WorkingDir)
}

// readPackageAt reads the package in a folder, or, with no folder, the package
// of the working folder.
func readPackageAt(e Env, dir string) (model.Package, model.Dependencies, error) {
	if dir == "" {
		return readPackageHere(e)
	}
	pkg, deps := bindLocalPackage(resolve(e.WorkingDir, dir), e)
	return pkg, deps, nil
}

// readPackageAround reads the nearest package from a folder up.
func readPackageAround(e Env, dir string) (model.Package, model.Dependencies, error) {
	found, err := findPackage(e, dir)
	if err != nil {
		return model.Package{}, model.Dependencies{}, err
	}
	pkg, deps := bindLocalPackage(found, e)
	return pkg, deps, nil
}

// findPackage finds the nearest folder with a manifest from a folder up, and
// names the folder the way the user would when there is none.
func findPackage(e Env, dir string) (string, error) {
	abs := resolve(e.WorkingDir, dir)
	found, err := dal.FindLocalPackage(abs)
	if err != nil {
		return "", fmt.Errorf("%w in %s or a folder above it", err, reporter{out: e.Out, json: e.JSON, wd: e.WorkingDir}.shortenPath(abs))
	}
	return found, nil
}

// readFacts reads a file of facts that the command line names, to give it to
// the model whole. Its path is named as the model names the files of a local
// package.
func readFacts(e Env, path string) (model.Content, error) {
	abs := resolve(e.WorkingDir, path)
	data, err := dal.ReadFile(abs)
	if err != nil {
		return model.Content{}, fmt.Errorf("read %s: %w", abs, err)
	}
	return model.Content{Path: filepath.ToSlash(abs), Data: data}, nil
}
