// SPDX-License-Identifier: Apache-2.0

package source

import (
	"io/fs"
	"path"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

func view(pkgs ...definitions.Package) Files {
	held := append([]definitions.Package(nil), pkgs...)
	return Files{
		ReadFile: func(path string) ([]byte, error) {
			pkg, rel, ok := locate(held, path)
			if !ok {
				return nil, &fs.PathError{Op: "read", Path: path, Err: fs.ErrNotExist}
			}
			return fs.ReadFile(pkg.Files, rel)
		},
		ReadDir: func(path string) ([]fs.DirEntry, error) {
			pkg, rel, ok := locate(held, path)
			if !ok {
				return nil, &fs.PathError{Op: "readdir", Path: path, Err: fs.ErrNotExist}
			}
			return fs.ReadDir(pkg.Files, rel)
		},
		Exists: func(path string) bool {
			pkg, rel, ok := locate(held, path)
			if !ok {
				return false
			}
			_, err := fs.Stat(pkg.Files, rel)
			return err == nil
		},
	}
}

// locate finds the package that holds a path, and the path within that
// package. The longest origin wins, so a package nested in another package's
// folder is still found.
func locate(pkgs []definitions.Package, path string) (definitions.Package, string, bool) {
	var found definitions.Package
	rel, ok := "", false
	for _, pkg := range pkgs {
		var r string
		switch {
		case path == pkg.Origin:
			r = "."
		case strings.HasPrefix(path, pkg.Origin+"/"):
			r = strings.TrimPrefix(path, pkg.Origin+"/")
		default:
			continue
		}
		if !ok || len(pkg.Origin) > len(found.Origin) {
			found, rel, ok = pkg, r, true
		}
	}
	return found, rel, ok
}

func resolveBeside(file, rel string) string {
	return path.Join(path.Dir(file), rel)
}

func isWithin(dir, file string) bool {
	return strings.HasPrefix(file, dir+"/")
}
