// SPDX-License-Identifier: Apache-2.0

// Package webapp holds the built web app of of-lang ui, embedded in the
// binary. pnpm build in ui/ writes it into dist/app.
package webapp

import (
	"embed"
	"fmt"
	"io/fs"
)

// dist is the folder that the build writes into. It always holds its
// README, so the binary builds before the app is built.
//
//go:embed all:dist
var dist embed.FS

// ReadApp returns the files of the built app, and whether there is one: a
// binary built before pnpm build has none.
func ReadApp() (fs.FS, bool, error) {
	app, err := fs.Sub(dist, "dist/app")
	if err != nil {
		return nil, false, fmt.Errorf("read the embedded app: %w", err)
	}
	if _, err := fs.Stat(app, "index.html"); err != nil {
		return app, false, nil
	}
	return app, true, nil
}
