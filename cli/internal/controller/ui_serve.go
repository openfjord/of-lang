// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/openfjord/of-lang/cli/internal/dal"
	"github.com/openfjord/of-lang/cli/internal/model"
)

// shutdownGrace is how long of-lang ui waits for the requests in flight
// when it stops.
const shutdownGrace = 5 * time.Second

// serveUI listens at 127.0.0.1 only, so nothing outside the machine can
// reach the package, and serves until the context ends.
// Unless c.NoWindow, it opens an app window on the app once it listens.
func serveUI(e Env, ctx context.Context, pkg model.Package, deps model.Dependencies, c UIArgs) (int, error) {
	handler, err := makeUIHandler(pkg, deps)
	if err != nil {
		return ExitBroken, err
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(c.Port)))
	if err != nil {
		return ExitBroken, fmt.Errorf("listen: %w", err)
	}
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	if _, err := fmt.Fprintf(e.Out, "of-lang ui: http://%s (Ctrl-C stops it)\n", ln.Addr()); err != nil {
		return ExitBroken, fmt.Errorf("write output: %w", err)
	}
	if !c.NoWindow {
		// A window that does not open leaves the app at its address.
		how, err := dal.OpenWindow("http://" + ln.Addr().String())
		msg := "of-lang ui: opened in " + how
		if err != nil {
			msg = "of-lang ui: could not open a window: " + err.Error()
		}
		if _, err := fmt.Fprintln(e.Out, msg); err != nil {
			return ExitBroken, fmt.Errorf("write output: %w", err)
		}
	}
	served := make(chan error, 1)
	go func() {
		served <- srv.Serve(ln)
	}()
	select {
	case err := <-served:
		return ExitBroken, fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownGrace)
	defer cancel()
	if err := srv.Shutdown(stopCtx); err != nil {
		return ExitBroken, fmt.Errorf("stop: %w", err)
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return ExitBroken, fmt.Errorf("serve: %w", err)
	}
	return ExitOK, nil
}
