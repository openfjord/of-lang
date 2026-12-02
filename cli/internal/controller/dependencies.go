// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/dal"
	"github.com/openfjord/of-lang/cli/internal/model"
	"github.com/openfjord/of-lang/cli/internal/model/source"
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

// localPackage binds the ports of the model to the package in a folder: the
// command line works in local package mode. Dependencies are looked for in
// searchDirs, or else in the folder that holds the package. Every folder is
// absolute.
func localPackage(dir string, searchDirs []string) model.Dependencies {
	dirs := searchDirs
	if len(dirs) == 0 {
		dirs = []string{filepath.Dir(dir)}
	}
	return model.Dependencies{
		ReadPackage: func(context.Context) (source.Package, error) {
			return dal.ReadLocalPackage(dir), nil
		},
		ReadDependency: func(_ context.Context, name string) (source.Package, error) {
			return dal.ReadLocalDependency(dirs, name)
		},
		WritePackageFile: func(_ context.Context, file string, data []byte) error {
			return dal.WriteFile(filepath.Join(dir, filepath.FromSlash(file)), data)
		},
		MakePackageFolder: func(_ context.Context, folder string) error {
			return dal.MakeDir(filepath.Join(dir, filepath.FromSlash(folder)))
		},
		DefaultAuthor: dal.DefaultAuthor,
	}
}

// packageHere binds the ports of the model to the package of the working
// folder: the nearest folder with a manifest, from there up.
func packageHere(e env) (model.Dependencies, error) {
	return packageAround(e, e.wd)
}

// packageAt binds the ports of the model to the package in a folder, or,
// with no folder, to the package of the working folder.
func packageAt(e env, dir string) (model.Dependencies, error) {
	if dir == "" {
		return packageHere(e)
	}
	return localPackage(resolve(e.wd, dir), e.searchDirs), nil
}

// packageAround binds the ports of the model to the nearest package from a
// folder up.
func packageAround(e env, dir string) (model.Dependencies, error) {
	found, err := findPackage(e, dir)
	if err != nil {
		return model.Dependencies{}, err
	}
	return localPackage(found, e.searchDirs), nil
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
func readFacts(e env, path string) (source.Content, error) {
	abs := resolve(e.wd, path)
	data, err := dal.ReadFile(abs)
	if err != nil {
		return source.Content{}, fmt.Errorf("read %s: %w", abs, err)
	}
	return source.Content{Path: filepath.ToSlash(abs), Data: data}, nil
}
