// SPDX-License-Identifier: Apache-2.0

package definitions

import (
	"errors"
	"io/fs"
)

// Package is one package as its reader provides it. The model does not know
// where packages live or how they are read: the caller decides that and
// passes each package in as its files.
type Package struct {
	// Origin names the package for the caller. The model never looks inside
	// it; every file path the model reports is Origin, a slash, and the
	// file's path within the package. Origin is a clean path: path.Clean
	// leaves it unchanged.
	Origin string
	// Files holds the package's files, by their paths within the package.
	Files fs.FS
}

// Content is one file the caller passes to the model whole, such as a file
// of facts to run. Path names it the same way package files are named, so
// that a document from a package's tests/ or examples/ folder is recognized
// as one.
type Content struct {
	Path string
	Data []byte
}

// ErrPackageNotFound is the error a package reader returns when it does not
// have the package asked for.
var ErrPackageNotFound = errors.New("not found")
