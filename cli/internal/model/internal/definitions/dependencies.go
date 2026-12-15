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

// ReadJournalFunc reads the journal of a package's edits: what of-lang ui
// keeps to undo and redo them. It returns nothing, and no error, when the
// package has no journal yet.
type ReadJournalFunc func(ctx context.Context, pkg Package) ([]byte, error)

// WriteJournalFunc writes the journal of a package's edits, replacing what
// it held. The journal is local state: it is never part of the package.
type WriteJournalFunc func(ctx context.Context, pkg Package, data []byte) error

// Dependencies are every way the model reaches outside itself. The caller
// fills them in. Without ReadJournal and WriteJournal, edits keep no
// journal, and there is nothing to undo.
type Dependencies struct {
	ReadDependency    ReadDependencyFunc
	WritePackageFile  WritePackageFileFunc
	MakePackageFolder MakePackageFolderFunc
	RemovePackageFile RemovePackageFileFunc
	ReadJournal       ReadJournalFunc
	WriteJournal      WriteJournalFunc
}

// ErrPackageNotFound is the error a package reader returns when it does not
// have the package asked for.
var ErrPackageNotFound = errors.New("not found")
