// SPDX-License-Identifier: Apache-2.0

// Package check finds the problems in definitions that loading alone does
// not catch: names, cycles, unions, links that cannot fit their kinds, values
// that break their own schema, variables and comparisons in constraints and
// derivatives, derivatives that can never settle, tags, exports, and docs
// that point at nothing. Each message ends with the specification rule it
// enforces.
package check

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/value"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/world"
	"go.yaml.in/yaml/v3"
)

var (
	upperCamel = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	lowerCamel = regexp.MustCompile(`^[a-z][A-Za-z0-9]*$`)
	linkName   = regexp.MustCompile(`^[a-z][a-z0-9]*([A-Z][a-z0-9]*)+$`)
	docLink    = regexp.MustCompile(`!?\[[^\]]*\]\(([^)\s]+)\)`)
)

// IsLowerCamel reports whether a name is lowerCamelCase, as constraint,
// derivative, test and question names must be.
func IsLowerCamel(s string) bool {
	return lowerCamel.MatchString(s)
}

// Examine checks every definition in the root package.
func Examine(files source.Files, w definitions.World) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	root := w.Root
	pkg := w.Packages[root]
	for _, k := range sortByPos(w.Kinds, func(k definitions.Kind) definitions.Pos { return k.Pos }) {
		if k.Q.Pkg == root {
			ds = append(ds, checkKind(w, k)...)
		}
	}
	for _, l := range sortByPos(w.Links, func(l definitions.Link) definitions.Pos { return l.Pos }) {
		if l.Q.Pkg == root {
			ds = append(ds, checkLink(w, l)...)
		}
	}
	for _, vt := range sortByPos(w.ValueTypes, func(v definitions.ValueType) definitions.Pos { return v.Pos }) {
		if vt.Q.Pkg != root {
			continue
		}
		if !upperCamel.MatchString(vt.Q.Name) {
			ds = append(ds, diag.Make(vt.Pos, "FL7", "value type %s must be UpperCamelCase", vt.Q.Name))
		}
		ds = append(ds, checkSchema(w, vt.Schema, vt.Q.Name)...)
		ds = append(ds, checkExampleValues(w, vt)...)
	}
	for _, q := range w.Order {
		if q.Pkg == root {
			ds = append(ds, ExamineStatement(w, w.Statements[q], nil)...)
		}
	}
	for _, a := range sortByPos(w.Actions, func(a definitions.Action) definitions.Pos { return a.Pos }) {
		if a.Q.Pkg == root {
			ds = append(ds, checkAction(w, a)...)
		}
	}
	for _, a := range sortByPos(w.Actors, func(a definitions.Actor) definitions.Pos { return a.Pos }) {
		if a.Q.Pkg == root {
			ds = append(ds, checkActor(w, a)...)
		}
	}
	ds = append(ds, checkFieldWriters(w)...)
	_, sds := engine.Stratify(w)
	ds = append(ds, sds...)
	ds = append(ds, checkTags(w)...)
	ds = append(ds, checkExports(w, pkg)...)
	for _, doc := range pkg.Docs {
		ds = append(ds, checkDoc(files, doc)...)
	}
	if pkg.Readme != "" {
		ds = append(ds, checkDoc(files, pkg.Readme)...)
	}
	return diag.Sort(ds)
}

// listDocTargets lists the files that a doc's links and embeds point at.
func listDocTargets(files source.Files, path string) []string {
	data, err := files.ReadFile(path)
	if err != nil {
		return nil
	}
	var out []string
	for _, m := range docLink.FindAllStringSubmatch(string(data), -1) {
		file, _, _ := strings.Cut(m[1], "#")
		if file == "" || strings.Contains(file, "://") || strings.HasPrefix(file, "mailto:") {
			continue
		}
		out = append(out, source.ResolveBeside(path, file))
	}
	return out
}

func sortByPos[V any](m map[definitions.QName]V, pos func(V) definitions.Pos) []V {
	out := make([]V, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	slices.SortFunc(out, func(a, b V) int {
		pa, pb := pos(a), pos(b)
		return cmp.Or(cmp.Compare(pa.File, pb.File), cmp.Compare(pa.Line, pb.Line))
	})
	return out
}

func checkKind(w definitions.World, k definitions.Kind) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	add := func(rule, format string, args ...any) { ds = append(ds, diag.Make(k.Pos, rule, format, args...)) }
	if !upperCamel.MatchString(k.Q.Name) {
		add("FL7", "kind %s must be UpperCamelCase", k.Q.Name)
	}
	if k.Extends != nil {
		switch {
		case slices.Contains(world.ListAncestors(w, *k.Extends), k.Q):
			add("KD2", "%s extends itself through %s", k.Q.Name, k.Extends.Name)
		case world.IsUnion(w, *k.Extends):
			add("KD9", "%s extends %s, which is a union; no kind extends a union", k.Q.Name, k.Extends.Name)
		}
		if k.Extends.Pkg != k.Q.Pkg && k.Extends.Pkg != lang.BuiltinPkg && !hasOpenPoint(w, k.Extends.Pkg, func(p definitions.OpenPoint) bool { return p.Extend == k.Extends.Name }) {
			add("PK12", "%s extends %s, which package %s does not open with openFor: extend", k.Q.Name, k.Extends.Name, k.Extends.Pkg)
		}
	}
	if len(k.OneOf) > 0 {
		if len(k.OneOf) < 2 {
			add("KD7", "oneOf of %s lists one kind; a union lists two or more", k.Q.Name)
		}
		for _, a := range k.OneOf {
			for _, b := range k.OneOf {
				if a != b && slices.Contains(world.ListAncestors(w, a), b) {
					add("KD7", "%s lists %s and %s, but %s extends %s, so a thing would be two listed kinds", k.Q.Name, a.Name, b.Name, a.Name, b.Name)
				}
			}
		}
		if len(k.Fields) > 0 {
			add("KD8", "%s is a union, so it has no fields; its listed kinds keep their own", k.Q.Name)
		}
		if k.Extends != nil {
			add("KD12", "%s is a union, so it extends no kind", k.Q.Name)
		}
		if k.ID != nil {
			ds = append(ds, diag.Make(k.ID.Pos, "KD22", "%s is a union, so it has no id; its listed kinds keep their own", k.Q.Name))
		}
	}
	var inherited []definitions.Field
	if k.Extends != nil {
		inherited = world.ListFields(w, *k.Extends)
	}
	for _, f := range k.Fields {
		if slices.ContainsFunc(inherited, func(i definitions.Field) bool { return i.Name == f.Name }) {
			ds = append(ds, diag.Make(f.Pos, "KD13", "%s declares %s, which it already has from a kind it extends; put a stricter rule in a constraint", k.Q.Name, f.Name))
		}
		ds = append(ds, checkSchema(w, f.Schema, k.Q.Name+"."+f.Name)...)
	}
	ds = append(ds, checkLinkCounts(w, k)...)
	if k.ID != nil && len(k.OneOf) == 0 {
		ds = append(ds, checkIDForm(w, k)...)
	}
	return ds
}

// checkLinkCounts reports a count on a link that does not start at the kind
// (KD15) or at each kind a union lists (KD19), a link the kind counts twice
// (KD15), and a count that allows a
// number that a broader kind's count of the same link does not (KD18).
func checkLinkCounts(w definitions.World, k definitions.Kind) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	for i, c := range k.Links {
		if world.TouchesActor(w, c.Link) {
			ds = append(ds, diag.Make(c.Pos, "AT4", "%s counts %s, which starts or ends at an actor, and no fact links to an actor", k.Q.Name, c.Name))
			continue
		}
		start, _ := world.FindLinkEnds(w, c.Link, c.Inverted)
		// A union counts a link for each of its listed kinds (KD19).
		starts, rule := []definitions.QName{k.Q}, "KD15"
		if len(k.OneOf) > 0 {
			starts, rule = k.OneOf, "KD19"
		}
		for _, s := range starts {
			if s != start && !world.IsA(w, s, start) {
				end := "starts"
				if c.Inverted {
					end = "ends"
				}
				ds = append(ds, diag.Make(c.Pos, rule, "%s counts %s, which %s at %s, and %s is not a %s", k.Q.Name, c.Name, end, start.Name, s.Name, start.Name))
			}
		}
		if slices.ContainsFunc(k.Links[:i], func(o definitions.LinkCount) bool { return o.Link == c.Link && o.Inverted == c.Inverted }) {
			ds = append(ds, diag.Make(c.Pos, "KD15", "%s counts %s twice", k.Q.Name, c.Name))
		}
		for _, s := range world.ListSupers(w, k.Q) {
			if s == k.Q {
				continue
			}
			for _, o := range w.Kinds[s].Links {
				if o.Link != c.Link || o.Inverted != c.Inverted {
					continue
				}
				fewest, most := lang.CountRange(c)
				oFewest, oMost := lang.CountRange(o)
				if fewest < oFewest || (oMost >= 0 && (most < 0 || most > oMost)) {
					ds = append(ds, diag.Make(c.Pos, "KD18", "%s has %s of %s, but %s has %s; a narrower kind only makes a count stricter", k.Q.Name, lang.CountText(c), c.Name, s.Name, lang.CountText(o)))
				}
			}
		}
	}
	return ds
}

// hasOpenPoint reports whether a package opens an extension point.
func hasOpenPoint(w definitions.World, pkg string, match func(definitions.OpenPoint) bool) bool {
	return slices.ContainsFunc(w.Packages[pkg].Manifest.OpenFor, match)
}

func checkLink(w definitions.World, l definitions.Link) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	add := func(rule, format string, args ...any) { ds = append(ds, diag.Make(l.Pos, rule, format, args...)) }
	if !linkName.MatchString(l.Q.Name) {
		add("LK1", "link %s needs two or more words in lowerCamelCase, such as usesRecipe", l.Q.Name)
	}
	if l.Inverse != "" && !linkName.MatchString(l.Inverse) {
		add("LK1", "inverse %s needs two or more words in lowerCamelCase", l.Inverse)
	}
	if l.Under != nil {
		if *l.Under == l.Q || slices.Contains(world.ListSuperLinks(w, *l.Under), l.Q) {
			add("LK4", "%s is under itself through %s", l.Q.Name, l.Under.Name)
		} else if super, ok := w.Links[*l.Under]; ok {
			if !world.IsA(w, l.From, super.From) || !world.IsA(w, l.To, super.To) {
				add("LK4", "%s joins %s to %s, which does not fit under %s, which joins %s to %s", l.Q.Name, l.From.Name, l.To.Name, super.Q.Name, super.From.Name, super.To.Name)
			}
		}
		if l.Under.Pkg != l.Q.Pkg && !hasOpenPoint(w, l.Under.Pkg, func(p definitions.OpenPoint) bool { return p.Under == l.Under.Name }) {
			add("PK12", "%s is under %s, which package %s does not open with openFor: under", l.Q.Name, l.Under.Name, l.Under.Pkg)
		}
	}
	if l.Chains && !world.IsA(w, l.To, l.From) {
		add("LK5", "%s chains, so its to must be its from or a kind that extends it; it joins %s to %s", l.Q.Name, l.From.Name, l.To.Name)
	}
	return ds
}

func checkSchema(w definitions.World, s definitions.Schema, owner string) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	full := world.ResolveSchema(w, s)
	base := definitions.Schema{Type: full.Type, Ref: s.Ref, HasRef: s.HasRef}
	for _, e := range s.Enum {
		for _, msg := range value.Validate(w, base, e) {
			ds = append(ds, diag.Make(s.Pos, "FD5", "%s: enum value %s", owner, msg))
		}
	}
	for _, kv := range []struct {
		name string
		v    *definitions.Value
	}{{"default", s.Default}, {"const", s.Const}} {
		if kv.v == nil {
			continue
		}
		for _, msg := range value.Validate(w, s, *kv.v) {
			ds = append(ds, diag.Make(s.Pos, "FD5", "%s: %s %s", owner, kv.name, msg))
		}
	}
	if s.HasRef {
		ds = append(ds, checkNarrowing(w, s, owner)...)
		if vt, ok := w.ValueTypes[s.Ref]; ok && len(vt.Schema.OneOf) > 0 {
			for _, k := range s.Keywords {
				if !slices.Contains([]string{"type", "optional", "default"}, k) {
					ds = append(ds, diag.Make(s.Pos, "VT6", "%s names %s, which has oneOf, so it adds only optional or default, not %s", owner, vt.Q.Name, k))
				}
			}
		}
	}
	if s.Items != nil {
		ds = append(ds, checkSchema(w, *s.Items, owner+" items")...)
	}
	for _, p := range s.Properties {
		ds = append(ds, checkSchema(w, p.Schema, owner+"."+p.Name)...)
	}
	for _, c := range s.OneOf {
		ds = append(ds, checkSchema(w, c, owner+" choice")...)
	}
	return ds
}

// checkExampleValues reports an example that the value type does not allow,
// and a notExample that it allows.
func checkExampleValues(w definitions.World, vt definitions.ValueType) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	for _, e := range vt.Examples {
		for _, msg := range value.Validate(w, vt.Schema, e.Value) {
			ds = append(ds, diag.Make(e.Pos, "VT7", "%s does not allow its example: %s", vt.Q.Name, msg))
		}
	}
	isText := world.ResolveSchema(w, vt.Schema).Type == "string"
	for _, e := range vt.NotExamples {
		switch {
		case isText && e.Value.Kind != definitions.ValueString:
			// The value type refuses it only because it is not text, which
			// tells nothing about the rest of the schema.
			ds = append(ds, diag.Make(e.Pos, "VT8", "%s is text, but its notExample %s is not; write the notExample in quotes", vt.Q.Name, e.Value.String()))
		case len(value.Validate(w, vt.Schema, e.Value)) == 0:
			ds = append(ds, diag.Make(e.Pos, "VT8", "%s allows its notExample %s", vt.Q.Name, e.Value.String()))
		}
	}
	return ds
}

// checkNarrowing reports a field that widens the value type it names.
func checkNarrowing(w definitions.World, s definitions.Schema, owner string) []definitions.Diagnostic {
	vt, ok := w.ValueTypes[s.Ref]
	if !ok {
		return nil
	}
	base := world.ResolveSchema(w, vt.Schema)
	var ds []definitions.Diagnostic
	widen := func(what string) {
		ds = append(ds, diag.Make(s.Pos, "VT3", "%s widens the %s of %s; a field may only narrow a value type", owner, what, vt.Q.Name))
	}
	if s.MinLength != nil && base.MinLength != nil && *s.MinLength < *base.MinLength {
		widen("minLength")
	}
	if s.MaxLength != nil && base.MaxLength != nil && *s.MaxLength > *base.MaxLength {
		widen("maxLength")
	}
	if s.Minimum != nil && base.Minimum != nil && s.Minimum.Cmp(base.Minimum) < 0 {
		widen("minimum")
	}
	if s.Maximum != nil && base.Maximum != nil && s.Maximum.Cmp(base.Maximum) > 0 {
		widen("maximum")
	}
	if s.Format != "" && base.Format != "" && s.Format != base.Format {
		widen("format")
	}
	return ds
}

func checkExports(w definitions.World, pkg definitions.LoadedPackage) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	ex := pkg.Manifest.Exports
	for _, list := range []struct {
		sort  definitions.Sort
		names []string
	}{{definitions.SortKind, ex.Kinds}, {definitions.SortLink, ex.Links}, {definitions.SortValueType, ex.ValueTypes}, {definitions.SortActor, ex.Actors}} {
		for _, n := range list.names {
			d, ok := pkg.Defs[n]
			switch {
			case !ok && isSectionName(pkg, n):
				ds = append(ds, diag.Make(pkg.Manifest.Pos, "DC6", "exports %s, a section of a doc; a doc is internal to its package", n))
			case !ok:
				ds = append(ds, diag.Make(pkg.Manifest.Pos, "PK11", "exports %s, which the package does not define", n))
			case d.Sort == definitions.SortAction:
				ds = append(ds, diag.Make(pkg.Manifest.Pos, "AC8", "exports %s, an action; an action is internal to its package", n))
			case d.InverseOf != "":
				ds = append(ds, diag.Make(pkg.Manifest.Pos, "PK11", "exports %s, an inverse name; export its link %s, which exports both", n, d.InverseOf))
			case d.Sort != list.sort:
				ds = append(ds, diag.Make(pkg.Manifest.Pos, "PK11", "exports %s as a %s, but it is a %s", n, list.sort, d.Sort))
			}
		}
	}
	for _, p := range pkg.Manifest.OpenFor {
		switch {
		case p.Extend != "":
			d, ok := pkg.Defs[p.Extend]
			switch {
			case !ok || d.Sort != definitions.SortKind:
				ds = append(ds, diag.Make(p.Pos, "PK13", "openFor: extend names %s, which is not a kind of the package", p.Extend))
			case world.IsUnion(w, definitions.QName{Pkg: pkg.Name, Name: p.Extend}):
				ds = append(ds, diag.Make(p.Pos, "PK13", "openFor: extend names %s, which is a union; no kind extends a union", p.Extend))
			}
		default:
			d, ok := pkg.Defs[p.Under]
			if !ok || d.Sort != definitions.SortLink || d.InverseOf != "" {
				ds = append(ds, diag.Make(p.Pos, "PK13", "openFor: under names %s, which is not a link of the package", p.Under))
			}
		}
	}
	return ds
}

// checkDoc reports links and embeds in a doc that point at a missing file,
// at a name the target file does not define, or at a heading the target doc
// does not have.
func checkDoc(files source.Files, path string) []definitions.Diagnostic {
	data, err := files.ReadFile(path)
	if err != nil {
		return []definitions.Diagnostic{diag.Make(definitions.Pos{File: path}, "", "cannot read: %v", err)}
	}
	var ds []definitions.Diagnostic
	inFence := false
	for i, line := range strings.Split(string(data), "\n") {
		if source.IsFence(line) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		for _, m := range docLink.FindAllStringSubmatchIndex(line, -1) {
			target := line[m[2]:m[3]]
			if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			pos := definitions.Pos{File: path, Line: i + 1, Column: m[2] + 1}
			file, name, hasName := strings.Cut(target, "#")
			if file == "" {
				if hasName && !slices.Contains(source.HeadingIDs(string(data)), name) {
					ds = append(ds, diag.Make(pos, "DC8", "this doc has no heading with the id %s", name))
				}
				continue
			}
			full := source.ResolveBeside(path, file)
			if !files.Exists(full) {
				ds = append(ds, diag.Make(pos, "DC2", "%s does not exist", file))
				continue
			}
			if !hasName {
				continue
			}
			if strings.HasSuffix(file, ".md") {
				if !hasHeading(files, full, name) {
					ds = append(ds, diag.Make(pos, "DC8", "%s has no heading with the id %s", file, name))
				}
				continue
			}
			if _, ok := source.DetectForm(file); !ok || name == "" {
				continue
			}
			if !hasNameDefined(files, full, name) {
				ds = append(ds, diag.Make(pos, "DC2", "%s has no statement %s", file, name))
			}
		}
	}
	return ds
}

// hasHeading reports whether the Markdown file at path has a heading with
// the id (DC7).
func hasHeading(files source.Files, path, id string) bool {
	data, err := files.ReadFile(path)
	if err != nil {
		return false
	}
	return slices.Contains(source.HeadingIDs(string(data)), id)
}

func hasNameDefined(files source.Files, path, name string) bool {
	data, err := files.ReadFile(path)
	if err != nil {
		return false
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil || len(doc.Content) == 0 {
		return false
	}
	root := doc.Content[0]
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == name && name != "import" {
			return true
		}
	}
	return false
}

// ExamineStatement checks a rule or a test's pattern. expect lists the
// variables that a pattern's rows supply; these count as uses.
func ExamineStatement(w definitions.World, st definitions.Statement, expect []string) []definitions.Diagnostic {
	return examineStatement(w, st, expect)
}

// isSectionName reports whether a section of a doc of the package has the
// name (DC9).
func isSectionName(pkg definitions.LoadedPackage, name string) bool {
	for _, sections := range pkg.Sections {
		if _, ok := sections[name]; ok {
			return true
		}
	}
	return false
}
