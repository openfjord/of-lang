// SPDX-License-Identifier: Apache-2.0

package check

import (
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/world"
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
	for _, k := range sortByPos(w.Kinds, func(k definitions.Kind) definitions.Pos { return k.Pos }) {
		if k.Q.Pkg != w.Root {
			continue
		}
		refs := slices.Clone(k.OneOf)
		if k.Extends != nil {
			refs = append(refs, *k.Extends)
		}
		for _, f := range k.Fields {
			refs = append(refs, listSchemaRefs(f.Schema)...)
		}
		for _, c := range k.Links {
			refs = append(refs, c.Link)
		}
		defs = append(defs, tagged{name: k.Q.Name, pos: k.Pos, tags: k.Tags, refs: refs})
	}
	for _, l := range sortByPos(w.Links, func(l definitions.Link) definitions.Pos { return l.Pos }) {
		if l.Q.Pkg != w.Root {
			continue
		}
		refs := []definitions.QName{l.From, l.To}
		if l.Under != nil {
			refs = append(refs, *l.Under)
		}
		defs = append(defs, tagged{name: l.Q.Name, pos: l.Pos, tags: l.Tags, refs: refs})
	}
	for _, vt := range sortByPos(w.ValueTypes, func(v definitions.ValueType) definitions.Pos { return v.Pos }) {
		if vt.Q.Pkg == w.Root {
			defs = append(defs, tagged{name: vt.Q.Name, pos: vt.Pos, tags: vt.Tags, refs: listSchemaRefs(vt.Schema)})
		}
	}
	for _, q := range w.Order {
		if q.Pkg != w.Root {
			continue
		}
		st := w.Statements[q]
		refs := listBlockRefs(st.Match)
		refs = append(refs, listConditionRefs(st.Unless)...)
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
	for _, a := range sortByPos(w.Actions, func(a definitions.Action) definitions.Pos { return a.Pos }) {
		if a.Q.Pkg != w.Root {
			continue
		}
		refs := []definitions.QName{a.Target}
		defs = append(defs, tagged{name: a.Q.Name, pos: a.Pos, tags: a.Tags, refs: refs})
	}
	var ds []definitions.Diagnostic
	for _, d := range defs {
		for _, t := range d.tags {
			if !slices.ContainsFunc(root.Manifest.Tags, func(td definitions.TagDecl) bool { return td.Name == t.Name }) {
				ds = append(ds, diag.Make(t.Pos, "TG3", "the tag %s is not in the tags of the manifest", t.Name))
				continue
			}
			for _, r := range removeDuplicates(d.refs) {
				// The language's built-in definitions belong to every
				// export, so they need no tag.
				// An actor has no tags either.
				if r.Pkg == lang.BuiltinPkg || r == (definitions.QName{}) || world.IsActor(w, r) {
					continue
				}
				if !slices.ContainsFunc(listTags(w, r), func(rt definitions.Tag) bool { return rt.Name == t.Name }) {
					ds = append(ds, diag.Make(t.Pos, "TG5", "%s has the tag %s and refers to %s, which does not have it", d.name, t.Name, r.Name))
				}
			}
		}
	}
	return ds
}

func removeDuplicates(qs []definitions.QName) []definitions.QName {
	var out []definitions.QName
	for _, q := range qs {
		if q.Name != "" && !slices.Contains(out, q) {
			out = append(out, q)
		}
	}
	return out
}

// listTags returns the tags of a kind, a link, a value type or a rule. Other
// definitions have none here.
func listTags(w definitions.World, q definitions.QName) []definitions.Tag {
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

func listSchemaRefs(s definitions.Schema) []definitions.QName {
	var out []definitions.QName
	if s.HasRef {
		out = append(out, s.Ref)
	}
	if s.Items != nil {
		out = append(out, listSchemaRefs(*s.Items)...)
	}
	for _, p := range s.Properties {
		out = append(out, listSchemaRefs(p.Schema)...)
	}
	for _, c := range s.OneOf {
		out = append(out, listSchemaRefs(c)...)
	}
	return out
}

func listBlockRefs(b definitions.Block) []definitions.QName {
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
	return append(out, listConditionRefs(b.Filter)...)
}

func listConditionRefs(conds []definitions.Condition) []definitions.QName {
	var out []definitions.QName
	for _, c := range conds {
		switch c.Type {
		case definitions.CondIsA:
			out = append(out, c.Kind)
		case definitions.CondAtLeastOne, definitions.CondNone, definitions.CondCount:
			out = append(out, listBlockRefs(*c.Block)...)
		case definitions.CondAnyOf:
			out = append(out, listConditionRefs(c.Any)...)
		default:
			// A comparison names fields of kinds the match already names.
		}
	}
	return out
}
