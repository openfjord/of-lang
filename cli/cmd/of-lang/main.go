// SPDX-License-Identifier: Apache-2.0

// Command of-lang checks packages written in the modeling language, tells
// what they define, runs their rules over facts, tells why a fact holds,
// compares two sets of facts, and runs a package's tests.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/openfjord/of-lang/cli/internal/operator"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	code := operator.Run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr, findToolVersion())
	stop()
	os.Exit(code)
}
