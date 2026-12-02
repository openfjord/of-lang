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

	"github.com/openfjord/of-lang/cli/internal/controller"
)

// Run runs one command line and returns the exit code of the process. A
// command that cannot run writes why to errOut, with the usage of the
// command when the command line is wrong.
func Run(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer, version string) int {
	code, err := serve(ctx, args, in, out, version)
	if err != nil {
		fmt.Fprintln(errOut, "of-lang:", err)
		controller.PrintUsage(err, errOut)
		return controller.ExitBroken
	}
	return code
}

func serve(ctx context.Context, args []string, in io.Reader, out io.Writer, version string) (int, error) {
	req, err := controller.Parse(args, out, version)
	if err != nil {
		return controller.ExitBroken, err
	}
	if req.Done {
		return controller.ExitOK, nil
	}
	// -C changes the working folder of the whole process, which is the
	// operator's to own; it changes back when the command ends.
	if req.Dir != "" {
		back, err := os.Getwd()
		if err != nil {
			return controller.ExitBroken, fmt.Errorf("find the current folder: %w", err)
		}
		if err := os.Chdir(req.Dir); err != nil {
			return controller.ExitBroken, fmt.Errorf("-C: %w", err)
		}
		defer func() { _ = os.Chdir(back) }()
	}
	wd, err := os.Getwd()
	if err != nil {
		return controller.ExitBroken, fmt.Errorf("find the current folder: %w", err)
	}
	return controller.Serve(ctx, req, controller.IO{In: in, Out: out, WorkingDir: wd})
}
