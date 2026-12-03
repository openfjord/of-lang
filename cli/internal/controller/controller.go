// SPDX-License-Identifier: Apache-2.0

// Package controller turns a command line into the model's use cases: kong
// reads the arguments, a route picks the handler of the command, and the
// handler calls the model and prints what it returns, as text or JSON.
package controller

import (
	"context"
	"io"
)

// IO is what the process gives a command: where to read answers from, where
// to write, and the working folder, which is absolute.
type IO struct {
	In         io.Reader
	Out        io.Writer
	WorkingDir string
}

// Serve runs the command of a request.
func Serve(ctx context.Context, req Request, io IO) (int, error) {
	return serve(ctx, req, io)
}

// Exit codes.
const (
	ExitOK       = 0
	ExitProblems = 1
	ExitBroken   = 2
)

// Request is one command line, as kong read it.
type Request struct {
	// Name is the command without its arguments, such as "pkg info".
	Name string
	// Dir is the folder that -C names, or nothing.
	Dir string
	// Done says that kong answered the command line itself, with the help or
	// the version, so nothing is left to run.
	Done bool
	cli  cli
}

// Parse reads a command line. The help and the version go to out.
func Parse(args []string, out io.Writer, version string) (Request, error) {
	return parse(args, out, version)
}

// PrintUsage writes the usage of the command that a parse error is about. It
// says whether err is such an error.
func PrintUsage(err error, w io.Writer) bool {
	return printUsage(err, w)
}
