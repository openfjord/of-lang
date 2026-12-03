// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"os"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/model"
)

func findLocalPackage(start string) (string, error) {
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
	for _, name := range model.ListManifestNames() {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}
	return false
}
