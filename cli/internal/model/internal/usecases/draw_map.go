// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"fmt"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/uimap"
)

// DrawMapArgs gives the package, the view and, to draw the view with a
// different stylesheet than its own, the stylesheet.
type DrawMapArgs struct {
	Package definitions.Package
	View    string
	// Stylesheet is a stylesheet of views/ or of the tool; "" draws the view
	// with its own stylesheet.
	Stylesheet string
}

// DrawMapResult is the map, ready for the web app to lay out.
type DrawMapResult struct {
	Map uimap.Map
}

// DrawMap builds the map of a view, drawn with a stylesheet. The view
// default, when the package has no views/default.yaml, shows everything. A
// view draws with the stylesheet that it names, or with flat; a stylesheet
// that it names and that is not there is a problem on the map, and the map
// draws with flat. The map of a package with problems shows what can be
// read.
func DrawMap(deps definitions.Dependencies, ctx context.Context, args DrawMapArgs) (DrawMapResult, error) {
	views, err := uimap.ReadViews(args.Package.Files)
	if err != nil {
		return DrawMapResult{}, err
	}
	view, ok := views.Files[args.View]
	switch {
	case ok && view.Is == uimap.IsView:
	case !ok && args.View == uimap.DefaultName:
		view = uimap.File{Name: uimap.DefaultName, Is: uimap.IsView}
	default:
		return DrawMapResult{}, fmt.Errorf("view %s: %w", args.View, ErrNotFound)
	}
	name := args.Stylesheet
	if name == "" {
		name = view.Uses
	}
	sheet, ok := pickStylesheet(views, name)
	if !ok && args.Stylesheet != "" {
		return DrawMapResult{}, fmt.Errorf("stylesheet %s: %w", args.Stylesheet, ErrNotFound)
	}
	l, _, err := loadLeniently(deps, ctx, args.Package)
	if err != nil {
		return DrawMapResult{}, err
	}
	version, err := hashFiles(args.Package.Files)
	if err != nil {
		return DrawMapResult{}, err
	}
	m := uimap.Draw(l, view, sheet, views.Sheets(), version)
	for i, p := range m.Packages {
		text, err := readReadme(l, p.Name)
		if err != nil {
			return DrawMapResult{}, err
		}
		m.Packages[i].Readme = text
	}
	return DrawMapResult{Map: m}, nil
}

// pickStylesheet returns the stylesheet with a name: one of views/, or one
// of the tool. With no name, or a name that is neither, it returns flat, and
// false for a name that is neither.
func pickStylesheet(views uimap.Views, name string) (uimap.File, bool) {
	switch f, ok := views.Files[name]; {
	case name == "":
		return uimap.Builtin(uimap.Flat), true
	case ok && f.Is == uimap.IsStylesheet:
		return f, true
	case uimap.IsBuiltin(name):
		return uimap.Builtin(name), true
	}
	return uimap.Builtin(uimap.Flat), false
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
