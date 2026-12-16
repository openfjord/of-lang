// SPDX-License-Identifier: Apache-2.0

// Package load reads a package and its dependencies through the file access
// its caller provides, resolves every import block, and turns each statement
// into the model's definitions.
package load

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/future"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"go.yaml.in/yaml/v3"
)

// ReadDependencyFunc reads a package that the manifest of the package from
// names under dependsOn. It returns definitions.ErrPackageNotFound when there
// is no such package.
type ReadDependencyFunc func(from definitions.Package, name string) (definitions.Package, error)

// Options says how to read a package's dependencies.
type Options struct {
	ReadDependency ReadDependencyFunc
}

// Loaded is a world together with the parsed files it was built from; test
// files need these to resolve their own imports.
type Loaded struct {
	World definitions.World
	// Source reads the files of every package the load read.
	Source source.Files
	Files  map[string]source.File
	// Futures holds the future statements of every package the load read.
	Futures future.Set
}

// Read loads a package and every package it depends on, and resolves all
// their definitions. It returns an error only when a package cannot be read
// at all; every other problem is a diagnostic.
func Read(root definitions.Package, opts Options) (Loaded, []definitions.Diagnostic, error) {
	st := state{
		opts:     opts,
		packages: map[string]definitions.LoadedPackage{},
		files:    map[string]source.File{},
		loading:  map[string]bool{},
		unused:   map[string][]definitions.Diagnostic{},
	}
	rootName, err := loadPackage(&st, root, "", definitions.Pos{})
	if err != nil {
		return Loaded{}, nil, err
	}
	w := definitions.World{
		Root:       rootName,
		Packages:   st.packages,
		Kinds:      map[definitions.QName]definitions.Kind{},
		Links:      map[definitions.QName]definitions.Link{},
		ValueTypes: map[definitions.QName]definitions.ValueType{},
		Docs:       map[definitions.QName]definitions.Doc{},
		Statements: map[definitions.QName]definitions.Statement{},
		Actions:    map[definitions.QName]definitions.Action{},
		Actors:     map[definitions.QName]definitions.Actor{},
		Inverses:   map[definitions.QName]definitions.QName{},
	}
	for _, name := range sortKeys(st.packages) {
		pkg := st.packages[name]
		for defName, d := range pkg.Defs {
			if d.InverseOf != "" {
				w.Inverses[definitions.QName{Pkg: name, Name: defName}] = definitions.QName{Pkg: name, Name: d.InverseOf}
			}
		}
		st.diags = append(st.diags, findFileCircles(st.files, pkg)...)
		for defName, d := range pkg.Defs {
			if d.Sort == definitions.SortDoc {
				q := definitions.QName{Pkg: name, Name: defName}
				w.Docs[q] = definitions.Doc{Q: q, Pos: d.Pos, Path: d.File}
			}
		}
		for _, file := range pkg.Files {
			f := st.files[file]
			scope, ds := ResolveScope(st.view, st.packages, pkg, f)
			st.diags = append(st.diags, ds...)
			st.diags = append(st.diags, DropUnusedOfFailed(st.unused[file], ds, f)...)
			for _, e := range f.Entries {
				st.diags = append(st.diags, decodeDefinition(st.view, &w, pkg, f.Path, e, scope)...)
			}
		}
	}
	futures := future.Collect(st.files)
	l := Loaded{World: w, Source: st.view, Files: st.files, Futures: futures}
	return l, diag.Sort(futures.Mark(st.diags)), nil
}

type state struct {
	opts     Options
	sources  []definitions.Package
	view     source.Files
	packages map[string]definitions.LoadedPackage
	files    map[string]source.File
	loading  map[string]bool
	diags    []definitions.Diagnostic
	// unused holds the imports that each file does not use, until the
	// imports that fail are known.
	unused map[string][]definitions.Diagnostic
}

// ManifestNames are the names a manifest may have.
var ManifestNames = []string{"package.of.yaml", "package.of.yml"}

// OldManifestNames are the names a manifest had before, each with its new
// name. The tool finds a package by them, only to refuse it and say to
// rename the manifest (PK1).
var OldManifestNames = map[string]string{"package.yaml": "package.of.yaml", "package.yml": "package.of.yml"}

var lockNames = []string{"package.of.lock.yaml", "package.of.lock.yml"}

// oldLockNames are the names the lock file had before, each with its new
// name (PK16).
var oldLockNames = map[string]string{"package.lock.yaml": "package.of.lock.yaml", "package.lock.yml": "package.of.lock.yml"}

// embeddedFolder is the folder of a package that holds the packages it
// embeds, one folder each (PK20).
const embeddedFolder = "packages"

// checkEmbedded checks that each folder in packages/ holds a package whose
// name ends with the folder's name, and that the manifest depends on it
// (PK20). The package itself is checked when it is loaded as a dependency.
func checkEmbedded(st *state, pkg *definitions.LoadedPackage) {
	dir := path.Join(pkg.Dir, embeddedFolder)
	entries, err := st.view.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		at := path.Join(dir, name)
		switch {
		case strings.HasPrefix(name, "."):
			continue
		case !e.IsDir():
			st.diags = append(st.diags, diag.Make(definitions.Pos{File: at}, "PK20", "packages/ holds only folders, one for each package"))
			continue
		}
		file, ok := findManifestPath(st.view, at)
		if !ok {
			if hasFiles(st.view, at) {
				st.diags = append(st.diags, diag.Make(definitions.Pos{File: at}, "PK20", "packages/%s holds no package", name))
			}
			continue
		}
		data, err := st.view.ReadFile(file)
		if err != nil {
			continue
		}
		m, _ := parseManifest(file, data)
		if m.Package == "" {
			continue
		}
		if m.Package[strings.LastIndex(m.Package, "/")+1:] != name {
			st.diags = append(st.diags, diag.Make(definitions.Pos{File: file}, "PK20", "packages/%s holds %s; its folder has the last part of its name", name, m.Package))
		}
		if _, ok := pkg.Manifest.DependsOn[m.Package]; !ok {
			st.diags = append(st.diags, diag.Make(pkg.Manifest.Pos, "PK20", "the package embeds %s in packages/%s, but dependsOn does not name it", m.Package, name))
		}
	}
}

// refuseOldName returns the problem with a file at the top of a package
// that has the old name of the manifest or the lock file: rename it, or,
// when the package has the file by its new name too, remove it.
func refuseOldName(dir, old, renamed, rule, what string, present []string) definitions.Diagnostic {
	at := definitions.Pos{File: path.Join(dir, old)}
	if len(present) > 0 {
		return diag.Make(at, rule, "%s is the old name of the %s, and the package has %s: remove %s", old, what, present[0], old)
	}
	return diag.Make(at, rule, "%s is the old name of the %s: rename it to %s", old, what, renamed)
}

// ReadmeName is the file at the top of a package that introduces it (PK19).
const ReadmeName = "README.md"

// findManifestPath finds the manifest of the package in dir. With no
// manifest, it finds one with an old name, which collectFiles refuses (PK1).
func findManifestPath(files source.Files, dir string) (string, bool) {
	for _, name := range slices.Concat(ManifestNames, slices.Sorted(maps.Keys(OldManifestNames))) {
		p := path.Join(dir, name)
		if files.Exists(p) {
			return p, true
		}
	}
	return "", false
}

// ReadPackageName returns the package name a manifest declares, or an empty
// string. Package readers use it to find a dependency by name.
func ReadPackageName(file string, data []byte) string {
	m, _ := parseManifest(file, data)
	return m.Package
}

func loadPackage(st *state, src definitions.Package, wantName string, from definitions.Pos) (string, error) {
	dir := src.Origin
	st.sources = append(st.sources, src)
	st.view = source.View(st.sources...)
	file, ok := findManifestPath(st.view, dir)
	if !ok {
		return "", fmt.Errorf("%s has no package.of.yaml or package.of.yml", dir)
	}
	data, err := st.view.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("read package manifest: %w", err)
	}
	m, ds := parseManifest(file, data)
	st.diags = append(st.diags, ds...)
	if m.Package == "" {
		return "", fmt.Errorf("%s: package: is missing", file)
	}
	if wantName != "" && m.Package != wantName {
		st.diags = append(st.diags, diag.Make(from, "PK9", "found %s, which is package %s, not %s", dir, m.Package, wantName))
	}
	if _, ok := st.packages[m.Package]; ok {
		return m.Package, nil
	}
	st.loading[m.Package] = true
	pkg := definitions.LoadedPackage{Name: m.Package, Dir: dir, Manifest: m, Defs: map[string]definitions.Definition{}}
	if err := collectFiles(st, &pkg); err != nil {
		return "", err
	}
	st.packages[m.Package] = pkg
	for _, dep := range sortKeys(m.DependsOn) {
		if !packageNamePattern.MatchString(dep) {
			// Not a package name (PK7), so there is nothing to look for.
			continue
		}
		if st.loading[dep] {
			st.diags = append(st.diags, diag.Make(m.Pos, "PK10", "packages depend on each other in a circle through %s", dep))
			continue
		}
		depSrc, err := st.opts.ReadDependency(src, dep)
		if errors.Is(err, definitions.ErrPackageNotFound) {
			st.diags = append(st.diags, diag.Make(m.Pos, "PK9", "dependency %s %v", dep, err))
			continue
		}
		if err != nil {
			return "", fmt.Errorf("read dependency %s: %w", dep, err)
		}
		if _, err := loadPackage(st, depSrc, dep, m.Pos); err != nil {
			return "", err
		}
		depVersion := st.packages[dep].Manifest.Version
		if !isVersionInRange(m.DependsOn[dep], depVersion) {
			st.diags = append(st.diags, diag.Make(m.Pos, "PK9", "%s needs %s %s, but found version %s", m.Package, dep, m.DependsOn[dep], depVersion))
		}
	}
	st.loading[m.Package] = false
	return m.Package, nil
}

// collectFiles checks a package's layout, reads every file in its defs/
// folder, and lists its examples, tests and docs. Each folder is optional.
func collectFiles(st *state, pkg *definitions.LoadedPackage) error {
	entries, err := st.view.ReadDir(pkg.Dir)
	if err != nil {
		return fmt.Errorf("read package %s: %w", pkg.Name, err)
	}
	var manifests, oldManifests, locks, oldLocks []string
	for _, e := range entries {
		name := e.Name()
		switch {
		case strings.HasPrefix(name, "."):
			// Hidden files belong to editors and version control, not the
			// package.
		case slices.Contains(ManifestNames, name) && !e.IsDir():
			manifests = append(manifests, name)
		case OldManifestNames[name] != "" && !e.IsDir():
			oldManifests = append(oldManifests, name)
		case slices.Contains(lockNames, name) && !e.IsDir():
			locks = append(locks, name)
		case oldLockNames[name] != "" && !e.IsDir():
			oldLocks = append(oldLocks, name)
		case name == ReadmeName && !e.IsDir():
			pkg.Readme = path.Join(pkg.Dir, name)
		case slices.Contains([]string{"defs", "tests"}, name) && e.IsDir():
			// Read below.
		case name == "docs" && e.IsDir():
			// Documentation about the package. The tool reads only its
			// examples/, below (PK22).
		case name == "views" && e.IsDir():
			// Views and stylesheets, which present the package and define
			// nothing; the check reads them apart (VW5).
		case name == embeddedFolder && e.IsDir():
			checkEmbedded(st, pkg)
		case e.IsDir() && !hasFiles(st.view, path.Join(pkg.Dir, name)):
			// A folder with no files is the same as no folder (PK1).
		default:
			st.diags = append(st.diags, diag.Make(definitions.Pos{File: path.Join(pkg.Dir, name)}, "PK1", "the top level of a package holds only the manifest, the lock file, README.md, defs/, docs/, packages/, tests/ and views/"))
		}
	}
	if pkg.Readme == "" && len(manifests) > 0 {
		st.diags = append(st.diags, diag.Make(definitions.Pos{File: path.Join(pkg.Dir, manifests[0])}, "PK19", "the package has no README.md"))
	}
	if len(manifests) > 1 {
		st.diags = append(st.diags, diag.Make(definitions.Pos{File: path.Join(pkg.Dir, manifests[1])}, "PK1", "a package has package.of.yaml or package.of.yml, not both"))
	}
	for _, name := range oldManifests {
		st.diags = append(st.diags, refuseOldName(pkg.Dir, name, OldManifestNames[name], "PK1", "manifest", manifests))
	}
	if len(locks) > 1 {
		st.diags = append(st.diags, diag.Make(definitions.Pos{File: path.Join(pkg.Dir, locks[1])}, "PK16", "a package has package.of.lock.yaml or package.of.lock.yml, not both"))
	}
	for _, name := range oldLocks {
		st.diags = append(st.diags, refuseOldName(pkg.Dir, name, oldLockNames[name], "PK16", "lock file", locks))
	}
	var form source.Form
	var formPath string
	languageFile := func(file string) bool {
		f, ok := source.DetectForm(file)
		if !ok {
			st.diags = append(st.diags, diag.Make(definitions.Pos{File: file}, "FL15", "files in defs/, docs/examples/ and tests/ end in .of.yaml, .of.yml or .of.json, and docs in defs/ in .of.md"))
			return false
		}
		switch {
		case form == "":
			form, formPath = f, file
		case f != form:
			st.diags = append(st.diags, diag.Make(definitions.Pos{File: file}, "FL18", "this file is %s, but %s is %s; all the files of a package use one form", f, makeRelPath(pkg.Dir, formPath), form))
		}
		return true
	}
	err = walkFiles(st.view, path.Join(pkg.Dir, "defs"), func(file string) error {
		if strings.HasSuffix(file, DocSuffix) {
			pkg.Docs = append(pkg.Docs, file)
			return addDoc(st, pkg, file)
		}
		if !languageFile(file) {
			return nil
		}
		raw, ds, err := source.ReadFile(st.view, file)
		if err != nil {
			return err
		}
		st.diags = append(st.diags, ds...)
		st.unused[file] = source.FindUnusedImports(raw)
		f, ds := source.ReadStatements(raw)
		st.diags = append(st.diags, ds...)
		st.files[file] = f
		pkg.Files = append(pkg.Files, file)
		for _, e := range f.Entries {
			addDefinition(st, pkg, e, file)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("read package %s: %w", pkg.Name, err)
	}
	for _, folder := range []struct {
		name  string
		paths *[]string
	}{{ExamplesFolder, &pkg.Examples}, {"tests", &pkg.Tests}} {
		err = walkFiles(st.view, path.Join(pkg.Dir, folder.name), func(file string) error {
			if !languageFile(file) {
				return nil
			}
			*folder.paths = append(*folder.paths, file)
			return nil
		})
		if err != nil {
			return fmt.Errorf("read %s of %s: %w", folder.name, pkg.Name, err)
		}
	}
	return nil
}

// ExamplesFolder holds the files of facts that describe particular cases
// (PK22).
const ExamplesFolder = "docs/examples"

// DocSuffix ends the name of each doc in defs/ (FL15).
const DocSuffix = ".of.md"

// addDoc reads the front matter of a doc in defs/ and, when it names the
// doc, defines the name in the package (DC3).
func addDoc(st *state, pkg *definitions.LoadedPackage, file string) error {
	data, err := st.view.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	name, pos, ds := ReadDocName(file, data)
	st.diags = append(st.diags, ds...)
	if name != "" {
		define(st, pkg, name, definitions.Definition{Sort: definitions.SortDoc, Pos: pos, File: file})
	}
	return nil
}

// ReadDocName reads the name of a doc from its front matter: a block of YAML
// between two lines of ---, at the top of the file, that holds doc and no
// other key (DC3). It returns "" when the doc has no front matter.
func ReadDocName(file string, data []byte) (string, definitions.Pos, []definitions.Diagnostic) {
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 || strings.TrimRight(lines[0], "\r ") != "---" {
		return "", definitions.Pos{}, nil
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], "\r ") == "---" {
			end = i
			break
		}
	}
	top := definitions.Pos{File: file, Line: 1, Column: 1}
	if end < 0 {
		return "", top, []definitions.Diagnostic{diag.Make(top, "DC3", "the front matter of a doc ends with a line of ---")}
	}
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(strings.Join(lines[1:end], "\n")), &node); err != nil {
		return "", top, []definitions.Diagnostic{diag.Make(top, "DC3", "the front matter of a doc is YAML: %v", err)}
	}
	var ds []definitions.Diagnostic
	if len(node.Content) == 0 || node.Content[0].Kind != yaml.MappingNode {
		return "", top, []definitions.Diagnostic{diag.Make(top, "DC3", "the front matter of a doc needs doc:")}
	}
	m := node.Content[0]
	name, namePos := "", top
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		pos := definitions.Pos{File: file, Line: k.Line + 1, Column: k.Column}
		switch {
		case k.Value != "doc":
			ds = append(ds, diag.Make(pos, "DC3", "%s is not allowed in the front matter of a doc; allowed: [doc]", k.Value))
		case v.Kind != yaml.ScalarNode || v.Value == "":
			ds = append(ds, diag.Make(pos, "DC3", "doc is the name of the doc"))
		default:
			name, namePos = v.Value, definitions.Pos{File: file, Line: v.Line + 1, Column: v.Column}
		}
	}
	if name == "" && len(ds) == 0 {
		ds = append(ds, diag.Make(top, "DC3", "the front matter of a doc needs doc:"))
	}
	return name, namePos, ds
}

// walkFiles calls fn for every file under dir, in name order, descending into
// each folder where it appears. It skips files whose names start with a dot.
// A missing dir counts as empty.
func walkFiles(files source.Files, dir string, fn func(file string) error) error {
	if !files.Exists(dir) {
		return nil
	}
	entries, err := files.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		file := path.Join(dir, e.Name())
		switch {
		case e.IsDir():
			if err := walkFiles(files, file, fn); err != nil {
				return err
			}
		case !strings.HasPrefix(e.Name(), "."):
			if err := fn(file); err != nil {
				return err
			}
		}
	}
	return nil
}

func addDefinition(st *state, pkg *definitions.LoadedPackage, e source.Entry, file string) {
	sort := definitions.Sort(e.Is)
	if !slices.Contains(lang.DefinitionSorts, sort) {
		if slices.Contains(lang.TestSorts, sort) {
			where := "tests/"
			if sort == definitions.SortFact {
				where = ExamplesFolder + "/"
			}
			st.diags = append(st.diags, diag.Make(e.Pos, "FL4", "%s is a %s; those belong in %s", e.Name, sort, where))
			return
		}
		if e.Is == "Constraint" || e.Is == "Derivative" {
			st.diags = append(st.diags, diag.Make(e.Pos, "FL1", "%s says is: %s; a constraint or a derivative is a Rule, with is: Rule and type: %s", e.Name, e.Is, strings.ToLower(e.Is)))
			return
		}
		st.diags = append(st.diags, diag.Make(e.Pos, "FL1", "%s says is: %s; a statement in defs/ is one of %v", e.Name, e.Is, lang.DefinitionSorts))
		return
	}
	define(st, pkg, e.Name, definitions.Definition{Sort: sort, Pos: e.Pos, File: file})
	if sort != definitions.SortLink {
		return
	}
	m, ok := source.ReadMap(file, e.Node, &st.diags)
	if !ok {
		return
	}
	var ignored []definitions.Diagnostic
	if inv, ok := source.GetScalar(m, "inverse", &ignored); ok {
		define(st, pkg, inv, definitions.Definition{Sort: definitions.SortLink, Pos: e.Pos, File: file, InverseOf: e.Name})
	}
}

func define(st *state, pkg *definitions.LoadedPackage, name string, d definitions.Definition) {
	if name == "import" {
		st.diags = append(st.diags, diag.Make(d.Pos, "FL5", "import cannot name a statement"))
		return
	}
	if prev, ok := pkg.Defs[name]; ok {
		st.diags = append(st.diags, diag.Make(d.Pos, "FL6", "%s is already defined at %s", name, diag.FormatPos(prev.Pos)))
		return
	}
	for other, prev := range pkg.Defs {
		if strings.EqualFold(other, name) {
			st.diags = append(st.diags, diag.Make(d.Pos, "FL6", "%s differs from %s, defined at %s, only by case", name, other, diag.FormatPos(prev.Pos)))
		}
	}
	pkg.Defs[name] = d
}

// ResolveScope resolves a file's import block into the names the file may use:
// its own definitions, and what it imports.
func ResolveScope(files source.Files, pkgs map[string]definitions.LoadedPackage, pkg definitions.LoadedPackage, f source.File) (map[string]lang.Ref, []definitions.Diagnostic) {
	scope := map[string]lang.Ref{}
	var ds []definitions.Diagnostic
	for name, d := range pkg.Defs {
		if d.File == f.Path {
			scope[name] = makeRef(pkg.Name, name, d)
		}
	}
	// broken puts a name of an import that failed in the scope, so that its
	// uses do not also report it as missing.
	broken := func(name string) {
		if _, ok := scope[name]; !ok {
			scope[name] = lang.Ref{Broken: true}
		}
	}
	for _, imp := range f.Imports {
		target, file, ok := resolveImportSource(files, pkgs, pkg, f.Path, imp, &ds)
		if !ok {
			for _, u := range imp.Uses {
				broken(u.As)
			}
			continue
		}
		for _, u := range imp.Uses {
			d, ok := target.Defs[u.Name]
			switch {
			case !ok && file != "":
				ds = append(ds, diag.Make(u.Pos, "FL10", "%s is not defined in %s", u.Name, imp.From))
				broken(u.As)
				continue
			case !ok:
				ds = append(ds, diag.Make(u.Pos, "FL11", "%s is not defined in package %s", u.Name, target.Name))
				broken(u.As)
				continue
			case file != "" && d.File != file:
				ds = append(ds, diag.Make(u.Pos, "FL10", "%s is not defined in %s; it is in %s", u.Name, imp.From, makeRelPath(pkg.Dir, d.File)))
				broken(u.As)
				continue
			case file == "" && !isExported(target, u.Name, d):
				ds = append(ds, diag.Make(u.Pos, "FL11", "%s is not exported by package %s", u.Name, target.Name))
				broken(u.As)
				continue
			}
			if prev, ok := scope[u.As]; ok && prev.Q != (definitions.QName{Pkg: target.Name, Name: u.Name}) {
				ds = append(ds, diag.Make(u.Pos, "FL12", "%s is already a name in this file; rename one with as:", u.As))
				continue
			}
			scope[u.As] = makeRef(target.Name, u.Name, d)
		}
	}
	return scope, ds
}

// DropUnusedOfFailed leaves out of unused each name of an import that
// failed: the import has the problem, not the name. ds are the problems
// that ResolveScope gave for the file.
func DropUnusedOfFailed(unused, ds []definitions.Diagnostic, f source.File) []definitions.Diagnostic {
	at := map[definitions.Pos]bool{}
	for _, d := range ds {
		at[d.Pos] = true
	}
	failed := map[definitions.Pos]bool{}
	for _, imp := range f.Imports {
		for _, u := range imp.Uses {
			if at[imp.Pos] || at[u.Pos] {
				failed[u.Pos] = true
			}
		}
	}
	var out []definitions.Diagnostic
	for _, d := range unused {
		if !failed[d.Pos] {
			out = append(out, d)
		}
	}
	return out
}

func resolveImportSource(files source.Files, pkgs map[string]definitions.LoadedPackage, pkg definitions.LoadedPackage, file string, imp source.Import, ds *[]definitions.Diagnostic) (definitions.LoadedPackage, string, bool) {
	switch {
	case strings.HasPrefix(imp.From, "file:"):
		rel := strings.TrimPrefix(imp.From, "file:")
		target := path.Clean(path.Join(path.Dir(file), rel))
		if !strings.HasPrefix(target, pkg.Dir+"/") {
			*ds = append(*ds, diag.Make(imp.Pos, "FL10", "%s is outside package %s; import from another package with pkg:", imp.From, pkg.Name))
			return definitions.LoadedPackage{}, "", false
		}
		if !files.Exists(target) {
			*ds = append(*ds, diag.Make(imp.Pos, "FL10", "%s does not exist", imp.From))
			return definitions.LoadedPackage{}, "", false
		}
		return pkg, target, true
	case strings.HasPrefix(imp.From, "pkg:"):
		name := strings.TrimPrefix(imp.From, "pkg:")
		if _, ok := pkg.Manifest.DependsOn[name]; !ok {
			*ds = append(*ds, diag.Make(imp.Pos, "FL11", "package %s is not in dependsOn", name))
			return definitions.LoadedPackage{}, "", false
		}
		target, ok := pkgs[name]
		if !ok {
			*ds = append(*ds, diag.Make(imp.Pos, "PK9", "package %s was not found", name))
			return definitions.LoadedPackage{}, "", false
		}
		return target, "", true
	default:
		*ds = append(*ds, diag.Make(imp.Pos, "FL17", "%s must start with a scheme: file: or pkg:", imp.From))
		return definitions.LoadedPackage{}, "", false
	}
}

func isExported(pkg definitions.LoadedPackage, name string, d definitions.Definition) bool {
	ex := pkg.Manifest.Exports
	// An actor leaves its package only through the actors list (AT5).
	if d.Sort == definitions.SortActor {
		return slices.Contains(ex.Actors, name)
	}
	if d.InverseOf != "" {
		return slices.Contains(ex.Links, d.InverseOf)
	}
	return slices.Contains(ex.Kinds, name) || slices.Contains(ex.Links, name) || slices.Contains(ex.ValueTypes, name)
}

func makeRef(pkg, name string, d definitions.Definition) lang.Ref {
	if d.InverseOf != "" {
		return lang.Ref{Sort: definitions.SortLink, Q: definitions.QName{Pkg: pkg, Name: d.InverseOf}, Inverted: true}
	}
	return lang.Ref{Sort: d.Sort, Q: definitions.QName{Pkg: pkg, Name: name}}
}

func makeRelPath(base, file string) string {
	if rel, ok := strings.CutPrefix(file, base+"/"); ok {
		return rel
	}
	return file
}

func sortKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// BuiltinTypes are the JSON Schema types a field may name without importing.
var BuiltinTypes = []string{"string", "integer", "number", "boolean", "array", "object"}

// ReadValue reads a literal value. There is no null: a value is always
// something.
func ReadValue(path string, n *yaml.Node, ds *[]definitions.Diagnostic) (definitions.Value, bool) {
	return readValue(path, n, ds)
}

// Resolve looks up a name in a file's scope. An empty sort accepts a name of
// any sort.
func Resolve(scope map[string]lang.Ref, name string, sort definitions.Sort, pos definitions.Pos, rule string, ds *[]definitions.Diagnostic) (lang.Ref, bool) {
	return resolve(scope, name, sort, pos, rule, ds)
}

// ReadRuleType reads the type of a rule: constraint or derivative. ok is false
// when the type is missing or is neither.
func ReadRuleType(path string, m source.Map, name string, ds *[]definitions.Diagnostic) (definitions.RuleType, bool) {
	return readRuleType(path, m, name, ds)
}

// DecodeStatement decodes a rule of the given type, or a pattern under a test's
// matches key. The caller reads the pattern's are key.
func DecodeStatement(q definitions.QName, t definitions.RuleType, path string, m source.Map, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) definitions.Statement {
	return decodeStatement(q, t, path, m, scope, ds)
}

// IsVariable reports whether a word is a variable: a $, a lowercase letter,
// then letters and digits.
func IsVariable(s string) bool {
	return isVariable(s)
}

// hasFiles says whether a folder holds a file, in it or in a folder in it.
func hasFiles(files source.Files, dir string) bool {
	entries, err := files.ReadDir(dir)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(entries, func(e fs.DirEntry) bool {
		return !e.IsDir() || hasFiles(files, path.Join(dir, e.Name()))
	})
}
