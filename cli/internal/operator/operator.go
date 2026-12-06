// SPDX-License-Identifier: Apache-2.0

// Package operator owns the process: its command line, its input and output,
// its working folder and its exit code. It reads the command line with kong,
// gives the help and the version, and calls the controller's function for the
// command. It knows the commands' names and flags, but nothing of what a
// command does: packages, rules and facts are the controller's and the
// model's.
package operator

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/controller"
)

// Run runs one command line and returns the exit code of the process. A
// command that cannot run writes why to errOut, with the usage of the
// command when the command line is wrong. -C names the working folder that
// the command gets; the working folder of the process never changes.
func Run(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer, version string) int {
	fail := func(err error) int {
		fmt.Fprintln(errOut, "of-lang:", err)
		printUsage(err, errOut)
		return controller.ExitBroken
	}

	req, err := parse(args, out, version)
	if err != nil {
		return fail(err)
	}
	if req.done {
		return controller.ExitOK
	}
	run, ok := buildRoutes(&req.cli)[req.name]
	if !ok {
		return fail(fmt.Errorf("unknown command %q", req.name))
	}

	wd, err := os.Getwd()
	if err != nil {
		return fail(fmt.Errorf("find the current folder: %w", err))
	}
	if dir := req.cli.Dir; dir != "" {
		wd = resolve(wd, dir)
		info, err := os.Stat(wd)
		if err != nil {
			return fail(fmt.Errorf("-C: %w", err))
		}
		if !info.IsDir() {
			return fail(fmt.Errorf("-C: %s is not a folder", dir))
		}
	}
	packages := make([]string, 0, len(req.cli.Packages))
	for _, d := range req.cli.Packages {
		packages = append(packages, resolve(wd, d))
	}

	code, err := run(controller.Env{
		In:         in,
		Out:        out,
		WorkingDir: wd,
		Packages:   packages,
		JSON:       req.cli.Format == "json",
	}, ctx)
	if err != nil {
		return fail(err)
	}
	return code
}

// resolve makes a folder from the command line absolute, from the working
// folder.
func resolve(wd, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(wd, path)
}
