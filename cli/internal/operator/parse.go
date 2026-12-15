// SPDX-License-Identifier: Apache-2.0

package operator

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/alecthomas/kong"
)

// request is one command line, as kong read it.
type request struct {
	// name is the command without its arguments, such as "pkg info".
	name string
	// done says that kong answered the command line itself, with the help or
	// the version, so nothing is left to run.
	done bool
	cli  cli
}

// exited is what the exit function that parse gives kong panics with, so
// that --help and --version return from parse instead of ending the process.
type exited int

// parse reads a command line. The help and the version go to out; the
// version as a JSON object when asJSON.
func parse(args []string, out io.Writer, version string, asJSON bool) (req request, err error) {
	versionText := "of-lang " + version
	if asJSON {
		data, err := json.MarshalIndent(map[string]string{"version": version}, "", "  ")
		if err != nil {
			return request{}, fmt.Errorf("the version: %w", err)
		}
		versionText = string(data)
	}
	var c cli
	parser, err := kong.New(&c,
		kong.Name("of-lang"),
		kong.Description(description),
		kong.Writers(out, io.Discard),
		kong.Exit(func(code int) { panic(exited(code)) }),
		kong.Vars{"version": versionText},
		kong.ExplicitGroups([]kong.Group{
			{Key: "package", Title: "The package"},
			{Key: "terms", Title: "Its terms"},
			{Key: "facts", Title: "Its facts"},
			{Key: "language", Title: "The language"},
		}),
		kong.ConfigureHelp(kong.HelpOptions{Compact: true}),
	)
	if err != nil {
		return request{}, fmt.Errorf("the command line: %w", err)
	}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(exited); !ok {
				panic(r)
			}
			req, err = request{done: true}, nil
		}
	}()
	ctx, err := parser.Parse(args)
	if err != nil {
		return request{}, err
	}
	return request{name: findCommandName(ctx), cli: c}, nil
}

// printUsage writes the usage of the command that a parse error is about. It
// says whether err is such an error.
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
