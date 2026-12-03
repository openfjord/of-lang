// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/model"
)

func readLocalDependency(searchDirs []string, name string) (model.Package, error) {
	for _, dir := range searchDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			candidate := filepath.Join(dir, e.Name())
			if manifestName(candidate) == name {
				return ReadLocalPackage(candidate), nil
			}
		}
	}
	return model.Package{}, fmt.Errorf("%w in %v", model.ErrPackageNotFound, searchDirs)
}

// manifestName is the name that the manifest in a folder gives its package,
// or nothing.
func manifestName(dir string) string {
	for _, file := range model.ManifestNames() {
		path := filepath.Join(dir, file)
		data, err := os.ReadFile(path)
		if err == nil {
			return model.PackageName(path, data)
		}
	}
	return ""
}
