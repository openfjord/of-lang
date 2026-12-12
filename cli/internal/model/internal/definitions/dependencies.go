// SPDX-License-Identifier: Apache-2.0

package definitions

import (
	"context"
	"errors"
)

// ReadDependencyFunc reads, by name, a package that the package from depends
// on. Where it looks depends on where from is: its own packages/ folder comes
// first (PK9). It returns ErrPackageNotFound when there is no such package.
type ReadDependencyFunc func(ctx context.Context, from Package, name string) (Package, error)

// WritePackageFileFunc writes a whole file into a package, given the file's
// path within the package, replacing its previous contents.
type WritePackageFileFunc func(ctx context.Context, pkg Package, file string, data []byte) error

// MakePackageFolderFunc makes a folder in a package, given the folder's path
// within the package.
type MakePackageFolderFunc func(ctx context.Context, pkg Package, folder string) error

// RemovePackageFileFunc removes a file from a package, given the file's path
// within the package. A file that is not there is not an error.
type RemovePackageFileFunc func(ctx context.Context, pkg Package, file string) error

// Dependencies are every way the model reaches outside itself. The caller
// fills them in.
type Dependencies struct {
	ReadDependency    ReadDependencyFunc
	WritePackageFile  WritePackageFileFunc
	MakePackageFolder MakePackageFolderFunc
	RemovePackageFile RemovePackageFileFunc
}

// ErrPackageNotFound is the error a package reader returns when it does not
// have the package asked for.
var ErrPackageNotFound = errors.New("not found")
