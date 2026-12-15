// SPDX-License-Identifier: Apache-2.0

// Package uimap builds the map that of-lang ui draws: the bands, boxes and
// arrows of a package's definitions, with a stylesheet applied. It decides
// what the map holds and how each part looks; the web app lays it out.
// language/reference/view.md tells the format of views and stylesheets, and
// docs/stylesheets.md in the repository openfjord/of-lang-ui tells how the
// app draws them.
package uimap

import (
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
)

// DefaultName is the name of the view that tools open first. A package
// with no views/default.yaml has a default view that shows everything.
const DefaultName = "default"

// Map is what the web app draws. Its JSON is the contract's Map.
type Map struct {
	View       string       `json:"view"`
	Stylesheet string       `json:"stylesheet"`
	Renderer   string       `json:"renderer"`
	Title      string       `json:"title"`
	Version    string       `json:"version"`
	Packages   []MapPackage `json:"packages"`
	Bands      []Band       `json:"bands"`
	Boxes      []Box        `json:"boxes"`
	Arrows     []Arrow      `json:"arrows"`
	Tags       []Tag        `json:"tags"`
	CSS        string       `json:"css,omitempty"`
	Problems   []Problem    `json:"problems"`
}

// MapPackage is one package on the map: the package itself, or a dependency
// that holds a box.
type MapPackage struct {
	Name   string  `json:"name"`
	Own    bool    `json:"own"`
	Readme string  `json:"readme"`
	Anchor *Anchor `json:"anchor,omitempty"`
}

// Band is a file of defs/, or a group that a stylesheet adds.
type Band struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Package string  `json:"package"`
	File    string  `json:"file,omitempty"`
	Folder  string  `json:"folder,omitempty"`
	Group   string  `json:"group,omitempty"`
	Anchor  *Anchor `json:"anchor,omitempty"`
}

// Box is a kind, a value type, an action or an actor.
type Box struct {
	Name    string   `json:"name"`
	Sort    string   `json:"sort"`
	Band    string   `json:"band"`
	Package string   `json:"package"`
	File    string   `json:"file"`
	Tags    []string `json:"tags"`
	Future  bool     `json:"future"`
	Pending bool     `json:"pending"`
	Extends string   `json:"extends,omitempty"`
	Rows    []Row    `json:"rows"`
	Style   Style    `json:"style"`
	Anchor  *Anchor  `json:"anchor,omitempty"`
}

// Row is a field of a kind, a link that the kind gives a count, or one
// value of a value type that lists its values.
type Row struct {
	Name  string `json:"name"`
	Sort  string `json:"sort"`
	Type  string `json:"type,omitempty"`
	Count string `json:"count,omitempty"`
}

// Arrow is a link.
type Arrow struct {
	Name    string `json:"name"`
	From    string `json:"from"`
	To      string `json:"to"`
	Reads   string `json:"reads,omitempty"`
	Derived bool   `json:"derived"`
	Style   Style  `json:"style"`
}

// Style is what a stylesheet gives a box or an arrow.
type Style struct {
	Color     string `json:"color,omitempty"`
	Emphasis  string `json:"emphasis"`
	Collapsed bool   `json:"collapsed"`
}

// Tag is one tag of the package, for the switches above the map.
type Tag struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Problem is what is wrong with a stylesheet or a package, as the contract
// writes it.
type Problem struct {
	Severity   string `json:"severity"`
	Rule       string `json:"rule,omitempty"`
	Message    string `json:"message"`
	File       string `json:"file,omitempty"`
	Line       int    `json:"line,omitempty"`
	Definition string `json:"definition,omitempty"`
}

// The sorts of box and of definition on the map, as the contract names them.
const (
	sortKind      = "kind"
	sortValueType = "valueType"
	sortAction    = "action"
	sortActor     = "actor"
	sortLink      = "link"
)

// item is one definition on the map, a box or an arrow, with what a
// selector can ask about it.
type item struct {
	name    string
	sort    string
	pkg     string
	file    string
	tags    []string
	future  bool
	pending bool
	// ancestors are the kinds that a kind extends, directly or not.
	ancestors []string
}

// Draw builds the map of a loaded package from a view and the stylesheet
// that draws it. sheets are the names of the stylesheets of views/. The
// problems of both files are on the map; they still draw, without what
// they cannot use.
func Draw(l load.Loaded, view, sheet File, sheets map[string]bool, version string) Map {
	w := l.World
	content := collect(l)
	problems := slices.Concat(
		checkFile(w, view, content, sheets, view.Groups),
		checkFile(w, sheet, content, sheets, view.Groups),
	)
	if problems == nil {
		problems = []Problem{}
	}
	st := Combine(view, sheet)

	visible := map[string]bool{}
	for _, it := range content.items {
		visible[it.name] = isShown(st, it)
	}
	for _, a := range content.arrows {
		if !visible[a.From] || !visible[a.To] {
			visible[a.Name] = false
		}
	}

	bands := orderBands(st, content.bands)
	groupOf := map[string]string{}
	for _, it := range content.items {
		for _, g := range st.Groups {
			if matchesAny(g.Select, it) {
				groupOf[it.name] = "group:" + g.Title
				break
			}
		}
	}

	m := Map{
		View:       view.Name,
		Stylesheet: sheet.Name,
		Renderer:   sheet.Renderer(),
		Title:      st.Title,
		Version:    version,
		Packages:   []MapPackage{},
		Tags:       []Tag{},
		CSS:        st.CSS,
		Problems:   problems,
	}
	if m.Title == "" {
		m.Title = st.Name
	}
	for _, name := range content.drawn {
		m.Packages = append(m.Packages, MapPackage{Name: name, Own: true})
		for _, t := range w.Packages[name].Manifest.Tags {
			m.Tags = append(m.Tags, Tag{Name: t.Name, Description: t.Description})
		}
	}

	used := map[string]bool{}
	var boxes []Box
	for _, b := range content.boxes {
		if !visible[b.Name] {
			continue
		}
		if g, ok := groupOf[b.Name]; ok && slices.Contains(content.drawn, b.Package) {
			b.Band = g
		}
		b.Style = styleFor(st, content.byName[b.Name])
		boxes = append(boxes, b)
		used[b.Band] = true
	}
	boxes = applyAnchors(st, boxes)
	for _, b := range boxes {
		used[b.Band] = true
	}
	for _, g := range st.Groups {
		id := groupID(g.Title)
		if used[id] {
			m.Bands = append(m.Bands, Band{ID: id, Title: g.Title, Package: content.drawn[0], Group: g.Title})
		}
	}
	for _, b := range bands {
		if used[b.ID] {
			m.Bands = append(m.Bands, b)
		}
	}
	for _, b := range m.Bands {
		if !slices.Contains(content.drawn, b.Package) && !slices.ContainsFunc(m.Packages, func(p MapPackage) bool { return p.Name == b.Package }) {
			m.Packages = append(m.Packages, MapPackage{Name: b.Package})
		}
	}
	places := listPlaces(st)
	for i := range m.Packages {
		m.Packages[i].Anchor = places[m.Packages[i].Name]
	}
	for i := range m.Bands {
		m.Bands[i].Anchor = places[m.Bands[i].ID]
	}
	m.Boxes = orderAnchored(st, boxes)
	for _, a := range content.arrows {
		if !visible[a.Name] {
			continue
		}
		a.Style = styleFor(st, content.byName[a.Name])
		m.Arrows = append(m.Arrows, a)
	}
	if m.Bands == nil {
		m.Bands = []Band{}
	}
	if m.Boxes == nil {
		m.Boxes = []Box{}
	}
	if m.Arrows == nil {
		m.Arrows = []Arrow{}
	}
	return m
}

// content is every definition that the map can show, before a stylesheet
// chooses.
type content struct {
	// drawn is the packages whose definitions are all on the map: the root
	// package, or, when it defines nothing, every package it reads.
	drawn  []string
	bands  []Band
	boxes  []Box
	arrows []Arrow
	items  []item
	byName map[string]item
}

// collect gathers the boxes and arrows of the root package, and the boxes of
// the definitions it uses from its dependencies.
func collect(l load.Loaded) content {
	w := l.World
	c := content{byName: map[string]item{}, drawn: listDrawn(w)}
	refs := map[definitions.QName]bool{}
	note := func(q definitions.QName) {
		if q.Pkg != "" && !slices.Contains(c.drawn, q.Pkg) {
			refs[q] = true
		}
	}
	future := map[string]bool{}
	pending := map[string]bool{}
	for _, f := range l.Files {
		for _, e := range f.Entries {
			if e.Future {
				future[e.Name] = true
			}
			if hasKey(e.Node, "pending") {
				pending[e.Name] = true
			}
		}
	}

	add := func(pkgName string, q definitions.QName, sort string, pos definitions.Pos, tags []definitions.Tag) (Box, item) {
		pkg := w.Packages[pkgName]
		file := strings.TrimPrefix(pos.File, pkg.Dir+"/")
		it := item{name: q.Name, sort: sort, pkg: pkgName, file: file, tags: tagNames(tags), future: future[q.Name], pending: pending[q.Name]}
		return Box{
			Name: q.Name, Sort: sort, Band: bandID(pkgName, file), Package: pkgName, File: file,
			Tags: it.tags, Future: it.future, Pending: it.pending, Rows: []Row{},
		}, it
	}
	addBand := func(pkgName, file string) {
		id := bandID(pkgName, file)
		if slices.ContainsFunc(c.bands, func(b Band) bool { return b.ID == id }) {
			return
		}
		folder := path.Dir(file)
		c.bands = append(c.bands, Band{ID: id, Title: path.Base(file), Package: pkgName, File: file, Folder: folder})
	}

	var defined []lang.Ref
	for _, name := range c.drawn {
		pkg := w.Packages[name]
		for _, f := range pkg.Files {
			addBand(name, strings.TrimPrefix(f, pkg.Dir+"/"))
			for _, e := range l.Files[f].Entries {
				d, ok := pkg.Defs[e.Name]
				if !ok || d.InverseOf != "" {
					continue
				}
				defined = append(defined, lang.Ref{Sort: d.Sort, Q: definitions.QName{Pkg: name, Name: e.Name}})
			}
		}
	}

	boxOf := func(q definitions.QName, s definitions.Sort) (Box, item, bool) {
		switch s {
		case definitions.SortKind:
			k, ok := w.Kinds[q]
			if !ok {
				return Box{}, item{}, false
			}
			b, it := add(q.Pkg, q, sortKind, k.Pos, k.Tags)
			if k.Extends != nil {
				b.Extends = k.Extends.Name
				note(*k.Extends)
			}
			it.ancestors = listAncestors(w, q)
			for _, fd := range k.Fields {
				b.Rows = append(b.Rows, Row{Name: fd.Name, Sort: "field", Type: describeSchema(fd.Schema)})
				if fd.Schema.HasRef {
					note(fd.Schema.Ref)
				}
			}
			for _, lc := range k.Links {
				to := ""
				if ln, ok := w.Links[lc.Link]; ok {
					to = ln.To.Name
					if lc.Inverted {
						to = ln.From.Name
					}
				}
				b.Rows = append(b.Rows, Row{Name: lc.Name, Sort: "link", Type: to, Count: lang.CountText(lc)})
			}
			return b, it, true
		case definitions.SortValueType:
			v, ok := w.ValueTypes[q]
			if !ok {
				return Box{}, item{}, false
			}
			b, it := add(q.Pkg, q, sortValueType, v.Pos, v.Tags)
			b.Rows = describeValueType(v.Schema)
			return b, it, true
		case definitions.SortAction:
			a, ok := w.Actions[q]
			if !ok {
				return Box{}, item{}, false
			}
			b, it := add(q.Pkg, q, sortAction, a.Pos, a.Tags)
			b.Rows = append(b.Rows, Row{Name: "on", Sort: "link", Type: a.Target.Name})
			note(a.Target)
			return b, it, true
		case definitions.SortActor:
			a, ok := w.Actors[q]
			if !ok {
				return Box{}, item{}, false
			}
			b, it := add(q.Pkg, q, sortActor, a.Pos, nil)
			for _, lc := range a.Links {
				b.Rows = append(b.Rows, Row{Name: lc.Name, Sort: "link", Count: lang.CountText(lc)})
			}
			return b, it, true
		default:
			return Box{}, item{}, false
		}
	}

	derived := listDerivedLinks(w)
	var links []definitions.Link
	for _, r := range defined {
		if r.Sort == definitions.SortLink {
			if ln, ok := w.Links[r.Q]; ok {
				links = append(links, ln)
				note(ln.From)
				note(ln.To)
			}
			continue
		}
		b, it, ok := boxOf(r.Q, r.Sort)
		if !ok {
			continue
		}
		c.boxes = append(c.boxes, b)
		c.items = append(c.items, it)
	}
	// The definitions of dependencies that the package refers to, in a
	// stable order: by package, then by name.
	deps := make([]definitions.QName, 0, len(refs))
	for q := range refs {
		deps = append(deps, q)
	}
	slices.SortFunc(deps, func(a, b definitions.QName) int {
		return strings.Compare(a.Pkg+"\x00"+a.Name, b.Pkg+"\x00"+b.Name)
	})
	for _, q := range deps {
		var s definitions.Sort
		switch {
		case hasKind(w, q):
			s = definitions.SortKind
		case hasValueType(w, q):
			s = definitions.SortValueType
		case hasActor(w, q):
			s = definitions.SortActor
		default:
			continue
		}
		b, it, ok := boxOf(q, s)
		if !ok {
			continue
		}
		addBand(q.Pkg, b.File)
		c.boxes = append(c.boxes, b)
		c.items = append(c.items, it)
	}
	for _, ln := range links {
		pkg := w.Packages[ln.Q.Pkg]
		file := strings.TrimPrefix(ln.Pos.File, pkg.Dir+"/")
		it := item{name: ln.Q.Name, sort: sortLink, pkg: ln.Q.Pkg, file: file, tags: tagNames(ln.Tags), future: future[ln.Q.Name], pending: pending[ln.Q.Name]}
		c.items = append(c.items, it)
		c.arrows = append(c.arrows, Arrow{
			Name: ln.Q.Name, From: ln.From.Name, To: ln.To.Name, Reads: ln.Reads,
			Derived: derived[ln.Q] || ln.Chains,
		})
	}
	for _, it := range c.items {
		c.byName[it.name] = it
	}
	return c
}

// bandID names the band of a file of a package.
func bandID(pkg, file string) string {
	return pkg + ":" + file
}

// groupID is the id of the band of a group.
func groupID(title string) string {
	return "group:" + title
}

// listPlaces maps each package and band that the stylesheet pins to its
// position.
func listPlaces(st File) map[string]*Anchor {
	out := map[string]*Anchor{}
	for _, a := range st.Anchors {
		if a.Anchor.X != nil && a.Anchor.Y != nil {
			out[a.Box] = &Anchor{X: a.Anchor.X, Y: a.Anchor.Y}
		}
	}
	return out
}

// hasKey says whether a statement's mapping has a key.
func hasKey(n *yaml.Node, key string) bool {
	if n == nil || n.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return true
		}
	}
	return false
}

// tagNames returns the names of tags.
func tagNames(tags []definitions.Tag) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		out = append(out, t.Name)
	}
	return out
}

// listAncestors returns the kinds that a kind extends, nearest first.
func listAncestors(w definitions.World, q definitions.QName) []string {
	var out []string
	seen := map[definitions.QName]bool{q: true}
	for k, ok := w.Kinds[q]; ok && k.Extends != nil && !seen[*k.Extends]; k, ok = w.Kinds[*k.Extends] {
		seen[*k.Extends] = true
		out = append(out, k.Extends.Name)
	}
	return out
}

// listDerivedLinks returns the links that a derivative adds.
func listDerivedLinks(w definitions.World) map[definitions.QName]bool {
	out := map[definitions.QName]bool{}
	for _, st := range w.Statements {
		for _, d := range st.Derive {
			if d.Type == definitions.DeriveLink {
				out[d.Link] = true
			}
		}
	}
	return out
}

// describeSchema returns the type of a field, as a row shows it.
func describeSchema(s definitions.Schema) string {
	switch {
	case s.HasRef:
		return s.Ref.Name
	case s.Type == "array" && s.Items != nil:
		return describeSchema(*s.Items) + "[]"
	case len(s.Enum) > 0:
		parts := make([]string, 0, len(s.Enum))
		for _, v := range s.Enum {
			parts = append(parts, v.String())
		}
		return strings.Join(parts, " | ")
	case len(s.OneOf) > 0:
		parts := make([]string, 0, len(s.OneOf))
		for _, o := range s.OneOf {
			parts = append(parts, describeSchema(o))
		}
		return strings.Join(parts, " | ")
	default:
		return s.Type
	}
}

// describeValueType returns the rows of a value type: one row for each
// value when it lists them, or else one row with its type.
func describeValueType(s definitions.Schema) []Row {
	if len(s.Enum) > 0 {
		rows := make([]Row, 0, len(s.Enum))
		for _, v := range s.Enum {
			rows = append(rows, Row{Name: v.String(), Sort: "value"})
		}
		return rows
	}
	if t := describeSchema(s); t != "" {
		return []Row{{Name: "is", Sort: "field", Type: t}}
	}
	return []Row{}
}

func hasKind(w definitions.World, q definitions.QName) bool {
	_, ok := w.Kinds[q]
	return ok
}

func hasValueType(w definitions.World, q definitions.QName) bool {
	_, ok := w.ValueTypes[q]
	return ok
}

func hasActor(w definitions.World, q definitions.QName) bool {
	_, ok := w.Actors[q]
	return ok
}

// listDrawn lists the packages that the map draws in full. A package that
// defines nothing, such as one that only gathers others, is drawn as the
// packages it reads: those that depend on fewer packages first, then by name.
func listDrawn(w definitions.World) []string {
	root := w.Packages[w.Root]
	if len(root.Defs) > 0 || len(w.Packages) == 1 {
		return []string{w.Root}
	}
	depth := map[string]int{}
	var measure func(name string) int
	measure = func(name string) int {
		if d, ok := depth[name]; ok {
			return d
		}
		depth[name] = 0
		d := 0
		for dep := range w.Packages[name].Manifest.DependsOn {
			if _, ok := w.Packages[dep]; ok {
				d = max(d, measure(dep)+1)
			}
		}
		depth[name] = d
		return d
	}
	var out []string
	for name := range w.Packages {
		if name != w.Root {
			out = append(out, name)
			measure(name)
		}
	}
	slices.SortFunc(out, func(a, b string) int {
		if depth[a] != depth[b] {
			return depth[a] - depth[b]
		}
		return strings.Compare(a, b)
	})
	return out
}
