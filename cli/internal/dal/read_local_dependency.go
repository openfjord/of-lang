// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/model/load"
	"github.com/openfjord/of-lang/cli/internal/model/source"
)

// ReadLocalDependency gives the package with a name: the first folder, in
// one of the search folders, whose manifest names it. The search folders
// are absolute.
func ReadLocalDependency(searchDirs []string, name string) (source.Package, error) {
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
	return source.Package{}, fmt.Errorf("%w in %v", source.ErrPackageNotFound, searchDirs)
}

// manifestName is the name that the manifest in a folder gives its package,
// or nothing.
func manifestName(dir string) string {
	for _, file := range load.ManifestNames {
		path := filepath.Join(dir, file)
		data, err := os.ReadFile(path)
		if err == nil {
			return load.PackageName(path, data)
		}
	}
	return ""
}
