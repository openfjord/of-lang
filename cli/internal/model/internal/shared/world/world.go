// SPDX-License-Identifier: Apache-2.0

// Package world answers questions about loaded definitions that several
// stages need answered: which kinds a kind is, which fields it has, which
// links a link sits under, and what a field's schema resolves to.
package world

import (
	"cmp"
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

// ListAncestors returns a kind and every kind it extends, nearest first. A
// cycle stops the walk; the checker reports it.
func ListAncestors(w definitions.World, k definitions.QName) []definitions.QName {
	var out []definitions.QName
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

// ListUnions returns every union kind, in a stable order.
func ListUnions(w definitions.World) []definitions.Kind {
	var out []definitions.Kind
	for _, k := range w.Kinds {
		if len(k.OneOf) > 0 {
			out = append(out, k)
		}
	}
	slices.SortFunc(out, func(a, b definitions.Kind) int {
		return cmp.Or(cmp.Compare(a.Q.Pkg, b.Q.Pkg), cmp.Compare(a.Q.Name, b.Q.Name))
	})
	return out
}

// ListSupers returns every kind that a thing of kind k is: k, the kinds it
// extends, and the unions that list any of them.
func ListSupers(w definitions.World, k definitions.QName) []definitions.QName {
	out := ListAncestors(w, k)
	unions := ListUnions(w)
	for grew := true; grew; {
		grew = false
		for _, u := range unions {
			if slices.Contains(out, u.Q) {
				continue
			}
			if slices.ContainsFunc(u.OneOf, func(l definitions.QName) bool { return slices.Contains(out, l) }) {
				out = append(out, u.Q)
				grew = true
			}
		}
	}
	return out
}

// IsA reports whether a thing of kind k is also a thing of kind want, either
// through extends or through a union that lists it.
func IsA(w definitions.World, k, want definitions.QName) bool {
	return slices.Contains(ListSupers(w, k), want)
}

// IsCompatible reports whether two kinds can name the same thing, that is,
// whether a thing of either kind is also a thing of the other, as IsA
// decides it.
func IsCompatible(w definitions.World, a, b definitions.QName) bool {
	return IsA(w, a, b) || IsA(w, b, a)
}

// IsUnion reports whether a kind is a union.
func IsUnion(w definitions.World, k definitions.QName) bool {
	return len(w.Kinds[k].OneOf) > 0
}

// HasNoFactsOfItsOwn reports whether no fact may name the kind itself (KD25).
func HasNoFactsOfItsOwn(w definitions.World, k definitions.QName) bool {
	return w.Kinds[k].NoFactsOfItsOwn
}

// ListFields returns a kind's fields, including those it inherits, starting
// with the furthest ancestor's.
func ListFields(w definitions.World, k definitions.QName) []definitions.Field {
	anc := ListAncestors(w, k)
	var out []definitions.Field
	for i := len(anc) - 1; i >= 0; i-- {
		out = append(out, w.Kinds[anc[i]].Fields...)
	}
	return out
}

// FindField finds one field of a kind, inherited or its own, and the kind that
// declares it.
func FindField(w definitions.World, k definitions.QName, name string) (definitions.Field, definitions.QName, bool) {
	for _, a := range ListAncestors(w, k) {
		for _, f := range w.Kinds[a].Fields {
			if f.Name == name {
				return f, a, true
			}
		}
	}
	return definitions.Field{}, definitions.QName{}, false
}

// ListSuperLinks returns the links a link sits under, nearest first, not
// including the link itself.
func ListSuperLinks(w definitions.World, l definitions.QName) []definitions.QName {
	var out []definitions.QName
	cur := w.Links[l].Under
	for cur != nil && *cur != l && !slices.Contains(out, *cur) {
		out = append(out, *cur)
		cur = w.Links[*cur].Under
	}
	return out
}

// IsActor reports whether a name is an actor.
func IsActor(w definitions.World, q definitions.QName) bool {
	_, ok := w.Actors[q]
	return ok
}

// TouchesActor reports whether a link starts or ends at an actor. No fact
// uses such a link (AT4).
func TouchesActor(w definitions.World, l definitions.QName) bool {
	link := w.Links[l]
	return IsActor(w, link.From) || IsActor(w, link.To)
}

// FindLinkEnds returns the kinds a link item joins, in the direction its name
// reads: an inverse name swaps them.
func FindLinkEnds(w definitions.World, l definitions.QName, inverted bool) (from, to definitions.QName) {
	link := w.Links[l]
	if inverted {
		return link.To, link.From
	}
	return link.From, link.To
}

// ResolveSchema returns a schema with the value type it names folded in: the
// value type's keywords, then the field's own on top. A field only narrows its
// value type, so the stricter field keywords win.
func ResolveSchema(w definitions.World, s definitions.Schema) definitions.Schema {
	if !s.HasRef {
		return s
	}
	vt, ok := w.ValueTypes[s.Ref]
	if !ok {
		return s
	}
	out := ResolveSchema(w, vt.Schema)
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
	ValueType definitions.QName
	Builtin   string
}

// DetectType returns a schema's type. A schema with only enum or const takes
// the type of its values; integer and number count as one type, so they can be
// compared. ok is false when the schema does not determine a type.
func DetectType(s definitions.Schema) (Type, bool) {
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
	if k == definitions.ValueInteger {
		k = definitions.ValueNumber
	}
	return Type{Builtin: string(k)}, true
}

// FormatType renders a type for messages.
func FormatType(t Type) string {
	if t.Builtin != "" {
		return t.Builtin
	}
	return t.ValueType.Name
}

// FindPart finds the schema of a part of an object field, following a path of
// part names from the outer part to the inner one. In a oneOf, a part that
// any choice defines counts, and the first one found is used. The returned
// schema keeps the value type it names, so its type can still be compared.
func FindPart(w definitions.World, s definitions.Schema, path []string) (definitions.Schema, bool) {
	cur := s
	for _, name := range path {
		next, ok := findPart(w, ResolveSchema(w, cur), name)
		if !ok {
			return definitions.Schema{}, false
		}
		cur = next
	}
	return cur, true
}

func findPart(w definitions.World, s definitions.Schema, name string) (definitions.Schema, bool) {
	all := listParts(w, s, name)
	if len(all) == 0 {
		return definitions.Schema{}, false
	}
	return all[0], true
}

// ListParts returns every schema a part of an object field can have, following
// a path of part names as FindPart does. A part that several choices of a oneOf
// define has one schema per choice.
func ListParts(w definitions.World, s definitions.Schema, path []string) []definitions.Schema {
	cur := []definitions.Schema{s}
	for _, name := range path {
		var next []definitions.Schema
		for _, c := range cur {
			next = append(next, listParts(w, ResolveSchema(w, c), name)...)
		}
		cur = next
	}
	return cur
}

func listParts(w definitions.World, s definitions.Schema, name string) []definitions.Schema {
	var out []definitions.Schema
	for _, p := range s.Properties {
		if p.Name == name {
			out = append(out, p.Schema)
		}
	}
	for _, c := range s.OneOf {
		out = append(out, listParts(w, ResolveSchema(w, c), name)...)
	}
	return out
}

// RenderReads renders a link's reads sentence for two things.
func RenderReads(w definitions.World, l definitions.QName, from, to string) string {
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

// FindIDLink finds the link an id part names: a count of exactly 1 stated under
// that name by the kind or by a kind it extends.
func FindIDLink(w definitions.World, k definitions.QName, name string) (definitions.LinkCount, bool) {
	for _, a := range ListAncestors(w, k) {
		for _, c := range w.Kinds[a].Links {
			if c.Name == name && c.Word == definitions.CountExactly && c.N == 1 {
				return c, true
			}
		}
	}
	return definitions.LinkCount{}, false
}

// FindIDForm returns the id form of a kind's things: the kind's own, or else
// that of the nearest kind it extends that states one (KD22).
func FindIDForm(w definitions.World, k definitions.QName) (definitions.IDForm, definitions.QName, bool) {
	for _, a := range ListAncestors(w, k) {
		if f := w.Kinds[a].ID; f != nil {
			return *f, a, true
		}
	}
	return definitions.IDForm{}, definitions.QName{}, false
}
