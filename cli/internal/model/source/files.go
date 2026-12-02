// SPDX-License-Identifier: Apache-2.0

package source

import (
	"errors"
	"io/fs"
	"path"
	"strings"
)

// Package is one package as its reader gives it. The model does not know
// where packages live or how they are read: whoever calls it chooses that,
// and gives each package as its files.
type Package struct {
	// Origin names the package for the caller. The model never looks inside
	// it; every path of a file it reports is Origin, a slash, and the path of
	// the file within the package. It is a clean path: path.Clean leaves it
	// as it is.
	Origin string
	// Files are the files of the package, by their paths within it.
	Files fs.FS
}

// Content is one file that the caller gives the model whole, such as a
// file of facts to run. Path names it the way the paths of package files
// are named, so that a document from a package's tests/ or examples/ is
// known as one.
type Content struct {
	Path string
	Data []byte
}

// ErrPackageNotFound is what a reader of packages returns for a package it
// does not have.
var ErrPackageNotFound = errors.New("not found")

// ReadFileFunc reads a whole file.
type ReadFileFunc func(path string) ([]byte, error)

// ReadDirFunc lists the entries of a folder, sorted by name.
type ReadDirFunc func(path string) ([]fs.DirEntry, error)

// ExistsFunc says whether a file or a folder exists.
type ExistsFunc func(path string) bool

// Files reads the files of the packages that a load has read, by the paths
// that the model reports.
type Files struct {
	ReadFile ReadFileFunc
	ReadDir  ReadDirFunc
	Exists   ExistsFunc
}

// View gives the files of some packages. A path that is in none of them
// does not exist.
func View(pkgs ...Package) Files {
	held := append([]Package(nil), pkgs...)
	return Files{
		ReadFile: func(path string) ([]byte, error) {
			pkg, rel, ok := locate(held, path)
			if !ok {
				return nil, &fs.PathError{Op: "read", Path: path, Err: fs.ErrNotExist}
			}
			return fs.ReadFile(pkg.Files, rel)
		},
		ReadDir: func(path string) ([]fs.DirEntry, error) {
			pkg, rel, ok := locate(held, path)
			if !ok {
				return nil, &fs.PathError{Op: "readdir", Path: path, Err: fs.ErrNotExist}
			}
			return fs.ReadDir(pkg.Files, rel)
		},
		Exists: func(path string) bool {
			pkg, rel, ok := locate(held, path)
			if !ok {
				return false
			}
			_, err := fs.Stat(pkg.Files, rel)
			return err == nil
		},
	}
}

// locate finds the package that holds a path, and the path within it. The
// longest origin wins, so a package inside another one's folder is found.
func locate(pkgs []Package, path string) (Package, string, bool) {
	var found Package
	rel, ok := "", false
	for _, pkg := range pkgs {
		var r string
		switch {
		case path == pkg.Origin:
			r = "."
		case strings.HasPrefix(path, pkg.Origin+"/"):
			r = strings.TrimPrefix(path, pkg.Origin+"/")
		default:
			continue
		}
		if !ok || len(pkg.Origin) > len(found.Origin) {
			found, rel, ok = pkg, r, true
		}
	}
	return found, rel, ok
}

// Beside names the file that rel names from the folder of file, as a link or
// a file: import does.
func Beside(file, rel string) string {
	return path.Join(path.Dir(file), rel)
}

// Within says whether file is inside the folder dir.
func Within(dir, file string) bool {
	return strings.HasPrefix(file, dir+"/")
}
