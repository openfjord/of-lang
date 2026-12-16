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
var ErrNoPackage = errors.New("no package.of.yaml")

// FindLocalPackage returns the nearest folder with a manifest, from the
// absolute folder start up. The caller says where it looked.
func FindLocalPackage(start string) (string, error) {
	return findLocalPackage(start)
}

// OpenWindow opens a page in an app window of Chrome, Edge, Chromium or
// Brave, the first that it finds, or else in the default browser. It
// returns what opened the page.
func OpenWindow(url string) (string, error) {
	return openWindow(url)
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

// DependencyPlaces are the places outside the packages themselves where the
// tool looks for a dependency (PK9): the root package, whose
// .of-lang/packages/ folder it reads, the home folder, whose
// .of-lang/packages/ folder it reads, and the folders that --packages names.
// Every folder is absolute; Home is "" when there is none.
type DependencyPlaces struct {
	Root    string
	Home    string
	Folders []string
}

// ReadLocalDependency gives the package with a name that the package in the
// folder from depends on. It looks in from's packages/ folder, then in the
// packages/ folder of the package that embeds from, then in the places, and
// takes the first folder that holds a manifest.
func ReadLocalDependency(places DependencyPlaces, from, name string) (model.Package, error) {
	return readLocalDependency(places, from, name)
}

// FindRootPackage gives the outermost package that embeds the package in a
// folder, or that folder when no package embeds it.
func FindRootPackage(dir string) string {
	return findRootPackage(dir)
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

// ReadJournal reads the journal of the edits of the package in a folder. It
// is in the folder .of-lang/journal/ of the outermost package. It returns
// nothing, and no error, when there is no journal.
func ReadJournal(dir string) ([]byte, error) {
	return readJournal(dir)
}

// WriteJournal writes the journal of the edits of the package in a folder.
// The folder .of-lang/journal/ holds a .gitignore that ignores all of it, so
// that version control never takes the journal.
func WriteJournal(dir string, data []byte) error {
	return writeJournal(dir, data)
}
