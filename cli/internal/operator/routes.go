// SPDX-License-Identifier: Apache-2.0

package operator

import (
	"context"

	"github.com/openfjord/of-lang/cli/internal/controller"
)

// command runs one command with what every command gets, and returns its exit
// code.
type command func(controller.Env, context.Context) (int, error)

// buildRoutes maps each command, as kong names it without its arguments, to the
// controller's function for it. package is the long form of pkg.
func buildRoutes(c *cli) map[string]command {
	return map[string]command{
		"pkg init": func(e controller.Env, ctx context.Context) (int, error) {
			return controller.PkgInit(e, ctx, controller.PkgInitArgs(c.Pkg.Init))
		},
		"package init": func(e controller.Env, ctx context.Context) (int, error) {
			return controller.PkgInit(e, ctx, controller.PkgInitArgs(c.Package.Init))
		},
		"pkg info": func(e controller.Env, ctx context.Context) (int, error) {
			return controller.PkgInfo(e, ctx, controller.PkgInfoArgs(c.Pkg.Info))
		},
		"package info": func(e controller.Env, ctx context.Context) (int, error) {
			return controller.PkgInfo(e, ctx, controller.PkgInfoArgs(c.Package.Info))
		},
		"check": func(e controller.Env, ctx context.Context) (int, error) {
			return controller.Check(e, ctx, controller.CheckArgs(c.Check))
		},
		"test": func(e controller.Env, ctx context.Context) (int, error) {
			return controller.Test(e, ctx, controller.TestArgs(c.Test))
		},
		"explain": func(e controller.Env, ctx context.Context) (int, error) {
			return controller.Explain(e, ctx, controller.ExplainArgs(c.Explain))
		},
		"run": func(e controller.Env, ctx context.Context) (int, error) {
			return controller.Run(e, ctx, controller.RunArgs(c.Run))
		},
		"why": func(e controller.Env, ctx context.Context) (int, error) {
			return controller.Why(e, ctx, controller.WhyArgs(c.Why))
		},
		"docs": func(e controller.Env, ctx context.Context) (int, error) {
			return controller.Docs(e, ctx, controller.DocsArgs(c.Docs))
		},
		"ui": func(e controller.Env, ctx context.Context) (int, error) {
			return controller.UI(e, ctx, controller.UIArgs(c.UI))
		},
	}
}
