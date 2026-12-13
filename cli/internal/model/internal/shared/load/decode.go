// SPDX-License-Identifier: Apache-2.0

package load

import (
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"go.yaml.in/yaml/v3"
)

var varPattern = regexp.MustCompile(`\$[a-z][A-Za-z0-9]*`)

func decodeDefinition(files source.Files, w *definitions.World, pkg definitions.LoadedPackage, path string, e source.Entry, scope map[string]lang.Ref) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	m, ok := source.ReadMap(path, e.Node, &ds)
	if !ok {
		return ds
	}
	q := definitions.QName{Pkg: pkg.Name, Name: e.Name}
	switch definitions.Sort(e.Is) {
	case definitions.SortKind:
		w.Kinds[q] = decodeKind(q, path, m, scope, &ds)
	case definitions.SortLink:
		w.Links[q] = decodeLink(q, path, m, scope, &ds)
	case definitions.SortValueType:
		w.ValueTypes[q] = decodeValueType(q, path, m, scope, &ds)
	case definitions.SortDoc:
		w.Docs[q] = decodeDoc(files, q, pkg, path, m, &ds)
	case definitions.SortAction:
		w.Actions[q] = decodeAction(q, path, m, scope, &ds)
	case definitions.SortActor:
		w.Actors[q] = decodeActor(q, path, m, scope, &ds)
	case definitions.SortRule:
		t, ok := ReadRuleType(path, m, e.Name, &ds)
		if !ok {
			return ds
		}
		w.Statements[q] = DecodeStatement(q, t, path, m, scope, &ds)
		w.Order = append(w.Order, q)
	default:
		// Reported when the package's files were collected.
	}
	return ds
}

// decodeDoc reads a Doc: the path of a Markdown file in its package's docs/
// folder, relative to the file that defines the Doc.
func decodeDoc(files source.Files, q definitions.QName, pkg definitions.LoadedPackage, path string, m source.Map, ds *[]definitions.Diagnostic) definitions.Doc {
	reportUnknownKeys(m, []string{"is", "path"}, "FL2", ds)
	d := definitions.Doc{Q: q, Pos: m.Pos}
	p, ok := findPair(m, "path")
	if !ok {
		*ds = append(*ds, diag.Make(m.Pos, "DC3", "doc %s needs path:", q.Name))
		return d
	}
	text, ok := source.ReadScalar(path, p.Value, ds)
	if !ok {
		return d
	}
	rel, found := strings.CutPrefix(text, "file:")
	if !found {
		*ds = append(*ds, diag.Make(p.Pos, "DC3", "path of %s starts with file:", q.Name))
		return d
	}
	full := source.ResolveBeside(path, rel)
	switch {
	case !source.IsWithin(pkg.Dir+"/docs", full):
		*ds = append(*ds, diag.Make(p.Pos, "DC3", "%s is not in the docs/ folder of the package", rel))
	case !strings.HasSuffix(full, ".md"):
		*ds = append(*ds, diag.Make(p.Pos, "DC3", "%s is not a Markdown file (.md)", rel))
	default:
		if !files.Exists(full) {
			*ds = append(*ds, diag.Make(p.Pos, "DC3", "%s does not exist", rel))
		} else {
			d.Path = full
		}
	}
	return d
}

// reportUnknownKeys reports every key that is not in the allowed list, naming
// the rule.
func reportUnknownKeys(m source.Map, allowed []string, rule string, ds *[]definitions.Diagnostic) {
	for _, p := range m.Pairs {
		if !slices.Contains(allowed, p.Key) {
			*ds = append(*ds, diag.Make(p.Pos, rule, "%s is not allowed here; allowed: %v", p.Key, allowed))
		}
	}
}

func decodeKind(q definitions.QName, path string, m source.Map, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) definitions.Kind {
	reportUnknownKeys(m, []string{"is", "definition", "extends", "oneOf", "noFactsOfItsOwn", "examples", "notExamples", "fields", "links", "id", "tags", "docs"}, "FL2", ds)
	k := definitions.Kind{Q: q, Pos: m.Pos}
	k.Definition = readRequiredText(path, m, "definition", q.Name, "KD1", ds)
	if n, ok := source.Get(m, "extends"); ok {
		if name, ok := source.ReadScalar(path, n, ds); ok {
			if ref, ok := Resolve(scope, name, definitions.SortKind, source.Locate(path, n), "KD2", ds); ok {
				k.Extends = &ref.Q
			}
		}
	}
	if n, ok := source.Get(m, "oneOf"); ok {
		names, _ := source.ReadStrings(path, n, ds)
		for _, name := range names {
			if ref, ok := Resolve(scope, name, definitions.SortKind, source.Locate(path, n), "KD7", ds); ok {
				k.OneOf = append(k.OneOf, ref.Q)
			}
		}
	}
	if n, ok := source.Get(m, "noFactsOfItsOwn"); ok {
		pos := source.Locate(path, n)
		switch {
		case n.Kind != yaml.ScalarNode || n.ShortTag() != "!!bool":
			*ds = append(*ds, diag.Make(pos, "KD24", "noFactsOfItsOwn of %s must be true or false", q.Name))
		case len(k.OneOf) > 0:
			*ds = append(*ds, diag.Make(pos, "KD26", "%s is a union, so it has no noFactsOfItsOwn; a union has no facts of its own", q.Name))
		default:
			k.NoFactsOfItsOwn = n.Value == "true"
		}
	}
	k.Examples = readOptionalStrings(path, m, "examples", ds)
	k.NotExamples = readOptionalStrings(path, m, "notExamples", ds)
	if n, ok := source.Get(m, "fields"); ok {
		k.Fields = decodeFields(path, n, scope, ds)
	}
	if n, ok := source.Get(m, "links"); ok {
		k.Links = decodeLinkCounts(path, n, scope, "KD15", "KD16", ds)
	}
	if n, ok := source.Get(m, "id"); ok {
		if text, ok := source.ReadScalar(path, n, ds); ok {
			form := parseIDForm(source.Locate(path, n), text, ds)
			k.ID = &form
		}
	}
	k.Tags = decodeTags(path, m, ds)
	k.Docs = decodeDocs(path, m, q, "a kind", "KD14", scope, ds)
	return k
}

// decodeDocs reads a kind's or an action's docs, which must be Docs of its
// own package.
func decodeDocs(path string, m source.Map, q definitions.QName, what, rule string, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) []definitions.QName {
	n, ok := source.Get(m, "docs")
	if !ok {
		return nil
	}
	var out []definitions.QName
	names, _ := source.ReadStrings(path, n, ds)
	for _, name := range names {
		ref, ok := Resolve(scope, name, definitions.SortDoc, source.Locate(path, n), rule, ds)
		switch {
		case !ok:
		case ref.Q.Pkg != q.Pkg:
			*ds = append(*ds, diag.Make(source.Locate(path, n), rule, "%s is a doc of package %s; %s lists the docs of its own package", name, ref.Q.Pkg, what))
		default:
			out = append(out, ref.Q)
		}
	}
	return out
}

// parseIDForm splits a kind's id into fixed text and parts in braces (KD20).
// The checker decides whether each part names a field or a link.
func parseIDForm(pos definitions.Pos, text string, ds *[]definitions.Diagnostic) definitions.IDForm {
	form := definitions.IDForm{Pos: pos, Text: text}
	rest := text
	for rest != "" {
		open := strings.IndexAny(rest, "{}")
		if open < 0 {
			form.Segments = append(form.Segments, definitions.IDSegment{Text: rest})
			break
		}
		if rest[open] == '}' {
			*ds = append(*ds, diag.Make(pos, "KD20", "id %q has a } with no { before it", text))
			return definitions.IDForm{Pos: pos, Text: text}
		}
		if open > 0 {
			form.Segments = append(form.Segments, definitions.IDSegment{Text: rest[:open]})
		}
		end := strings.IndexAny(rest[open+1:], "{}")
		if end < 0 || rest[open+1+end] != '}' {
			*ds = append(*ds, diag.Make(pos, "KD20", "id %q has a { with no } after it", text))
			return definitions.IDForm{Pos: pos, Text: text}
		}
		part := rest[open+1 : open+1+end]
		if part == "" {
			*ds = append(*ds, diag.Make(pos, "KD20", "id %q has an empty part {}", text))
			return definitions.IDForm{Pos: pos, Text: text}
		}
		form.Segments = append(form.Segments, definitions.IDSegment{Part: part})
		rest = rest[open+1+end+1:]
	}
	if !slices.ContainsFunc(form.Segments, func(s definitions.IDSegment) bool { return s.Part != "" }) {
		*ds = append(*ds, diag.Make(pos, "KD20", "id %q has no part in braces; an id names one field or link or more", text))
	}
	return form
}

// decodeActor reads an actor: only its links, which it must have (AT2).
func decodeActor(q definitions.QName, path string, m source.Map, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) definitions.Actor {
	reportUnknownKeys(m, []string{"is", "links"}, "FL2", ds)
	a := definitions.Actor{Q: q, Pos: m.Pos}
	n, ok := source.Get(m, "links")
	if !ok {
		*ds = append(*ds, diag.Make(m.Pos, "AT2", "actor %s needs links:, with one count or more", q.Name))
		return a
	}
	if lm, ok := source.ReadMap(path, n, ds); ok && len(lm.Pairs) == 0 {
		*ds = append(*ds, diag.Make(m.Pos, "AT2", "actor %s needs links:, with one count or more", q.Name))
		return a
	}
	a.Links = decodeLinkCounts(path, n, scope, "AT2", "AT2", ds)
	return a
}

// decodeAction reads an action: what it works on, what it takes, and which
// actors can do it. The checker decides whether each name in takes fits the
// target.
func decodeAction(q definitions.QName, path string, m source.Map, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) definitions.Action {
	reportUnknownKeys(m, []string{"is", "definition", "target", "takes", "actors", "examples", "notExamples", "tags", "docs"}, "FL2", ds)
	a := definitions.Action{Q: q, Pos: m.Pos}
	a.Definition = readRequiredText(path, m, "definition", q.Name, "AC1", ds)
	if n, ok := source.Get(m, "target"); !ok {
		*ds = append(*ds, diag.Make(m.Pos, "AC2", "action %s needs target: the kind that it works on", q.Name))
	} else if name, ok := source.ReadScalar(path, n, ds); ok {
		if ref, ok := Resolve(scope, name, definitions.SortKind, source.Locate(path, n), "AC2", ds); ok {
			a.Target = ref.Q
		}
	}
	if n, ok := source.Get(m, "takes"); ok {
		if items, ok := readSequence(path, n, ds); ok {
			for _, item := range items {
				if name, ok := source.ReadScalar(path, item, ds); ok {
					a.Takes = append(a.Takes, definitions.ActionTake{Pos: source.Locate(path, item), Name: name})
				}
			}
		}
	}
	if n, ok := source.Get(m, "actors"); ok {
		a.HasActors = true
		if items, ok := readSequence(path, n, ds); ok {
			for _, item := range items {
				name, ok := source.ReadScalar(path, item, ds)
				if !ok {
					continue
				}
				pos := source.Locate(path, item)
				ref, ok := Resolve(scope, name, "", pos, "AC5", ds)
				switch {
				case !ok:
				case ref.Sort != definitions.SortActor:
					*ds = append(*ds, diag.Make(pos, "AC5", "%s is %s, not an actor; actors lists actors only", name, describeSort(ref.Sort)))
				default:
					a.Actors = append(a.Actors, definitions.ActionActor{Pos: pos, Actor: ref.Q})
				}
			}
		}
	}
	a.Examples = readOptionalStrings(path, m, "examples", ds)
	a.NotExamples = readOptionalStrings(path, m, "notExamples", ds)
	a.Tags = decodeTags(path, m, ds)
	a.Docs = decodeDocs(path, m, q, "an action", "AC9", scope, ds)
	return a
}

func decodeLink(q definitions.QName, path string, m source.Map, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) definitions.Link {
	reportUnknownKeys(m, []string{"is", "from", "to", "reads", "definition", "under", "inverse", "chains", "tags"}, "FL2", ds)
	l := definitions.Link{Q: q, Pos: m.Pos}
	l.From = readKindRef(path, m, "from", q.Name, scope, ds)
	l.To = readKindRef(path, m, "to", q.Name, scope, ds)
	l.Reads = readRequiredText(path, m, "reads", q.Name, "LK2", ds)
	if p, ok := findPair(m, "reads"); ok && l.Reads != "" && (!strings.Contains(l.Reads, "{from}") || !strings.Contains(l.Reads, "{to}")) {
		*ds = append(*ds, diag.Make(p.Pos, "LK2", "the reads of %s must use both {from} and {to}", q.Name))
	}
	l.Definition = readRequiredText(path, m, "definition", q.Name, "LK2", ds)
	if n, ok := source.Get(m, "under"); ok {
		if name, ok := source.ReadScalar(path, n, ds); ok {
			if ref, ok := Resolve(scope, name, definitions.SortLink, source.Locate(path, n), "LK4", ds); ok {
				if ref.Inverted {
					*ds = append(*ds, diag.Make(source.Locate(path, n), "LK4", "%s is an inverse name; under: names a declared link", name))
				}
				l.Under = &ref.Q
			}
		}
	}
	l.Inverse, _ = source.GetScalar(m, "inverse", ds)
	if n, ok := source.Get(m, "chains"); ok {
		l.Chains, _ = source.ReadBool(path, n, ds)
	}
	l.Tags = decodeTags(path, m, ds)
	return l
}

func readKindRef(path string, m source.Map, key, owner string, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) definitions.QName {
	n, ok := source.Get(m, key)
	if !ok {
		*ds = append(*ds, diag.Make(m.Pos, "LK3", "%s needs %s:", owner, key))
		return definitions.QName{}
	}
	name, ok := source.ReadScalar(path, n, ds)
	if !ok {
		return definitions.QName{}
	}
	pos := source.Locate(path, n)
	ref, ok := Resolve(scope, name, "", pos, "LK3", ds)
	if !ok {
		return definitions.QName{}
	}
	if ref.Sort != definitions.SortKind && ref.Sort != definitions.SortActor {
		*ds = append(*ds, diag.Make(pos, "LK3", "%s is %s, not a kind or an actor", name, describeSort(ref.Sort)))
		return definitions.QName{}
	}
	return ref.Q
}

// describeSort names a sort of statement with its article: a Kind, an Actor.
func describeSort(s definitions.Sort) string {
	if strings.ContainsRune("AEIOU", rune(s[0])) {
		return "an " + string(s)
	}
	return "a " + string(s)
}

func decodeValueType(q definitions.QName, path string, m source.Map, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) definitions.ValueType {
	if slices.Contains(BuiltinTypes, q.Name) {
		*ds = append(*ds, diag.Make(m.Pos, "VT2", "%s is a built-in type and cannot name a value type", q.Name))
	}
	vt := definitions.ValueType{Q: q, Pos: m.Pos}
	vt.Definition = readRequiredText(path, m, "definition", q.Name, "VT1", ds)
	vt.Schema = decodeSchema(path, m, scope, []string{"is", "definition", "tags"}, ds)
	vt.Tags = decodeTags(path, m, ds)
	return vt
}

// countPattern matches a link count: exactly N, at least N, at most N, or
// none, where N is 1 or more.
var countPattern = regexp.MustCompile(`^(?:(exactly|at least|at most) ([1-9][0-9]*)|none)$`)

// decodeLinkCounts reads the links of a kind or an actor: for each link or
// inverse name, how many of that link each thing of the kind, or the actor,
// has. nameRule and countRule are the rules for a name that is not a link
// and for a count that is not well formed.
func decodeLinkCounts(path string, n *yaml.Node, scope map[string]lang.Ref, nameRule, countRule string, ds *[]definitions.Diagnostic) []definitions.LinkCount {
	m, ok := source.ReadMap(path, n, ds)
	if !ok {
		return nil
	}
	var out []definitions.LinkCount
	for _, p := range m.Pairs {
		ref, ok := Resolve(scope, p.Key, definitions.SortLink, p.Pos, nameRule, ds)
		if !ok {
			continue
		}
		text, ok := source.ReadScalar(path, p.Value, ds)
		if !ok {
			continue
		}
		sub := countPattern.FindStringSubmatch(text)
		if sub == nil {
			*ds = append(*ds, diag.Make(source.Locate(path, p.Value), countRule, "the count of %s is %q; a count is exactly N, at least N, at most N or none, where N is 1 or more", p.Key, text))
			continue
		}
		c := definitions.LinkCount{Pos: p.Pos, Name: p.Key, Link: ref.Q, Inverted: ref.Inverted, Word: definitions.CountNone}
		if sub[1] != "" {
			c.Word = definitions.CountWord(sub[1])
			c.N, _ = strconv.Atoi(sub[2])
		}
		out = append(out, c)
	}
	return out
}

// decodeTags reads a definition's tags. Whether the manifest declares them is
// checked separately.
func decodeTags(path string, m source.Map, ds *[]definitions.Diagnostic) []definitions.Tag {
	n, ok := source.Get(m, "tags")
	if !ok {
		return nil
	}
	if n.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.Make(source.Locate(path, n), "TG3", "tags is a list of tag names"))
		return nil
	}
	var out []definitions.Tag
	for _, item := range n.Content {
		name, ok := source.ReadScalar(path, item, ds)
		if !ok {
			continue
		}
		if slices.ContainsFunc(out, func(t definitions.Tag) bool { return t.Name == name }) {
			*ds = append(*ds, diag.Make(source.Locate(path, item), "TG4", "the tag %s is listed twice", name))
			continue
		}
		out = append(out, definitions.Tag{Name: name, Pos: source.Locate(path, item)})
	}
	return out
}

func decodeFields(path string, n *yaml.Node, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) []definitions.Field {
	fm, ok := source.ReadMap(path, n, ds)
	if !ok {
		return nil
	}
	var out []definitions.Field
	for _, p := range fm.Pairs {
		sm, ok := source.ReadMap(path, p.Value, ds)
		if !ok {
			continue
		}
		f := definitions.Field{Name: p.Key, Pos: p.Pos}
		if on, ok := source.Get(sm, "optional"); ok {
			f.Optional, _ = source.ReadBool(path, on, ds)
		}
		f.Schema = decodeSchema(path, sm, scope, []string{"optional"}, ds)
		out = append(out, f)
	}
	return out
}

var schemaKeys = []string{"type", "enum", "const", "default", "pattern", "minLength", "maxLength", "minimum", "maximum", "format", "items", "properties", "oneOf"}

var droppedKeys = map[string]string{
	"required":             "every field and part is required unless it says optional: true",
	"$ref":                 "name an imported value type with type:",
	"null":                 "there is no null; leave the value out",
	"anyOf":                "only oneOf combines schemas; put other logic in a constraint",
	"allOf":                "only oneOf combines schemas; put other logic in a constraint",
	"not":                  "only oneOf combines schemas; put other logic in a constraint",
	"if":                   "conditional schemas are not available; use a constraint",
	"then":                 "conditional schemas are not available; use a constraint",
	"else":                 "conditional schemas are not available; use a constraint",
	"additionalProperties": "parts that are not listed are always rejected",
}

func decodeSchema(path string, m source.Map, scope map[string]lang.Ref, extra []string, ds *[]definitions.Diagnostic) definitions.Schema {
	s := definitions.Schema{Pos: m.Pos}
	for _, p := range m.Pairs {
		if why, ok := droppedKeys[p.Key]; ok {
			*ds = append(*ds, diag.Make(p.Pos, "FD2", "%s is not part of the language: %s", p.Key, why))
			continue
		}
		if !slices.Contains(schemaKeys, p.Key) && !slices.Contains(extra, p.Key) {
			*ds = append(*ds, diag.Make(p.Pos, "FD1", "%s is not a schema keyword the language uses", p.Key))
			continue
		}
		if slices.Contains(schemaKeys, p.Key) || p.Key == "optional" {
			s.Keywords = append(s.Keywords, p.Key)
		}
	}
	if n, ok := source.Get(m, "type"); ok {
		if name, ok := source.ReadScalar(path, n, ds); ok {
			if slices.Contains(BuiltinTypes, name) {
				s.Type = name
			} else if ref, ok := Resolve(scope, name, definitions.SortValueType, source.Locate(path, n), "FD1", ds); ok {
				s.Ref, s.HasRef = ref.Q, true
			}
		}
	}
	if n, ok := source.Get(m, "enum"); ok {
		if n.Kind != yaml.SequenceNode || len(n.Content) == 0 {
			*ds = append(*ds, diag.Make(source.Locate(path, n), "FD9", "enum is a list of one or more values, all text or all numbers"))
		} else {
			first := ""
			for _, item := range n.Content {
				if item.Kind != yaml.ScalarNode || item.Tag == "!!null" || item.Tag == "!!bool" {
					*ds = append(*ds, diag.Make(source.Locate(path, item), "FD9", "each value of enum is text or a number"))
					continue
				}
				// The values of an enum are of one type (FD9).
				if t := primitiveType(item); first == "" {
					first = t
				} else if t != first {
					*ds = append(*ds, diag.Make(source.Locate(path, item), "FD9", "the values of enum are all of one type; %s is %s, and %s is %s", n.Content[0].Value, first, item.Value, t))
					continue
				}
				if v, ok := ReadValue(path, item, ds); ok {
					s.Enum = append(s.Enum, v)
				}
			}
		}
	}
	s.Const = readOptionalValue(path, m, "const", ds)
	s.Default = readOptionalValue(path, m, "default", ds)
	s.Pattern, _ = source.GetScalar(m, "pattern", ds)
	if s.Pattern != "" {
		if _, err := regexp.Compile(s.Pattern); err != nil {
			*ds = append(*ds, diag.Make(m.Pos, "FD4", "pattern %q is not a valid regular expression: %v", s.Pattern, err))
		}
	}
	s.MinLength = readOptionalInt(path, m, "minLength", ds)
	s.MaxLength = readOptionalInt(path, m, "maxLength", ds)
	s.Minimum = readOptionalNumber(path, m, "minimum", ds)
	s.Maximum = readOptionalNumber(path, m, "maximum", ds)
	s.Format, _ = source.GetScalar(m, "format", ds)
	if s.Format != "" && !slices.Contains([]string{"date", "date-time", "duration", "uri"}, s.Format) {
		*ds = append(*ds, diag.Make(m.Pos, "FD4", "format %q is not one of date, date-time, duration, uri", s.Format))
	}
	if n, ok := source.Get(m, "items"); ok {
		if im, ok := source.ReadMap(path, n, ds); ok {
			items := decodeSchema(path, im, scope, nil, ds)
			s.Items = &items
		}
	}
	if n, ok := source.Get(m, "properties"); ok {
		s.Properties = decodeFields(path, n, scope, ds)
	}
	if n, ok := source.Get(m, "oneOf"); ok {
		s.OneOf = decodeChoices(path, n, scope, ds)
	}
	return s
}

// decodeChoices reads a oneOf's choices, each a schema without optional or
// default.
func decodeChoices(path string, n *yaml.Node, scope map[string]lang.Ref, ds *[]definitions.Diagnostic) []definitions.Schema {
	items, ok := readSequence(path, n, ds)
	if !ok {
		return nil
	}
	var out []definitions.Schema
	for _, item := range items {
		cm, ok := source.ReadMap(path, item, ds)
		if !ok {
			continue
		}
		for _, p := range cm.Pairs {
			if p.Key == "optional" || p.Key == "default" {
				*ds = append(*ds, diag.Make(p.Pos, "FD7", "a choice of oneOf has no %s", p.Key))
			}
		}
		out = append(out, decodeSchema(path, cm, scope, []string{"optional"}, ds))
	}
	return out
}

func readValue(path string, n *yaml.Node, ds *[]definitions.Diagnostic) (definitions.Value, bool) {
	pos := source.Locate(path, n)
	switch n.Kind {
	case yaml.ScalarNode:
		switch n.ShortTag() {
		case "!!null":
			*ds = append(*ds, diag.Make(pos, "FD6", "there is no null; leave the value out instead"))
			return definitions.Value{}, false
		case "!!bool":
			return definitions.Value{Kind: definitions.ValueBoolean, Bool: n.Value == "true"}, true
		case "!!int":
			r, ok := new(big.Rat).SetString(n.Value)
			if !ok {
				*ds = append(*ds, diag.Make(pos, "", "%s is not a number", n.Value))
				return definitions.Value{}, false
			}
			return definitions.Value{Kind: definitions.ValueInteger, Num: r, Text: n.Value}, true
		case "!!float":
			r, ok := new(big.Rat).SetString(n.Value)
			if !ok {
				*ds = append(*ds, diag.Make(pos, "", "%s is not an exact number", n.Value))
				return definitions.Value{}, false
			}
			return definitions.Value{Kind: definitions.ValueNumber, Num: r, Text: n.Value}, true
		default:
			return definitions.Value{Kind: definitions.ValueString, Text: n.Value}, true
		}
	case yaml.SequenceNode:
		v := definitions.Value{Kind: definitions.ValueArray}
		for _, item := range n.Content {
			iv, ok := ReadValue(path, item, ds)
			if !ok {
				return definitions.Value{}, false
			}
			v.Items = append(v.Items, iv)
		}
		return v, true
	case yaml.MappingNode:
		m, ok := source.ReadMap(path, n, ds)
		if !ok {
			return definitions.Value{}, false
		}
		v := definitions.Value{Kind: definitions.ValueObject, Props: map[string]definitions.Value{}}
		for _, p := range m.Pairs {
			pv, ok := ReadValue(path, p.Value, ds)
			if !ok {
				return definitions.Value{}, false
			}
			v.Props[p.Key] = pv
		}
		return v, true
	default:
		*ds = append(*ds, diag.Make(pos, "", "expected a value"))
		return definitions.Value{}, false
	}
}

func readOptionalValue(path string, m source.Map, key string, ds *[]definitions.Diagnostic) *definitions.Value {
	n, ok := source.Get(m, key)
	if !ok {
		return nil
	}
	v, ok := ReadValue(path, n, ds)
	if !ok {
		return nil
	}
	return &v
}

func readOptionalInt(path string, m source.Map, key string, ds *[]definitions.Diagnostic) *int {
	n, ok := source.Get(m, key)
	if !ok {
		return nil
	}
	i, err := strconv.Atoi(n.Value)
	if n.Kind != yaml.ScalarNode || err != nil || i < 0 {
		*ds = append(*ds, diag.Make(source.Locate(path, n), "FD1", "%s must be a whole number of zero or more", key))
		return nil
	}
	return &i
}

func readOptionalNumber(path string, m source.Map, key string, ds *[]definitions.Diagnostic) *big.Rat {
	n, ok := source.Get(m, key)
	if !ok {
		return nil
	}
	r, ok := new(big.Rat).SetString(n.Value)
	if n.Kind != yaml.ScalarNode || !ok {
		*ds = append(*ds, diag.Make(source.Locate(path, n), "FD1", "%s must be a number", key))
		return nil
	}
	return r
}

func readRequiredText(path string, m source.Map, key, owner, rule string, ds *[]definitions.Diagnostic) string {
	n, ok := source.Get(m, key)
	if !ok {
		*ds = append(*ds, diag.Make(m.Pos, rule, "%s needs %s:", owner, key))
		return ""
	}
	s, _ := source.ReadScalar(path, n, ds)
	return s
}

func readSequence(path string, n *yaml.Node, ds *[]definitions.Diagnostic) ([]*yaml.Node, bool) {
	if n.Kind != yaml.SequenceNode {
		*ds = append(*ds, diag.Make(source.Locate(path, n), "", "expected a list"))
		return nil, false
	}
	return n.Content, true
}

func resolve(scope map[string]lang.Ref, name string, sort definitions.Sort, pos definitions.Pos, rule string, ds *[]definitions.Diagnostic) (lang.Ref, bool) {
	ref, ok := scope[name]
	switch {
	case !ok:
		*ds = append(*ds, diag.Make(pos, "FL9", "%s is not defined in this file or imported", name))
		return lang.Ref{}, false
	case ref.Broken:
		return lang.Ref{}, false
	}
	if sort == definitions.SortKind && ref.Sort == definitions.SortActor {
		*ds = append(*ds, diag.Make(pos, "AT3", "%s is an actor, not a kind", name))
		return lang.Ref{}, false
	}
	if sort != "" && ref.Sort != sort {
		*ds = append(*ds, diag.Make(pos, rule, "%s is a %s, not a %s", name, ref.Sort, sort))
		return lang.Ref{}, false
	}
	return ref, true
}

// primitiveType names the type of a value of an enum: text or a number. A
// whole number and a number with a fraction are both numbers.
func primitiveType(n *yaml.Node) string {
	if n.Tag == "!!int" || n.Tag == "!!float" {
		return "a number"
	}
	return "text"
}
