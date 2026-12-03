// SPDX-License-Identifier: Apache-2.0

package dal

import "os"

func makeDir(path string) error {
	return os.MkdirAll(path, 0o755)
}
