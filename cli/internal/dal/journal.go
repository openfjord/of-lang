// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// journalIgnore is the .gitignore of the journal's folder: it ignores all of
// it, itself included.
const journalIgnore = "*\n"

// journalPath returns the file that holds the journal of the package in a
// folder: in .of-lang/journal/ of the outermost package, one file for each
// package, named after the path from the outermost package to it.
func journalPath(dir string) string {
	root := findRootPackage(dir)
	name := "package"
	if rel, err := filepath.Rel(root, dir); err == nil && rel != "." {
		name = strings.ReplaceAll(filepath.ToSlash(rel), "/", "--")
	}
	return filepath.Join(root, ".of-lang", "journal", name+".json")
}

func readJournal(dir string) ([]byte, error) {
	data, err := os.ReadFile(journalPath(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the journal: %w", err)
	}
	return data, nil
}

func writeJournal(dir string, data []byte) error {
	file := journalPath(dir)
	folder := filepath.Dir(file)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return fmt.Errorf("make %s: %w", folder, err)
	}
	ignore := filepath.Join(folder, ".gitignore")
	if _, err := os.Stat(ignore); errors.Is(err, fs.ErrNotExist) {
		if err := os.WriteFile(ignore, []byte(journalIgnore), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", ignore, err)
		}
	}
	// Write a whole new file, then put it in the place of the old one, so
	// that a journal is never half written.
	temp := file + ".new"
	if err := os.WriteFile(temp, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", temp, err)
	}
	if err := os.Rename(temp, file); err != nil {
		return fmt.Errorf("write %s: %w", file, err)
	}
	return nil
}
