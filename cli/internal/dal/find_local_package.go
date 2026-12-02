// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/model/load"
)

// ErrNoPackage is the error when no folder, from the start folder up, holds
// a package.
var ErrNoPackage = errors.New("no package.yaml")

// FindLocalPackage returns the nearest folder with a manifest, from the
// absolute folder start up. The caller says where it looked.
func FindLocalPackage(start string) (string, error) {
	dir := start
	for {
		if hasManifest(dir) {
			return dir, nil
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", ErrNoPackage
		}
		dir = up
	}
}

func hasManifest(dir string) bool {
	for _, name := range load.ManifestNames {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}
	return false
}
