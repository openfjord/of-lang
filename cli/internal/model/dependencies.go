// SPDX-License-Identifier: Apache-2.0

// Package model is what the tool does with the language: each use case, as a
// function that returns data. It does not know how it is called — from the
// command line, from the API of the web interface, or otherwise — nor where
// packages live or how they are read. Its caller binds those choices into
// the ports in Dependencies.
package model

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/model/source"
)

// ReadPackageFunc reads the package that a use case is about. The caller
// chose which one it is.
type ReadPackageFunc func(ctx context.Context) (source.Package, error)

// ReadDependencyFunc reads a package that another one depends on, by its
// name. It returns source.ErrPackageNotFound when there is no such package.
type ReadDependencyFunc func(ctx context.Context, name string) (source.Package, error)

// WritePackageFileFunc writes a whole file of the package that a use case is
// about, by its path within the package, replacing what it held.
type WritePackageFileFunc func(ctx context.Context, file string, data []byte) error

// MakePackageFolderFunc makes a folder of the package that a use case is
// about, by its path within the package.
type MakePackageFolderFunc func(ctx context.Context, folder string) error

// DefaultAuthorFunc gives the author that a new package is offered.
type DefaultAuthorFunc func(ctx context.Context) string

// Dependencies are the ports of the model: every way it reaches outside
// itself.
type Dependencies struct {
	ReadPackage       ReadPackageFunc
	ReadDependency    ReadDependencyFunc
	WritePackageFile  WritePackageFileFunc
	MakePackageFolder MakePackageFolderFunc
	DefaultAuthor     DefaultAuthorFunc
}
