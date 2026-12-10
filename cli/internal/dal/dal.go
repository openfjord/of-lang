// SPDX-License-Identifier: Apache-2.0

// Package dal is the data access layer: the functions that reach the file
// system and the user's tools. It holds local package mode — a package is a
// folder on disk — and knows files, folders and programs, nothing of
// of-lang.
package dal

import (
	"context"
	"errors"

	"github.com/openfjord/of-lang/cli/internal/model"
)

// FindDefaultAuthor returns the author that git knows, or else the user's
// login.
func FindDefaultAuthor(ctx context.Context) string {
	return findDefaultAuthor(ctx)
}

// ErrNoPackage is the error when no folder, from the start folder up, holds
// a package.
var ErrNoPackage = errors.New("no package.yaml")

// FindLocalPackage returns the nearest folder with a manifest, from the
// absolute folder start up. The caller says where it looked.
func FindLocalPackage(start string) (string, error) {
	return findLocalPackage(start)
}

// IsFile says whether a path is a file, not a folder.
func IsFile(path string) bool {
	return isFile(path)
}

// MakeDir makes a folder, and the folders above it that are missing.
func MakeDir(path string) error {
	return makeDir(path)
}

// ReadFile reads a whole file. Its error names the path; the caller adds
// what it was reading the file for.
func ReadFile(path string) ([]byte, error) {
	return readFile(path)
}

// ReadLocalDependency gives the package with a name: the first folder, in
// one of the search folders, whose manifest names it. The search folders
// are absolute.
func ReadLocalDependency(searchDirs []string, name string) (model.Package, error) {
	return readLocalDependency(searchDirs, name)
}

// ReadLocalPackage gives the package in a folder, by its absolute path. Its
// origin is that path, so the paths the model reports are paths on disk. It
// reads nothing until the model asks for a file.
func ReadLocalPackage(dir string) model.Package {
	return readLocalPackage(dir)
}

// WriteFile writes a whole file, replacing what it held. The caller adds what
// it was writing the file for to its error.
func WriteFile(path string, data []byte) error {
	return writeFile(path, data)
}

// RemoveFile removes a file. A file that is not there is not an error.
func RemoveFile(path string) error {
	return removeFile(path)
}
