// SPDX-License-Identifier: Apache-2.0

package dal

import "os"

// IsFile says whether a path is a file, not a folder.
func IsFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
