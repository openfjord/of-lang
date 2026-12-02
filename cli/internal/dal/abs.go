// SPDX-License-Identifier: Apache-2.0

package dal

import "path/filepath"

// Abs makes a path absolute, from the working folder of the process. The
// model adds the path to its error.
func Abs(path string) (string, error) {
	return filepath.Abs(path)
}
