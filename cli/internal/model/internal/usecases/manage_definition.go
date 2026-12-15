// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/yamledit"
)

// Reference is a statement that names another one.
type Reference struct {
	Name    string
	Package string
	Says    string
}

// NamedBy lists the statements that name a definition.
type NamedBy struct {
	Rules []Reference
	Docs  []Reference
	Kinds []Reference
	Links []Reference
}

// ReadDefinitionArgs names a definition of the package or of a dependency.
type ReadDefinitionArgs struct {
	Package definitions.Package
	Name    string
}

// ReadDefinitionResult is a definition as its file writes it, with what
// names it.
type ReadDefinitionResult struct {
	Name       string
	Sort       string
	Package    string
	File       string
	Line       int
	Text       string
	ReadOnly   bool
	Version    string
	Definition string
	Tags       []string
	NamedBy    NamedBy
	Problems   []Problem
}

// ReadDefinition reads one definition.
func ReadDefinition(deps definitions.Dependencies, ctx context.Context, args ReadDefinitionArgs) (ReadDefinitionResult, error) {
	l, ds, err := loadLeniently(deps, ctx, args.Package)
	if err != nil {
		return ReadDefinitionResult{}, err
	}
	w := l.World
	pkgName, def, ok := findDefinition(w, args.Name)
	if !ok {
		return ReadDefinitionResult{}, fmt.Errorf("definition %s: %w", args.Name, ErrNotFound)
	}
	pkg := w.Packages[pkgName]
	data, err := readLoadedFile(l.Source, args.Package, pkg, def.File, pkgName == w.Root)
	if err != nil {
		return ReadDefinitionResult{}, err
	}
	text, line, err := yamledit.ReadStatement(data, args.Name)
	if err != nil {
		return ReadDefinitionResult{}, err
	}
	version, err := hashFiles(args.Package.Files)
	if err != nil {
		return ReadDefinitionResult{}, err
	}
	q := definitions.QName{Pkg: pkgName, Name: args.Name}
	res := ReadDefinitionResult{
		Name: args.Name, Sort: describeSort(def.Sort), Package: pkgName,
		File: strings.TrimPrefix(def.File, pkg.Dir+"/"), Line: line, Text: text,
		ReadOnly: pkgName != w.Root, Version: version, Tags: []string{},
		NamedBy: listNamedBy(w, q),
	}
	res.Definition, res.Tags = describeDefinition(w, q, def.Sort)
	for _, p := range makeProblems(args.Package, ds) {
		if pkgName == w.Root && p.File == res.File && p.Line >= line && p.Line < line+strings.Count(text, "\n") {
			p.Definition = args.Name
			res.Problems = append(res.Problems, p)
		}
	}
	return res, nil
}

// findDefinition finds the package that defines a name: the root package
// first, then its dependencies, in name order.
func findDefinition(w definitions.World, name string) (string, definitions.Definition, bool) {
	if d, ok := w.Packages[w.Root].Defs[name]; ok && d.InverseOf == "" {
		return w.Root, d, true
	}
	names := make([]string, 0, len(w.Packages))
	for n := range w.Packages {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		if d, ok := w.Packages[n].Defs[name]; ok && n != w.Root && d.InverseOf == "" {
			return n, d, true
		}
	}
	return "", definitions.Definition{}, false
}

// readLoadedFile reads a file of a loaded package: through the package's
// files for the root package, which is what edits change, and through the
// files that the load read for a dependency.
func readLoadedFile(loaded source.Files, root definitions.Package, pkg definitions.LoadedPackage, file string, own bool) ([]byte, error) {
	if own {
		return readPackageFile(root, strings.TrimPrefix(file, pkg.Dir+"/"))
	}
	data, err := loaded.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", pkg.Name, err)
	}
	return data, nil
}

// describeSort names a sort as the contract does.
func describeSort(s definitions.Sort) string {
	switch s {
	case definitions.SortKind:
		return "kind"
	case definitions.SortLink:
		return "link"
	case definitions.SortValueType:
		return "valueType"
	case definitions.SortAction:
		return "action"
	case definitions.SortActor:
		return "actor"
	case definitions.SortDoc:
		return "doc"
	default:
		return "rule"
	}
}

// describeDefinition returns the definition sentence and the tags of a
// definition.
func describeDefinition(w definitions.World, q definitions.QName, s definitions.Sort) (string, []string) {
	names := func(ts []definitions.Tag) []string {
		out := []string{}
		for _, t := range ts {
			out = append(out, t.Name)
		}
		return out
	}
	switch s {
	case definitions.SortKind:
		return w.Kinds[q].Definition, names(w.Kinds[q].Tags)
	case definitions.SortLink:
		return w.Links[q].Definition, names(w.Links[q].Tags)
	case definitions.SortValueType:
		return w.ValueTypes[q].Definition, names(w.ValueTypes[q].Tags)
	case definitions.SortAction:
		return w.Actions[q].Definition, names(w.Actions[q].Tags)
	case definitions.SortRule:
		return w.Statements[q].Says, names(w.Statements[q].Tags)
	default:
		return "", []string{}
	}
}

// listNamedBy lists the rules, docs, kinds and links that name a
// definition.
func listNamedBy(w definitions.World, q definitions.QName) NamedBy {
	nb := NamedBy{Rules: []Reference{}, Docs: []Reference{}, Kinds: []Reference{}, Links: []Reference{}}
	ref := func(r definitions.QName, says string) Reference {
		return Reference{Name: r.Name, Package: r.Pkg, Says: says}
	}
	for _, r := range sortedKeys(w.Statements) {
		st := w.Statements[r]
		if st.Type == "" || !isNamedByStatement(st, q) {
			continue
		}
		nb.Rules = append(nb.Rules, ref(r, st.Says))
	}
	docs := map[definitions.QName]bool{}
	if k, ok := w.Kinds[q]; ok {
		for _, d := range k.Docs {
			docs[d] = true
		}
	}
	if a, ok := w.Actions[q]; ok {
		for _, d := range a.Docs {
			docs[d] = true
		}
	}
	for _, d := range sortedKeys(docs) {
		nb.Docs = append(nb.Docs, ref(d, path.Base(w.Docs[d].Path)))
	}
	for _, r := range sortedKeys(w.Kinds) {
		k := w.Kinds[r]
		if r == q {
			continue
		}
		named := (k.Extends != nil && *k.Extends == q) || slices.Contains(k.OneOf, q) ||
			slices.ContainsFunc(k.Fields, func(f definitions.Field) bool { return isSchemaNaming(f.Schema, q) }) ||
			slices.ContainsFunc(k.Links, func(c definitions.LinkCount) bool { return c.Link == q })
		if named {
			nb.Kinds = append(nb.Kinds, ref(r, k.Definition))
		}
	}
	for _, r := range sortedKeys(w.Links) {
		ln := w.Links[r]
		if r != q && (ln.From == q || ln.To == q || (ln.Under != nil && *ln.Under == q)) {
			nb.Links = append(nb.Links, ref(r, ln.Reads))
		}
	}
	return nb
}

// isNamedByStatement says whether a rule's match names a kind or a link.
func isNamedByStatement(st definitions.Statement, q definitions.QName) bool {
	var inBlock func(b definitions.Block) bool
	inConds := func(cs []definitions.Condition) bool {
		for _, c := range cs {
			if c.Kind == q || (c.Block != nil && inBlock(*c.Block)) {
				return true
			}
		}
		return false
	}
	inBlock = func(b definitions.Block) bool {
		return slices.ContainsFunc(b.Kinds, func(k definitions.KindItem) bool { return k.Kind == q }) ||
			slices.ContainsFunc(b.Links, func(l definitions.LinkItem) bool { return l.Link == q }) ||
			inConds(b.Filter)
	}
	return inBlock(st.Match) || inConds(st.Unless) ||
		slices.ContainsFunc(st.Derive, func(d definitions.Derivation) bool { return d.Link == q || d.Kind == q })
}

// isSchemaNaming says whether a schema names a value type.
func isSchemaNaming(s definitions.Schema, q definitions.QName) bool {
	if s.HasRef && s.Ref == q {
		return true
	}
	if s.Items != nil && isSchemaNaming(*s.Items, q) {
		return true
	}
	return slices.ContainsFunc(s.OneOf, func(o definitions.Schema) bool { return isSchemaNaming(o, q) }) ||
		slices.ContainsFunc(s.Properties, func(f definitions.Field) bool { return isSchemaNaming(f.Schema, q) })
}

// sortedKeys returns the names of a map, by package and name.
func sortedKeys[V any](m map[definitions.QName]V) []definitions.QName {
	out := make([]definitions.QName, 0, len(m))
	for q := range m {
		out = append(out, q)
	}
	slices.SortFunc(out, func(a, b definitions.QName) int {
		return strings.Compare(a.Pkg+"\x00"+a.Name, b.Pkg+"\x00"+b.Name)
	})
	return out
}

// ReplaceDefinitionTextArgs is the new text of a definition.
type ReplaceDefinitionTextArgs struct {
	Package     definitions.Package
	Name        string
	BaseVersion string
	Text        string
}

// ReplaceDefinitionText puts new text in the place of a definition. The
// text may rename it, or hold more statements than one.
func ReplaceDefinitionText(deps definitions.Dependencies, ctx context.Context, args ReplaceDefinitionTextArgs) (EditResult, error) {
	file, data, err := findOwnStatement(deps, ctx, args.Package, args.Name)
	if err != nil {
		return EditResult{}, err
	}
	if err := checkVersion(args.Package, args.BaseVersion); err != nil {
		return EditResult{}, err
	}
	if err := checkStatementText(args.Text); err != nil {
		return EditResult{}, err
	}
	next, err := yamledit.ReplaceStatement(data, args.Name, args.Text)
	if err != nil {
		return EditResult{}, err
	}
	return writeAndCheck(deps, ctx, args.Package, "edit "+args.Name, map[string][]byte{file: next})
}

// CreateDefinitionArgs is the text of new statements, and where they go.
type CreateDefinitionArgs struct {
	Package     definitions.Package
	BaseVersion string
	File        string
	Text        string
	After       string
}

// CreateDefinition adds statements to a file of defs/, making the file when
// it does not exist.
func CreateDefinition(deps definitions.Dependencies, ctx context.Context, args CreateDefinitionArgs) (EditResult, error) {
	if err := checkVersion(args.Package, args.BaseVersion); err != nil {
		return EditResult{}, err
	}
	if !strings.HasPrefix(args.File, "defs/") || !strings.HasSuffix(args.File, ".of.yaml") {
		return EditResult{}, BadEditError{Reason: fmt.Sprintf("%s is not a file of defs/: its name ends in .of.yaml", args.File)}
	}
	if err := checkStatementText(args.Text); err != nil {
		return EditResult{}, err
	}
	data, err := fs.ReadFile(args.Package.Files, args.File)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return EditResult{}, fmt.Errorf("read %s: %w", args.File, err)
	}
	if args.After != "" && !yamledit.HasStatement(data, args.After) {
		return EditResult{}, BadEditError{Reason: fmt.Sprintf("%s has no statement %s", args.File, args.After)}
	}
	next, err := yamledit.InsertStatement(data, args.After, args.Text)
	if err != nil {
		return EditResult{}, err
	}
	if err := deps.MakePackageFolder(ctx, args.Package, path.Dir(args.File)); err != nil {
		return EditResult{}, err
	}
	return writeAndCheck(deps, ctx, args.Package, "add to "+args.File, map[string][]byte{args.File: next})
}

// DeleteDefinitionArgs names a definition to remove.
type DeleteDefinitionArgs struct {
	Package     definitions.Package
	Name        string
	BaseVersion string
}

// DeleteDefinition removes a definition from its file. What named it is
// left for the check to report.
func DeleteDefinition(deps definitions.Dependencies, ctx context.Context, args DeleteDefinitionArgs) (EditResult, error) {
	file, data, err := findOwnStatement(deps, ctx, args.Package, args.Name)
	if err != nil {
		return EditResult{}, err
	}
	if err := checkVersion(args.Package, args.BaseVersion); err != nil {
		return EditResult{}, err
	}
	next, err := yamledit.DeleteStatement(data, args.Name)
	if err != nil {
		return EditResult{}, err
	}
	return writeAndCheck(deps, ctx, args.Package, "remove "+args.Name, map[string][]byte{file: next})
}

// findOwnStatement returns the file of the root package that holds a
// statement, as a path in the package, and its contents. A definition of a
// dependency is read-only.
func findOwnStatement(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package, name string) (string, []byte, error) {
	l, _, err := loadLeniently(deps, ctx, pkg)
	if err != nil {
		return "", nil, err
	}
	w := l.World
	root := w.Packages[w.Root]
	for _, f := range root.Files {
		file := strings.TrimPrefix(f, root.Dir+"/")
		data, err := readPackageFile(pkg, file)
		if err != nil {
			return "", nil, err
		}
		if yamledit.HasStatement(data, name) {
			return file, data, nil
		}
	}
	if pkgName, _, ok := findDefinition(w, name); ok && pkgName != w.Root {
		return "", nil, fmt.Errorf("%s: %w", name, ErrReadOnly)
	}
	return "", nil, fmt.Errorf("definition %s: %w", name, ErrNotFound)
}

// checkStatementText refuses text that is not a mapping of statements.
func checkStatementText(text string) error {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return BadEditError{Reason: "the text is not valid YAML: " + strings.TrimPrefix(err.Error(), "yaml: ")}
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode || len(doc.Content[0].Content) == 0 {
		return BadEditError{Reason: "the text is one statement or more: a name, and under it the keys of the statement"}
	}
	return nil
}

// writeAndCheck writes changed files as one edit, keeps the edit in the
// journal under a label, and checks the package.
func writeAndCheck(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package, label string, files map[string][]byte) (EditResult, error) {
	if err := writeFiles(deps, ctx, pkg, label, files, nil); err != nil {
		return EditResult{}, err
	}
	return checkAfterEdit(deps, ctx, pkg)
}
