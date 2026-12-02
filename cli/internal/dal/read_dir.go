// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"io/fs"
	"os"
)

// ReadDir lists the entries of a folder, sorted by name. Its error names the
// path; the model adds what it was reading the folder for.
func ReadDir(path string) ([]fs.DirEntry, error) {
	return os.ReadDir(path)
}
