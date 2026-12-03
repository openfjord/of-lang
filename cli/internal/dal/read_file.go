// SPDX-License-Identifier: Apache-2.0

package dal

import "os"

func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}
