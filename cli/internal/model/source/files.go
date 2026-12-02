// SPDX-License-Identifier: Apache-2.0

package source

import "io/fs"

// ReadFileFunc reads a whole file.
type ReadFileFunc func(path string) ([]byte, error)

// ReadDirFunc lists the entries of a folder, sorted by name.
type ReadDirFunc func(path string) ([]fs.DirEntry, error)

// ExistsFunc says whether a file or a folder exists.
type ExistsFunc func(path string) bool

// AbsFunc makes a path absolute, from the working folder.
type AbsFunc func(path string) (string, error)

// Files is how the model reaches the file system. The model never opens a
// file itself: whoever calls it gives these functions.
type Files struct {
	ReadFile ReadFileFunc
	ReadDir  ReadDirFunc
	Exists   ExistsFunc
	Abs      AbsFunc
}
