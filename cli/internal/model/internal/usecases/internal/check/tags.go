// SPDX-License-Identifier: Apache-2.0

package check

import (
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/lang"
)

// tagged is a definition in the root package, with its tags and the
// definitions it refers to.
type tagged struct {
	name string
	pos  definitions.Pos
	tags []definitions.Tag
	refs []definitions.QName
}

// checkTags reports a tag the manifest does not declare (TG3), and a tagged
// definition that refers to a definition without the same tag (TG5).
func checkTags(w definitions.World) []definitions.Diagnostic {
	root := w.Packages[w.Root]
	var defs []tagged
	for _, k := range sorted(w.Kinds, func(k definitions.Kind) definitions.Pos { return k.Pos }) {
		if k.Q.Pkg != w.Root {
			continue
		}
		refs := slices.Clone(k.OneOf)
		if k.Extends != nil {
			refs = append(refs, *k.Extends)
		}
		for _, f := range k.Fields {
			refs = append(refs, schemaRefs(f.Schema)...)
		}
		for _, c := range k.Links {
			refs = append(refs, c.Link)
		}
		defs = append(defs, tagged{name: k.Q.Name, pos: k.Pos, tags: k.Tags, refs: refs})
	}
	for _, l := range sorted(w.Links, func(l definitions.Link) definitions.Pos { return l.Pos }) {
		if l.Q.Pkg != w.Root {
			continue
		}
		refs := []definitions.QName{l.From, l.To}
		if l.Under != nil {
			refs = append(refs, *l.Under)
		}
		defs = append(defs, tagged{name: l.Q.Name, pos: l.Pos, tags: l.Tags, refs: refs})
	}
	for _, vt := range sorted(w.ValueTypes, func(v definitions.ValueType) definitions.Pos { return v.Pos }) {
		if vt.Q.Pkg == w.Root {
			defs = append(defs, tagged{name: vt.Q.Name, pos: vt.Pos, tags: vt.Tags, refs: schemaRefs(vt.Schema)})
		}
	}
	for _, q := range w.Order {
		if q.Pkg != w.Root {
			continue
		}
		st := w.Statements[q]
		refs := blockRefs(st.Match)
		refs = append(refs, conditionRefs(st.Unless)...)
		for _, d := range st.Derive {
			switch d.Type {
			case definitions.DeriveLink:
				refs = append(refs, d.Link)
			case definitions.DeriveKind:
				refs = append(refs, d.Kind)
			default:
				// A field belongs to its kind, which the match names.
			}
		}
		defs = append(defs, tagged{name: q.Name, pos: st.Pos, tags: st.Tags, refs: refs})
	}
	for _, a := range sorted(w.Actions, func(a definitions.Action) definitions.Pos { return a.Pos }) {
		if a.Q.Pkg != w.Root {
			continue
		}
		refs := []definitions.QName{a.ActsOn}
		for _, b := range a.By {
			refs = append(refs, b.Kind)
		}
		defs = append(defs, tagged{name: a.Q.Name, pos: a.Pos, tags: a.Tags, refs: refs})
	}
	var ds []definitions.Diagnostic
	for _, d := range defs {
		for _, t := range d.tags {
			if !slices.ContainsFunc(root.Manifest.Tags, func(td definitions.TagDecl) bool { return td.Name == t.Name }) {
				ds = append(ds, diag.New(t.Pos, "TG3", "the tag %s is not in the tags of the manifest", t.Name))
				continue
			}
			for _, r := range uniq(d.refs) {
				// The language's built-in definitions belong to every
				// export, so they need no tag.
				if r.Pkg == lang.BuiltinPkg || r == (definitions.QName{}) {
					continue
				}
				if !slices.ContainsFunc(tagsOf(w, r), func(rt definitions.Tag) bool { return rt.Name == t.Name }) {
					ds = append(ds, diag.New(t.Pos, "TG5", "%s has the tag %s and refers to %s, which does not have it", d.name, t.Name, r.Name))
				}
			}
		}
	}
	return ds
}

func uniq(qs []definitions.QName) []definitions.QName {
	var out []definitions.QName
	for _, q := range qs {
		if q.Name != "" && !slices.Contains(out, q) {
			out = append(out, q)
		}
	}
	return out
}

// tagsOf returns the tags of a kind, a link, a value type or a rule. Other
// definitions have none here.
func tagsOf(w definitions.World, q definitions.QName) []definitions.Tag {
	if k, ok := w.Kinds[q]; ok {
		return k.Tags
	}
	if l, ok := w.Links[q]; ok {
		return l.Tags
	}
	if vt, ok := w.ValueTypes[q]; ok {
		return vt.Tags
	}
	return w.Statements[q].Tags
}

func schemaRefs(s definitions.Schema) []definitions.QName {
	var out []definitions.QName
	if s.HasRef {
		out = append(out, s.Ref)
	}
	if s.Items != nil {
		out = append(out, schemaRefs(*s.Items)...)
	}
	for _, p := range s.Properties {
		out = append(out, schemaRefs(p.Schema)...)
	}
	for _, c := range s.OneOf {
		out = append(out, schemaRefs(c)...)
	}
	return out
}

func blockRefs(b definitions.Block) []definitions.QName {
	var out []definitions.QName
	for _, ki := range b.Kinds {
		out = append(out, ki.Kind)
	}
	for _, li := range b.Links {
		out = append(out, li.Link)
		for _, e := range []definitions.End{li.From, li.To} {
			if e.Var == "" && e.ID == "" {
				out = append(out, e.Kind)
			}
		}
	}
	return append(out, conditionRefs(b.Filter)...)
}

func conditionRefs(conds []definitions.Condition) []definitions.QName {
	var out []definitions.QName
	for _, c := range conds {
		switch c.Type {
		case definitions.CondIsA:
			out = append(out, c.Kind)
		case definitions.CondAtLeastOne, definitions.CondNone, definitions.CondCount:
			out = append(out, blockRefs(*c.Block)...)
		case definitions.CondAnyOf:
			out = append(out, conditionRefs(c.Any)...)
		default:
			// A comparison names fields of kinds the match already names.
		}
	}
	return out
}
