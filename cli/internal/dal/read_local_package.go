// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"os"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/model/source"
)

// ReadLocalPackage gives the package in a folder, by its absolute path. Its
// origin is that path, so the paths the model reports are paths on disk. It
// reads nothing until the model asks for a file.
func ReadLocalPackage(dir string) source.Package {
	return source.Package{Origin: filepath.ToSlash(dir), Files: os.DirFS(dir)}
}
