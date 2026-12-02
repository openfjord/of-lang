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

// localPackage binds the ports of the model to the package in a folder: the
// command line works in local package mode. Dependencies are looked for in
// searchDirs, or else in the folder that holds the package.
func localPackage(dir string, searchDirs []string) model.Dependencies {
	return model.Dependencies{
		ReadPackage: func(context.Context) (source.Package, error) {
			return dal.ReadLocalPackage(dir)
		},
		ReadDependency: func(_ context.Context, name string) (source.Package, error) {
			dirs := searchDirs
			if len(dirs) == 0 {
				abs, err := dal.Abs(dir)
				if err != nil {
					return source.Package{}, fmt.Errorf("resolve %s: %w", dir, err)
				}
				dirs = []string{filepath.Dir(abs)}
			}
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
func packageHere(searchDirs []string) (model.Dependencies, error) {
	return packageAround(".", searchDirs)
}

// packageAt binds the ports of the model to the package in a folder, or,
// with no folder, to the package of the working folder.
func packageAt(dir string, searchDirs []string) (model.Dependencies, error) {
	if dir == "" {
		return packageHere(searchDirs)
	}
	return localPackage(dir, searchDirs), nil
}

// packageAround binds the ports of the model to the nearest package from a
// folder up.
func packageAround(dir string, searchDirs []string) (model.Dependencies, error) {
	found, err := dal.FindLocalPackage(dir)
	if err != nil {
		return model.Dependencies{}, err
	}
	return localPackage(found, searchDirs), nil
}

// readFacts reads a file of facts that the command line names, to give it to
// the model whole. Its path is named as the model names the files of a local
// package.
func readFacts(path string) (source.Content, error) {
	abs, err := dal.Abs(path)
	if err != nil {
		return source.Content{}, fmt.Errorf("resolve %s: %w", path, err)
	}
	data, err := dal.ReadFile(abs)
	if err != nil {
		return source.Content{}, fmt.Errorf("read %s: %w", abs, err)
	}
	return source.Content{Path: filepath.ToSlash(abs), Data: data}, nil
}
