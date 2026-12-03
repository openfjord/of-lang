// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/alecthomas/kong"
)

// exited is what the exit function that Parse gives kong panics with, so
// that --help and --version return from Parse instead of ending the process.
type exited int

func parse(args []string, out io.Writer, version string) (req Request, err error) {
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
	return Request{Name: findCommandName(ctx), Dir: c.Dir, cli: c}, nil
}

func printUsage(err error, w io.Writer) bool {
	var pe *kong.ParseError
	if !errors.As(err, &pe) {
		return false
	}
	pe.Context.Kong.Stdout = w
	_ = pe.Context.PrintUsage(true)
	return true
}

// findCommandName returns the command that kong found, without its arguments,
// such as "pkg info".
func findCommandName(ctx *kong.Context) string {
	var words []string
	for _, w := range strings.Fields(ctx.Command()) {
		if !strings.HasPrefix(w, "<") {
			words = append(words, w)
		}
	}
	return strings.Join(words, " ")
}
