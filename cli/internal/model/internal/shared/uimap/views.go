// SPDX-License-Identifier: Apache-2.0

package uimap

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
)

// Views is what the folder views/ of a package holds: its views and its
// stylesheets, by name.
type Views struct {
	Files map[string]File
	// problems are those of the folder itself: what is in it that is not a
	// file named as VW1 says.
	problems []Problem
}

// ReadViews reads the folder views/ of a package. A package with no such
// folder has no views.
func ReadViews(files fs.FS) (Views, error) {
	v := Views{Files: map[string]File{}}
	entries, err := fs.ReadDir(files, ViewsDir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return v, nil
	case err != nil:
		return v, fmt.Errorf("read %s/: %w", ViewsDir, err)
	}
	for _, e := range entries {
		file := path.Join(ViewsDir, e.Name())
		name, ok := strings.CutSuffix(e.Name(), ".yaml")
		switch {
		case strings.HasPrefix(e.Name(), "."):
			// Hidden files belong to editors and version control.
		case e.IsDir() || !ok || !IsName(name):
			v.problems = append(v.problems, Problem{
				Severity: "warning", Rule: "VW1", File: file,
				Message: "a file of views/ is named with lowercase letters, digits and hyphens, starting with a letter, and ends in .yaml",
			})
		default:
			data, err := fs.ReadFile(files, file)
			if err != nil {
				return v, fmt.Errorf("read %s: %w", file, err)
			}
			v.Files[name] = ParseFile(name, data)
		}
	}
	return v, nil
}

// Names returns the names of the files of views/ of one sort, IsView or
// IsStylesheet, in order.
func (v Views) Names(is string) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(v.Files)) {
		if v.Files[name].Is == is {
			out = append(out, name)
		}
	}
	return out
}

// Sheets returns the names of the stylesheets of views/, as a set.
func (v Views) Sheets() map[string]bool {
	out := map[string]bool{}
	for _, name := range v.Names(IsStylesheet) {
		out[name] = true
	}
	return out
}

// groups returns the groups of every view, which a stylesheet can pin as
// bands.
func (v Views) groups() []Group {
	var out []Group
	for _, name := range v.Names(IsView) {
		out = append(out, v.Files[name].Groups...)
	}
	return out
}

// Check returns every problem of views/ against a loaded package: each
// view, each stylesheet, and what the folder holds that it should not.
// Every problem is a warning (VW5).
func Check(l load.Loaded, v Views) []Problem {
	c := collect(l)
	sheets := v.Sheets()
	out := slices.Clone(v.problems)
	for _, name := range slices.Sorted(maps.Keys(v.Files)) {
		f := v.Files[name]
		groups := f.Groups
		if f.Is == IsStylesheet {
			groups = v.groups()
		}
		out = append(out, checkFile(l.World, f, c, sheets, groups)...)
	}
	return out
}
