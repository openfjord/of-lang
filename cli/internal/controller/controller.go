// SPDX-License-Identifier: Apache-2.0

// Package controller turns each command into the model's use cases: one
// function per command takes what the operator read from the command line,
// calls the model, and prints what it returns, as text or JSON.
package controller

import "io"

// Env is what every command gets, whatever its command: where to read
// answers from, where to write, the working folder, the folders to look for
// dependencies in, and whether to answer in JSON. Every folder is absolute.
type Env struct {
	In         io.Reader
	Out        io.Writer
	WorkingDir string
	// Home is the home folder of the user, or "" when there is none.
	Home     string
	Packages []string
	JSON     bool
}

// Exit codes.
const (
	ExitOK       = 0
	ExitProblems = 1
	ExitBroken   = 2
)
