// SPDX-License-Identifier: Apache-2.0

package check

import (
	"slices"

	"github.com/openfjord/of-lang/cli/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model"
	"github.com/openfjord/of-lang/cli/internal/world"
)

// IsIdentity says whether a kind is an identity: Identity itself, or a kind
// that extends it, directly or through other kinds (ID2). A union is not an
// identity, because it extends nothing.
func IsIdentity(w model.World, k model.QName) bool {
	return slices.Contains(world.Ancestors(w, k), model.IdentityKind)
}

// actorKind says whether a kind can stand in the by of an action: an
// identity kind, or a union whose listed kinds are all identities (AC5).
func actorKind(w model.World, k model.QName) bool {
	if k == model.IdentityKind {
		return false
	}
	kind := w.Kinds[k]
	if len(kind.OneOf) == 0 {
		return IsIdentity(w, k)
	}
	return !slices.ContainsFunc(kind.OneOf, func(l model.QName) bool { return !IsIdentity(w, l) })
}

// checkAction reports the problems of an action that loading does not: its
// name, what it takes, and who can do it.
func checkAction(w model.World, a model.Action) []diag.Diagnostic {
	var ds []diag.Diagnostic
	if !linkName.MatchString(a.Q.Name) {
		ds = append(ds, diag.New(a.Pos, "action %s needs two or more words in lowerCamelCase, such as retireService (AC7)", a.Q.Name))
	}
	if a.ActsOn == model.IdentityKind {
		ds = append(ds, diag.New(a.Pos, "%s acts on Identity; name the identity kind that it acts on (ID3)", a.Q.Name))
	}
	ds = append(ds, checkTakes(w, a)...)
	if !a.HasBy || len(a.By) == 0 {
		ds = append(ds, diag.New(a.Pos, "action %s needs by, with one identity kind or more: an action that no identity can do is an error (AC4)", a.Q.Name))
	}
	for i, b := range a.By {
		switch {
		case slices.ContainsFunc(a.By[:i], func(o model.ActionBy) bool { return o.Kind == b.Kind }):
			ds = append(ds, diag.New(b.Pos, "%s names %s two times under by (AC5)", a.Q.Name, b.Kind.Name))
		case b.Kind == model.IdentityKind:
			ds = append(ds, diag.New(b.Pos, "%s names Identity under by; name the identity kinds that can do it (AC5)", a.Q.Name))
		case len(w.Kinds[b.Kind].OneOf) > 0 && !actorKind(w, b.Kind):
			ds = append(ds, diag.New(b.Pos, "%s is a union with a kind that is not an identity, so it cannot do %s; each listed kind must extend Identity (AC5)", b.Kind.Name, a.Q.Name))
		case !actorKind(w, b.Kind):
			ds = append(ds, diag.New(b.Pos, "%s is not an identity, so it cannot do %s; a kind is an identity when it extends Identity (AC5)", b.Kind.Name, a.Q.Name))
		}
	}
	return ds
}

// checkTakes reports a name under takes that is not a field or a link of
// the thing that the action acts on, and a name that occurs two times (AC3).
func checkTakes(w model.World, a model.Action) []diag.Diagnostic {
	if a.ActsOn == (model.QName{}) {
		return nil
	}
	var ds []diag.Diagnostic
	for i, t := range a.Takes {
		if slices.ContainsFunc(a.Takes[:i], func(o model.ActionTake) bool { return o.Name == t.Name }) {
			ds = append(ds, diag.New(t.Pos, "%s takes %s two times (AC3)", a.Q.Name, t.Name))
			continue
		}
		if !thingHas(w, a.ActsOn, t.Name) {
			ds = append(ds, diag.New(t.Pos, "%s takes %s, which is not a field or a link of %s (AC3)", a.Q.Name, t.Name, a.ActsOn.Name))
		}
	}
	return ds
}

// thingHas says whether a thing of a kind can have a field or a link of
// that name: a field of the kind or of a kind that it extends, a link that
// starts there, or an inverse name of a link that ends there. For a union,
// each listed kind must have it.
func thingHas(w model.World, k model.QName, name string) bool {
	if kind := w.Kinds[k]; len(kind.OneOf) > 0 {
		return !slices.ContainsFunc(kind.OneOf, func(l model.QName) bool { return !thingHas(w, l, name) })
	}
	if _, _, ok := world.Field(w, k, name); ok {
		return true
	}
	for q, l := range w.Links {
		if q.Name == name && world.IsA(w, k, l.From) {
			return true
		}
		if l.Inverse == name && world.IsA(w, k, l.To) {
			return true
		}
	}
	return false
}

// checkIDForm reports a part of an id that names no field and no exactly-1
// link of the kind (KD20, KD21).
func checkIDForm(w model.World, k model.Kind) []diag.Diagnostic {
	var ds []diag.Diagnostic
	for _, s := range k.ID.Segments {
		if s.Part == "" {
			continue
		}
		if f, _, ok := world.Field(w, k.Q, s.Part); ok {
			ds = append(ds, checkIDField(w, k, f)...)
			continue
		}
		if _, ok := world.IDLink(w, k.Q, s.Part); ok {
			continue
		}
		if linkCounted(w, k.Q, s.Part) {
			ds = append(ds, diag.New(k.ID.Pos, "the id of %s names %s, which %s does not count as exactly 1; a link part needs one thing at the other end (KD21)", k.Q.Name, s.Part, k.Q.Name))
			continue
		}
		ds = append(ds, diag.New(k.ID.Pos, "the id of %s names %s, which is not a field of %s and not a link that it counts as exactly 1 (KD20)", k.Q.Name, s.Part, k.Q.Name))
	}
	return ds
}

// checkIDField reports a field part that a thing may leave out, or whose
// value is not text or a whole number (KD21).
func checkIDField(w model.World, k model.Kind, f model.Field) []diag.Diagnostic {
	var ds []diag.Diagnostic
	s := world.Resolved(w, f.Schema)
	if f.Optional && s.Default == nil {
		ds = append(ds, diag.New(k.ID.Pos, "the id of %s names %s, which is optional and has no default; each part of an id needs a value (KD21)", k.Q.Name, f.Name))
	}
	if !idValue(s) {
		ds = append(ds, diag.New(k.ID.Pos, "the id of %s names %s, which is not text or a whole number (KD21)", k.Q.Name, f.Name))
	}
	return ds
}

// linkCounted says whether the kind, or a kind that it extends, counts a
// link of that name at all.
func linkCounted(w model.World, k model.QName, name string) bool {
	for _, a := range world.Ancestors(w, k) {
		if slices.ContainsFunc(w.Kinds[a].Links, func(c model.LinkCount) bool { return c.Name == name }) {
			return true
		}
	}
	return false
}

// idValue says whether the values of a resolved schema can go in an id: text
// or a whole number, by its type or by the values that it lists.
func idValue(s model.Schema) bool {
	if s.Type != "" {
		return s.Type == string(model.ValueString) || s.Type == string(model.ValueInteger)
	}
	vals := slices.Clone(s.Enum)
	if s.Const != nil {
		vals = append(vals, *s.Const)
	}
	return len(vals) > 0 && !slices.ContainsFunc(vals, func(v model.Value) bool {
		return v.Kind != model.ValueString && v.Kind != model.ValueInteger
	})
}
