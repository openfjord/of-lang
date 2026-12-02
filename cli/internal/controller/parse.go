// SPDX-License-Identifier: Apache-2.0

// Package controller turns a command line into the model's use cases: kong
// reads the arguments, a route picks the handler of the command, and the
// handler calls the model and prints what it returns, as text or JSON.
package controller

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/alecthomas/kong"
)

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

// exited is what the exit function that Parse gives kong panics with, so
// that --help and --version return from Parse instead of ending the process.
type exited int

// Parse reads a command line. The help and the version go to out.
func Parse(args []string, out io.Writer, version string) (req Request, err error) {
	var c cli
	parser, err := kong.New(&c,
		kong.Name("of-lang"),
		kong.Description(description),
		kong.Writers(out, io.Discard),
		kong.Exit(func(code int) { panic(exited(code)) }),
		kong.Vars{"version": "of-lang " + version},
		kong.ExplicitGroups([]kong.Group{
			{Key: "package", Title: "The package"},
			{Key: "terms", Title: "Its terms"},
			{Key: "facts", Title: "Its facts"},
		}),
		kong.ConfigureHelp(kong.HelpOptions{Compact: true}),
	)
	if err != nil {
		return Request{}, fmt.Errorf("the command line: %w", err)
	}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(exited); !ok {
				panic(r)
			}
			req, err = Request{Done: true}, nil
		}
	}()
	ctx, err := parser.Parse(args)
	if err != nil {
		return Request{}, err
	}
	return Request{Name: commandName(ctx), Dir: c.Dir, cli: c}, nil
}

// PrintUsage writes the usage of the command that a parse error is about. It
// says whether err is such an error.
func PrintUsage(err error, w io.Writer) bool {
	var pe *kong.ParseError
	if !errors.As(err, &pe) {
		return false
	}
	pe.Context.Kong.Stdout = w
	_ = pe.Context.PrintUsage(true)
	return true
}

// commandName is the command that kong found, without its arguments, such
// as "pkg info".
func commandName(ctx *kong.Context) string {
	var words []string
	for _, w := range strings.Fields(ctx.Command()) {
		if !strings.HasPrefix(w, "<") {
			words = append(words, w)
		}
	}
	return strings.Join(words, " ")
}
