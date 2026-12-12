// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/uimap"
)

// DrawMapArgs gives the package and the name of the stylesheet.
type DrawMapArgs struct {
	Package    definitions.Package
	Stylesheet string
}

// DrawMapResult is the map, ready for the web app to lay out.
type DrawMapResult struct {
	Map uimap.Map
}

// DrawMap builds the map that a stylesheet gives. The stylesheet default,
// when the package has no styles/default.yaml, gives the default map. The
// map of a package with problems shows what can be read.
func DrawMap(deps definitions.Dependencies, ctx context.Context, args DrawMapArgs) (DrawMapResult, error) {
	if !uimap.IsStylesheetName(args.Stylesheet) {
		return DrawMapResult{}, fmt.Errorf("stylesheet %s: %w", args.Stylesheet, ErrNotFound)
	}
	st, err := readStylesheet(args.Package, args.Stylesheet)
	if err != nil {
		return DrawMapResult{}, err
	}
	l, _, err := loadLeniently(deps, ctx, args.Package)
	if err != nil {
		return DrawMapResult{}, err
	}
	version, err := hashFiles(args.Package.Files)
	if err != nil {
		return DrawMapResult{}, err
	}
	m := uimap.Draw(l, st, version)
	for i, p := range m.Packages {
		text, err := readReadme(l, p.Name)
		if err != nil {
			return DrawMapResult{}, err
		}
		m.Packages[i].Readme = text
	}
	return DrawMapResult{Map: m}, nil
}

// readReadme reads the README of a loaded package, or "" when it has none.
func readReadme(l load.Loaded, name string) (string, error) {
	pkg, ok := l.World.Packages[name]
	if !ok || pkg.Readme == "" {
		return "", nil
	}
	data, err := l.Source.ReadFile(pkg.Readme)
	if err != nil {
		return "", fmt.Errorf("read the README of %s: %w", name, err)
	}
	return string(data), nil
}

// readStylesheet reads and parses a stylesheet of a package. With no file,
// default is the empty stylesheet, and any other name is not found.
func readStylesheet(pkg definitions.Package, name string) (uimap.Stylesheet, error) {
	data, err := fs.ReadFile(pkg.Files, uimap.StylesheetPath(name))
	switch {
	case errors.Is(err, fs.ErrNotExist) && name == uimap.DefaultName:
		return uimap.ParseStylesheet(name, nil), nil
	case errors.Is(err, fs.ErrNotExist):
		return uimap.Stylesheet{}, fmt.Errorf("stylesheet %s: %w", name, ErrNotFound)
	case err != nil:
		return uimap.Stylesheet{}, fmt.Errorf("read stylesheet %s: %w", name, err)
	}
	return uimap.ParseStylesheet(name, data), nil
}
