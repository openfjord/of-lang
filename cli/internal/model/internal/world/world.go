// SPDX-License-Identifier: Apache-2.0

// Package world answers questions about loaded definitions that several
// stages need answered: which kinds a kind is, which fields it has, which
// links a link sits under, and what a field's schema resolves to.
package world

import (
	"cmp"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
)

// Ancestors returns a kind and every kind it extends, nearest first. A cycle
// stops the walk; the checker reports it.
func Ancestors(w lang.World, k lang.QName) []lang.QName {
	var out []lang.QName
	for cur := &k; cur != nil; {
		if slices.Contains(out, *cur) {
			break
		}
		out = append(out, *cur)
		kind, ok := w.Kinds[*cur]
		if !ok {
			break
		}
		cur = kind.Extends
	}
	return out
}

// Unions returns every union kind, in a stable order.
func Unions(w lang.World) []lang.Kind {
	var out []lang.Kind
	for _, k := range w.Kinds {
		if len(k.OneOf) > 0 {
			out = append(out, k)
		}
	}
	slices.SortFunc(out, func(a, b lang.Kind) int {
		return cmp.Or(cmp.Compare(a.Q.Pkg, b.Q.Pkg), cmp.Compare(a.Q.Name, b.Q.Name))
	})
	return out
}

// Supers returns every kind that a thing of kind k is: k, the kinds it
// extends, and the unions that list any of them.
func Supers(w lang.World, k lang.QName) []lang.QName {
	out := Ancestors(w, k)
	unions := Unions(w)
	for grew := true; grew; {
		grew = false
		for _, u := range unions {
			if slices.Contains(out, u.Q) {
				continue
			}
			if slices.ContainsFunc(u.OneOf, func(l lang.QName) bool { return slices.Contains(out, l) }) {
				out = append(out, u.Q)
				grew = true
			}
		}
	}
	return out
}

// IsA reports whether a thing of kind k is also a thing of kind want, either
// through extends or through a union that lists it.
func IsA(w lang.World, k, want lang.QName) bool {
	return slices.Contains(Supers(w, k), want)
}

// Compatible reports whether two kinds can name the same thing, that is,
// whether a thing of either kind is also a thing of the other, as IsA
// decides it.
func Compatible(w lang.World, a, b lang.QName) bool {
	return IsA(w, a, b) || IsA(w, b, a)
}

// IsUnion reports whether a kind is a union.
func IsUnion(w lang.World, k lang.QName) bool {
	return len(w.Kinds[k].OneOf) > 0
}

// Fields returns a kind's fields, including those it inherits, starting with
// the furthest ancestor's.
func Fields(w lang.World, k lang.QName) []lang.Field {
	anc := Ancestors(w, k)
	var out []lang.Field
	for i := len(anc) - 1; i >= 0; i-- {
		out = append(out, w.Kinds[anc[i]].Fields...)
	}
	return out
}

// Field finds one field of a kind, inherited or its own, and the kind that
// declares it.
func Field(w lang.World, k lang.QName, name string) (lang.Field, lang.QName, bool) {
	for _, a := range Ancestors(w, k) {
		for _, f := range w.Kinds[a].Fields {
			if f.Name == name {
				return f, a, true
			}
		}
	}
	return lang.Field{}, lang.QName{}, false
}

// SuperLinks returns the links a link sits under, nearest first, not
// including the link itself.
func SuperLinks(w lang.World, l lang.QName) []lang.QName {
	var out []lang.QName
	cur := w.Links[l].Under
	for cur != nil && *cur != l && !slices.Contains(out, *cur) {
		out = append(out, *cur)
		cur = w.Links[*cur].Under
	}
	return out
}

// LinkEnds returns the kinds a link item joins, in the direction its name
// reads: an inverse name swaps them.
func LinkEnds(w lang.World, l lang.QName, inverted bool) (from, to lang.QName) {
	link := w.Links[l]
	if inverted {
		return link.To, link.From
	}
	return link.From, link.To
}

// Resolved returns a schema with the value type it names folded in: the value
// type's keywords, then the field's own on top. A field only narrows its value
// type, so the stricter field keywords win.
func Resolved(w lang.World, s lang.Schema) lang.Schema {
	if !s.HasRef {
		return s
	}
	vt, ok := w.ValueTypes[s.Ref]
	if !ok {
		return s
	}
	out := Resolved(w, vt.Schema)
	out.Pos = s.Pos
	if s.Enum != nil {
		out.Enum = s.Enum
	}
	if s.Const != nil {
		out.Const = s.Const
	}
	if s.Default != nil {
		out.Default = s.Default
	}
	if s.Pattern != "" {
		out.Pattern = s.Pattern
	}
	if s.MinLength != nil {
		out.MinLength = s.MinLength
	}
	if s.MaxLength != nil {
		out.MaxLength = s.MaxLength
	}
	if s.Minimum != nil {
		out.Minimum = s.Minimum
	}
	if s.Maximum != nil {
		out.Maximum = s.Maximum
	}
	if s.Format != "" {
		out.Format = s.Format
	}
	if s.Items != nil {
		out.Items = s.Items
	}
	if s.Properties != nil {
		out.Properties = s.Properties
	}
	return out
}

// Type is a field's type in the sense of rule VT5: a value type, or a
// built-in type for a field that names none. Two fields can be compared only
// when their types are equal.
type Type struct {
	ValueType lang.QName
	Builtin   string
}

// TypeOf returns a schema's type. A schema with only enum or const takes the
// type of its values; integer and number count as one type, so they can be
// compared. ok is false when the schema does not determine a type.
func TypeOf(s lang.Schema) (Type, bool) {
	if s.HasRef {
		return Type{ValueType: s.Ref}, true
	}
	if s.Type != "" {
		if s.Type == "integer" {
			return Type{Builtin: "number"}, true
		}
		return Type{Builtin: s.Type}, true
	}
	vals := slices.Clone(s.Enum)
	if s.Const != nil {
		vals = append(vals, *s.Const)
	}
	if len(vals) == 0 {
		return Type{}, false
	}
	k := vals[0].Kind
	if k == lang.ValueInteger {
		k = lang.ValueNumber
	}
	return Type{Builtin: string(k)}, true
}

// TypeText renders a type for messages.
func TypeText(t Type) string {
	if t.Builtin != "" {
		return t.Builtin
	}
	return t.ValueType.Name
}

// Part finds the schema of a part of an object field, following a path of
// part names from the outer part to the inner one. In a oneOf, a part that
// any choice defines counts, and the first one found is used. The returned
// schema keeps the value type it names, so its type can still be compared.
func Part(w lang.World, s lang.Schema, path []string) (lang.Schema, bool) {
	cur := s
	for _, name := range path {
		next, ok := partOf(w, Resolved(w, cur), name)
		if !ok {
			return lang.Schema{}, false
		}
		cur = next
	}
	return cur, true
}

func partOf(w lang.World, s lang.Schema, name string) (lang.Schema, bool) {
	all := partsOf(w, s, name)
	if len(all) == 0 {
		return lang.Schema{}, false
	}
	return all[0], true
}

// Parts returns every schema a part of an object field can have, following a
// path of part names as Part does. A part that several choices of a oneOf
// define has one schema per choice.
func Parts(w lang.World, s lang.Schema, path []string) []lang.Schema {
	cur := []lang.Schema{s}
	for _, name := range path {
		var next []lang.Schema
		for _, c := range cur {
			next = append(next, partsOf(w, Resolved(w, c), name)...)
		}
		cur = next
	}
	return cur
}

func partsOf(w lang.World, s lang.Schema, name string) []lang.Schema {
	var out []lang.Schema
	for _, p := range s.Properties {
		if p.Name == name {
			out = append(out, p.Schema)
		}
	}
	for _, c := range s.OneOf {
		out = append(out, partsOf(w, Resolved(w, c), name)...)
	}
	return out
}

// Reads renders a link's reads sentence for two things.
func Reads(w lang.World, l lang.QName, from, to string) string {
	link, ok := w.Links[l]
	if !ok || link.Reads == "" {
		return from + " " + l.Name + " " + to
	}
	out := []byte{}
	s := link.Reads
	for i := 0; i < len(s); i++ {
		switch {
		case hasAt(s, i, "{from}"):
			out = append(out, from...)
			i += len("{from}") - 1
		case hasAt(s, i, "{to}"):
			out = append(out, to...)
			i += len("{to}") - 1
		default:
			out = append(out, s[i])
		}
	}
	return string(out)
}

func hasAt(s string, i int, sub string) bool {
	return len(s)-i >= len(sub) && s[i:i+len(sub)] == sub
}

// IDLink finds the link an id part names: a count of exactly 1 stated under
// that name by the kind or by a kind it extends.
func IDLink(w lang.World, k lang.QName, name string) (lang.LinkCount, bool) {
	for _, a := range Ancestors(w, k) {
		for _, c := range w.Kinds[a].Links {
			if c.Name == name && c.Word == lang.CountExactly && c.N == 1 {
				return c, true
			}
		}
	}
	return lang.LinkCount{}, false
}

// IDOf returns the id form of a kind's things: the kind's own, or else that
// of the nearest kind it extends that states one (KD22).
func IDOf(w lang.World, k lang.QName) (lang.IDForm, lang.QName, bool) {
	for _, a := range Ancestors(w, k) {
		if f := w.Kinds[a].ID; f != nil {
			return *f, a, true
		}
	}
	return lang.IDForm{}, lang.QName{}, false
}
