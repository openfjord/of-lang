// SPDX-License-Identifier: Apache-2.0

// Package model is what the tool does with the language: each use case of the
// command line, as a function that returns data. It reaches the file system
// only through the ports in Dependencies, and prints nothing.
package model

import "github.com/openfjord/of-lang/cli/internal/model/source"

// WriteFileFunc writes a whole file, replacing what it held.
type WriteFileFunc func(path string, data []byte) error

// MakeDirFunc makes a folder, and the folders above it that are missing.
type MakeDirFunc func(path string) error

// IsFileFunc says whether a path is a file, not a folder.
type IsFileFunc func(path string) bool

// DefaultAuthorFunc gives the author that pkg init offers: the one that git
// knows, or else the user's login.
type DefaultAuthorFunc func() string

// Dependencies are the ports of the model: every way it reaches outside
// itself.
type Dependencies struct {
	ReadFile      source.ReadFileFunc
	ReadDir       source.ReadDirFunc
	Exists        source.ExistsFunc
	Abs           source.AbsFunc
	IsFile        IsFileFunc
	WriteFile     WriteFileFunc
	MakeDir       MakeDirFunc
	DefaultAuthor DefaultAuthorFunc
}

// files gives the packages of the model the ports that read files.
func files(deps Dependencies) source.Files {
	return source.Files{ReadFile: deps.ReadFile, ReadDir: deps.ReadDir, Exists: deps.Exists, Abs: deps.Abs}
}
