// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"os"
	"path/filepath"

	"github.com/openfjord/of-lang/cli/internal/model"
)

func readLocalPackage(dir string) model.Package {
	return model.Package{Origin: filepath.ToSlash(dir), Files: os.DirFS(dir)}
}
