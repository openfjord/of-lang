// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/model/load"
)

// ErrNoPackage is the error when no folder, from the start folder up, holds
// a package.
var ErrNoPackage = errors.New("no package.yaml")

// FindLocalPackage returns the nearest folder with a manifest, from start
// up.
func FindLocalPackage(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", start, err)
	}
	for {
		if hasManifest(dir) {
			return dir, nil
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", fmt.Errorf("%w in %s or a folder above it", ErrNoPackage, start)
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
