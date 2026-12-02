// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/model/source"
)

// ReadLocalPackage gives the package in a folder. Its origin is the
// absolute path of the folder, so the paths the model reports are paths on
// disk. It reads nothing until the model asks for a file.
func ReadLocalPackage(dir string) (source.Package, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return source.Package{}, fmt.Errorf("resolve %s: %w", dir, err)
	}
	return source.Package{Origin: filepath.ToSlash(abs), Files: os.DirFS(abs)}, nil
}
