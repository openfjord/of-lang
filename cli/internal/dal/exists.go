// SPDX-License-Identifier: Apache-2.0

package dal

import "os"

// Exists says whether a file or a folder exists.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
