// SPDX-License-Identifier: Apache-2.0

// Package operator owns the process: its arguments, its input and output,
// its working folder and its exit code. It knows nothing of of-lang —
// packages, rules, facts — nor what any command means; it hands the
// arguments to the controller and exits with the code it gets back.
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
		controller.PrintUsage(err, errOut)
		return controller.ExitBroken
	}
	req, err := controller.Parse(args, out, version)
	if err != nil {
		return fail(err)
	}
	if req.Done {
		return controller.ExitOK
	}
	wd, err := os.Getwd()
	if err != nil {
		return fail(fmt.Errorf("find the current folder: %w", err))
	}
	if req.Dir != "" {
		wd = filepath.Join(wd, req.Dir)
		if filepath.IsAbs(req.Dir) {
			wd = filepath.Clean(req.Dir)
		}
		info, err := os.Stat(wd)
		if err != nil {
			return fail(fmt.Errorf("-C: %w", err))
		}
		if !info.IsDir() {
			return fail(fmt.Errorf("-C: %s is not a folder", req.Dir))
		}
	}
	code, err := controller.Serve(ctx, req, controller.IO{In: in, Out: out, WorkingDir: wd})
	if err != nil {
		return fail(err)
	}
	return code
}
