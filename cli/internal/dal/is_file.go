// SPDX-License-Identifier: Apache-2.0

package dal

import "os"

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
