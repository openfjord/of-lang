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
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/uimap"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/yamledit"
)

// OperationType names what an operation does.
type OperationType string

// The operations that the map makes.
const (
	OpRename       OperationType = "rename"
	OpAddKind      OperationType = "addKind"
	OpAddLink      OperationType = "addLink"
	OpSetExtends   OperationType = "setExtends"
	OpSetLinkCount OperationType = "setLinkCount"
	OpSetField     OperationType = "setField"
	OpRemoveField  OperationType = "removeField"
	OpMove         OperationType = "move"
	OpSetTags      OperationType = "setTags"
)

// Operation is one structured edit. Each type uses some of the fields, as
// the contract's operations name them.
type Operation struct {
	Op         OperationType
	Name       string
	NewName    string
	File       string
	Definition string
	Extends    string
	From       string
	To         string
	Reads      string
	Kind       string
	Link       string
	Count      string
	Field      string
	Type       string
	Tags       []string
}

// ApplyEditsArgs is a batch of operations.
type ApplyEditsArgs struct {
	Package     definitions.Package
	BaseVersion string
	Operations  []Operation
}

// ApplyEdits applies operations in order, all or none: the files are
// written only when every operation applies.
func ApplyEdits(deps definitions.Dependencies, ctx context.Context, args ApplyEditsArgs) (EditResult, error) {
	if err := checkVersion(args.Package, args.BaseVersion); err != nil {
		return EditResult{}, err
	}
	ed, err := startEditing(deps, ctx, args.Package)
	if err != nil {
		return EditResult{}, err
	}
	for i, op := range args.Operations {
		if err := applyOperation(&ed, op); err != nil {
			var bad BadEditError
			if errors.As(err, &bad) {
				return EditResult{}, BadEditError{Reason: fmt.Sprintf("operation %d (%s): %s", i+1, op.Op, bad.Reason)}
			}
			return EditResult{}, fmt.Errorf("operation %d (%s): %w", i+1, op.Op, err)
		}
	}
	changed := map[string][]byte{}
	for file, data := range ed.files {
		if string(data) != string(ed.original[file]) {
			changed[file] = data
		}
	}
	for _, f := range ed.newFolders {
		if err := deps.MakePackageFolder(ctx, args.Package, f); err != nil {
			return EditResult{}, err
		}
	}
	return writeAndCheck(deps, ctx, args.Package, labelOperations(args.Operations), changed)
}

// editing is the files of a batch while it applies: what each file holds
// now, and where each name is defined.
type editing struct {
	root       string
	files      map[string][]byte
	original   map[string][]byte
	defsFiles  []string
	where      map[string]string // a name of the root package → its file
	foreign    map[string]string // a name of a dependency → its package
	newFolders []string
}

// startEditing reads the root package's files that edits can change: its
// files of the language and of its views/.
func startEditing(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package) (editing, error) {
	l, _, err := loadLeniently(deps, ctx, pkg)
	if err != nil {
		return editing{}, err
	}
	w := l.World
	root := w.Packages[w.Root]
	ed := editing{root: w.Root, files: map[string][]byte{}, original: map[string][]byte{}, where: map[string]string{}, foreign: map[string]string{}}
	rel := func(p string) string { return strings.TrimPrefix(p, root.Dir+"/") }
	for _, f := range slices.Concat(root.Files, root.Examples, root.Tests) {
		data, err := readPackageFile(pkg, rel(f))
		if err != nil {
			return editing{}, err
		}
		ed.files[rel(f)] = data
		ed.original[rel(f)] = data
	}
	for _, f := range root.Files {
		ed.defsFiles = append(ed.defsFiles, rel(f))
	}
	styles, _ := fs.Glob(pkg.Files, uimap.ViewsDir+"/*.yaml")
	for _, name := range load.ManifestNames {
		if _, err := fs.Stat(pkg.Files, name); err == nil {
			styles = append(styles, name)
			break
		}
	}
	for _, f := range styles {
		data, err := readPackageFile(pkg, f)
		if err != nil {
			return editing{}, err
		}
		ed.files[f] = data
		ed.original[f] = data
	}
	for name, d := range root.Defs {
		if d.InverseOf == "" {
			ed.where[name] = rel(d.File)
		}
	}
	for pname, p := range w.Packages {
		if pname == w.Root {
			continue
		}
		for name := range p.Defs {
			ed.foreign[name] = pname
		}
	}
	return ed, nil
}

// applyOperation applies one operation to the files of a batch.
func applyOperation(ed *editing, op Operation) error {
	switch op.Op {
	case OpRename:
		return renameDefinition(ed, op.Name, op.NewName)
	case OpAddKind:
		text := op.Name + ":\n  is: Kind\n"
		if op.Extends != "" {
			text += "  extends: " + op.Extends + "\n"
		}
		text += "  definition: " + quoteScalar(op.Definition) + "\n"
		return addStatement(ed, op.Name, op.File, text, []string{op.Extends})
	case OpAddLink:
		file := op.File
		if file == "" {
			file = ed.where[op.From]
		}
		text := fmt.Sprintf("%s:\n  is: Link\n  from: %s\n  to: %s\n  reads: %s\n  definition: %s\n",
			op.Name, op.From, op.To, quoteScalar(op.Reads), quoteScalar(op.Definition))
		return addStatement(ed, op.Name, file, text, []string{op.From, op.To})
	case OpSetExtends:
		return editOwn(ed, op.Kind, []string{op.Extends}, func(m *yaml.Node) error {
			if op.Extends == "" {
				yamledit.RemoveKey(m, "extends")
				return nil
			}
			yamledit.SetKey(m, "extends", yamledit.MakeScalar(op.Extends))
			return nil
		})
	case OpSetLinkCount:
		return editOwn(ed, op.Kind, []string{op.Link}, func(m *yaml.Node) error {
			links := yamledit.FindKey(m, "links")
			if op.Count == "" {
				if links != nil {
					yamledit.RemoveKey(links, op.Link)
					if len(links.Content) == 0 {
						yamledit.RemoveKey(m, "links")
					}
				}
				return nil
			}
			if links == nil {
				links = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
				yamledit.SetKey(m, "links", links)
			}
			yamledit.SetKey(links, op.Link, yamledit.MakeScalar(op.Count))
			return nil
		})
	case OpSetField:
		return editOwn(ed, op.Kind, []string{op.Type}, func(m *yaml.Node) error {
			fields := yamledit.FindKey(m, "fields")
			if fields == nil {
				fields = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
				yamledit.SetKey(m, "fields", fields)
			}
			f := yamledit.FindKey(fields, op.Field)
			if f == nil || f.Kind != yaml.MappingNode {
				f = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
				yamledit.SetKey(fields, op.Field, f)
			}
			yamledit.SetKey(f, "type", yamledit.MakeScalar(op.Type))
			return nil
		})
	case OpRemoveField:
		return editOwn(ed, op.Kind, nil, func(m *yaml.Node) error {
			fields := yamledit.FindKey(m, "fields")
			if fields == nil || yamledit.FindKey(fields, op.Field) == nil {
				return BadEditError{Reason: fmt.Sprintf("%s has no field %s", op.Kind, op.Field)}
			}
			yamledit.RemoveKey(fields, op.Field)
			if len(fields.Content) == 0 {
				yamledit.RemoveKey(m, "fields")
			}
			return nil
		})
	case OpMove:
		return moveDefinition(ed, op.Name, op.File)
	case OpSetTags:
		return editOwn(ed, op.Name, nil, func(m *yaml.Node) error {
			if len(op.Tags) == 0 {
				yamledit.RemoveKey(m, "tags")
				return nil
			}
			yamledit.SetKey(m, "tags", yamledit.MakeFlowList(op.Tags))
			return nil
		})
	default:
		return BadEditError{Reason: fmt.Sprintf("%s is not an operation", op.Op)}
	}
}

// quoteScalar writes a string as a YAML value, quoted when it must be.
func quoteScalar(s string) string {
	out, err := yaml.Marshal(s)
	if err != nil {
		return `""`
	}
	return strings.TrimSuffix(string(out), "\n")
}

// fileOf returns the file of a definition of the root package, or a bad
// edit when the name is not one.
func fileOf(ed *editing, name string) (string, error) {
	if f, ok := ed.where[name]; ok {
		return f, nil
	}
	if _, ok := ed.foreign[name]; ok {
		return "", fmt.Errorf("%s: %w", name, ErrReadOnly)
	}
	return "", BadEditError{Reason: fmt.Sprintf("%s is not a definition of the package", name)}
}

// editOwn edits a definition of the root package through its node, and
// imports the names that the edit brings into its file.
func editOwn(ed *editing, name string, uses []string, edit func(m *yaml.Node) error) error {
	file, err := fileOf(ed, name)
	if err != nil {
		return err
	}
	next, err := yamledit.EditStatement(ed.files[file], name, edit)
	if err != nil {
		return err
	}
	ed.files[file] = next
	return importNames(ed, file, uses)
}

// addStatement adds a new definition to a file of defs/.
func addStatement(ed *editing, name, file, text string, uses []string) error {
	if name == "" || !isName(name) {
		return BadEditError{Reason: fmt.Sprintf("%q is not a name: letters and digits, starting with a letter", name)}
	}
	if _, ok := ed.where[name]; ok {
		return BadEditError{Reason: fmt.Sprintf("the package already defines %s", name)}
	}
	if !strings.HasPrefix(file, "defs/") || !strings.HasSuffix(file, ".of.yaml") {
		return BadEditError{Reason: fmt.Sprintf("%s is not a file of defs/: its name ends in .of.yaml", file)}
	}
	if _, ok := ed.files[file]; !ok {
		ed.defsFiles = append(ed.defsFiles, file)
		ed.newFolders = append(ed.newFolders, path.Dir(file))
	}
	next, err := yamledit.InsertStatement(ed.files[file], "", text)
	if err != nil {
		return err
	}
	ed.files[file] = next
	ed.where[name] = file
	return importNames(ed, file, uses)
}

// isName says whether a string can name a definition.
func isName(s string) bool {
	for i, r := range s {
		letter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		if !letter && (i == 0 || r < '0' || r > '9') {
			return false
		}
	}
	return s != ""
}

// importNames makes a file import each name that another file or a
// dependency defines.
func importNames(ed *editing, file string, names []string) error {
	for _, name := range names {
		if name == "" {
			continue
		}
		from := ""
		if f, ok := ed.where[name]; ok {
			if f == file {
				continue
			}
			rel, err := relativePath(path.Dir(file), f)
			if err != nil {
				return err
			}
			from = "file:" + rel
		} else if p, ok := ed.foreign[name]; ok {
			from = "pkg:" + p
		} else {
			return BadEditError{Reason: fmt.Sprintf("%s is not a definition that the package can use", name)}
		}
		next, err := yamledit.EnsureImport(ed.files[file], from, name)
		if err != nil {
			return err
		}
		ed.files[file] = next
	}
	return nil
}

// relativePath returns the path of a file from a folder, both in the
// package.
func relativePath(dir, file string) (string, error) {
	d := strings.Split(path.Clean(dir), "/")
	f := strings.Split(path.Clean(file), "/")
	i := 0
	for i < len(d) && i < len(f)-1 && d[i] == f[i] {
		i++
	}
	parts := make([]string, 0, len(d)-i+len(f)-i)
	for range d[i:] {
		parts = append(parts, "..")
	}
	parts = append(parts, f[i:]...)
	return strings.Join(parts, "/"), nil
}

// renameDefinition renames a definition of the root package wherever a
// file of the package names it: definitions, examples, tests, views and
// stylesheets.
func renameDefinition(ed *editing, from, to string) error {
	if _, err := fileOf(ed, from); err != nil {
		return err
	}
	if !isName(to) {
		return BadEditError{Reason: fmt.Sprintf("%q is not a name: letters and digits, starting with a letter", to)}
	}
	if _, ok := ed.where[to]; ok {
		return BadEditError{Reason: fmt.Sprintf("the package already defines %s", to)}
	}
	for _, file := range slices.Sorted(func(yield func(string) bool) {
		for f := range ed.files {
			if !yield(f) {
				return
			}
		}
	}) {
		next, _, err := yamledit.RenameNames(ed.files[file], from, to)
		if err != nil {
			continue
		}
		ed.files[file] = next
	}
	ed.where[to] = ed.where[from]
	delete(ed.where, from)
	return nil
}

// moveDefinition moves a definition to another file of defs/, and makes
// the imports of every file follow it.
func moveDefinition(ed *editing, name, to string) error {
	from, err := fileOf(ed, name)
	if err != nil {
		return err
	}
	if from == to {
		return nil
	}
	text, _, err := yamledit.ReadStatement(ed.files[from], name)
	if err != nil {
		return err
	}
	rest, err := yamledit.DeleteStatement(ed.files[from], name)
	if err != nil {
		return err
	}
	ed.files[from] = rest
	delete(ed.where, name)
	if err := addStatement(ed, name, to, text, nil); err != nil {
		return err
	}
	// The moved statement names what its old file imported or defined.
	if err := importNames(ed, to, listUsedNames(ed, text, name)); err != nil {
		return err
	}
	// The files that imported it from its old file import it from its new
	// one; the old file imports it if it still names it.
	for file, data := range ed.files {
		if !strings.HasSuffix(file, ".of.yaml") || file == to {
			continue
		}
		oldRel, err := relativePath(path.Dir(file), from)
		if err != nil {
			return err
		}
		imports := yamledit.ListImports(data)
		if !slices.Contains(imports["file:"+oldRel], name) {
			continue
		}
		next, err := yamledit.RemoveImport(data, "file:"+oldRel, name)
		if err != nil {
			return err
		}
		ed.files[file] = next
		if err := importNames(ed, file, []string{name}); err != nil {
			return err
		}
	}
	if names, _ := yamledit.ListNames(ed.files[from]); len(names) > 0 {
		var doc yaml.Node
		if yaml.Unmarshal(ed.files[from], &doc) == nil && isNameUsed(&doc, name) {
			return importNames(ed, from, []string{name})
		}
	}
	return nil
}

// listUsedNames returns the definitions that a statement names in its
// values, apart from itself.
func listUsedNames(ed *editing, text, self string) []string {
	var doc yaml.Node
	if yaml.Unmarshal([]byte(text), &doc) != nil {
		return nil
	}
	var out []string
	var walk func(n *yaml.Node, key string)
	walk = func(n *yaml.Node, key string) {
		switch n.Kind {
		case yaml.ScalarNode:
			_, own := ed.where[n.Value]
			_, dep := ed.foreign[n.Value]
			if (own || dep) && n.Value != self && !slices.Contains(out, n.Value) {
				out = append(out, n.Value)
			}
		case yaml.MappingNode:
			for i := 0; i+1 < len(n.Content); i += 2 {
				k := n.Content[i]
				if key == "links" {
					walk(k, "")
				}
				walk(n.Content[i+1], k.Value)
			}
		default:
			for _, c := range n.Content {
				walk(c, key)
			}
		}
	}
	if len(doc.Content) > 0 && len(doc.Content[0].Content) > 1 {
		walk(doc.Content[0].Content[1], "")
	}
	return out
}

// isNameUsed says whether a file names a definition in a value, outside its
// imports.
func isNameUsed(doc *yaml.Node, name string) bool {
	if len(doc.Content) == 0 {
		return false
	}
	top := doc.Content[0]
	var walk func(n *yaml.Node) bool
	walk = func(n *yaml.Node) bool {
		if n.Kind == yaml.ScalarNode && n.Value == name {
			return true
		}
		return slices.ContainsFunc(n.Content, walk)
	}
	for i := 0; i+1 < len(top.Content); i += 2 {
		if top.Content[i].Value != "import" && walk(top.Content[i+1]) {
			return true
		}
	}
	return false
}
