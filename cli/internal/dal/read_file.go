// SPDX-License-Identifier: Apache-2.0

package dal

import "os"

// ReadFile reads a whole file. Its error names the path; the caller adds
// what it was reading the file for.
func ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}
