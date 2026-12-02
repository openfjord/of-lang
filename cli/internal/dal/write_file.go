// SPDX-License-Identifier: Apache-2.0

package dal

import "os"

// WriteFile writes a whole file, replacing what it held. The caller adds what
// it was writing the file for to its error.
func WriteFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o644)
}
