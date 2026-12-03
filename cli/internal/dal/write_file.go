// SPDX-License-Identifier: Apache-2.0

package dal

import "os"

func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o644)
}
