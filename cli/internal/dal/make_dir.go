// SPDX-License-Identifier: Apache-2.0

package dal

import "os"

// MakeDir makes a folder, and the folders above it that are missing.
func MakeDir(path string) error {
	return os.MkdirAll(path, 0o755)
}
