// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func removeFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}
