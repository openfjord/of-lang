// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model"
)

// embeddedFolder is the folder of a package that holds the packages it
// embeds, one folder each.
const embeddedFolder = "packages"

func readLocalDependency(places DependencyPlaces, from, name string) (model.Package, error) {
	last := name[strings.LastIndex(name, "/")+1:]
	full := filepath.FromSlash(name)
	try := func(dir string) (model.Package, bool) {
		if readManifestName(dir) == "" {
			return model.Package{}, false
		}
		return ReadLocalPackage(dir), true
	}
	candidates := []string{filepath.Join(from, embeddedFolder, last)}
	if parent, ok := findEmbedding(from); ok {
		candidates = append(candidates, filepath.Join(parent, embeddedFolder, last))
	}
	candidates = append(candidates, filepath.Join(places.Root, ".of-lang", embeddedFolder, full))
	if places.Home != "" {
		candidates = append(candidates, filepath.Join(places.Home, ".of-lang", embeddedFolder, full))
	}
	for _, dir := range candidates {
		if pkg, ok := try(dir); ok {
			return pkg, nil
		}
	}
	for _, dir := range places.Folders {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			candidate := filepath.Join(dir, e.Name())
			if e.IsDir() && readManifestName(candidate) == name {
				return ReadLocalPackage(candidate), nil
			}
		}
	}
	where := "packages/, .of-lang/packages/ or ~/.of-lang/packages/"
	if len(places.Folders) > 0 {
		where = "packages/, .of-lang/packages/, ~/.of-lang/packages/ or " + strings.Join(places.Folders, ", ")
	}
	return model.Package{}, fmt.Errorf("%w in %s", model.ErrPackageNotFound, where)
}

// findEmbedding gives the package that embeds the package in a folder: the
// package around the packages/ folder that holds it.
func findEmbedding(dir string) (string, bool) {
	holder := filepath.Dir(dir)
	if filepath.Base(holder) != embeddedFolder {
		return "", false
	}
	parent := filepath.Dir(holder)
	if readManifestName(parent) == "" {
		return "", false
	}
	return parent, true
}

func findRootPackage(dir string) string {
	for {
		parent, ok := findEmbedding(dir)
		if !ok {
			return dir
		}
		dir = parent
	}
}

// readManifestName returns the name that the manifest in a folder gives its
// package, or nothing.
func readManifestName(dir string) string {
	for _, file := range model.ListManifestNames() {
		path := filepath.Join(dir, file)
		data, err := os.ReadFile(path)
		if err == nil {
			return model.ReadPackageName(path, data)
		}
	}
	return ""
}
