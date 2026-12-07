// SPDX-License-Identifier: Apache-2.0

package check

import (
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/world"
)

// checkActor reports an actor's problems that loading does not catch: its
// name, and a count of a link that does not start at it or that it counts
// twice (AT2).
func checkActor(w definitions.World, a definitions.Actor) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	if !upperCamel.MatchString(a.Q.Name) {
		ds = append(ds, diag.Make(a.Pos, "FL7", "actor %s must be UpperCamelCase", a.Q.Name))
	}
	for i, c := range a.Links {
		start, _ := world.FindLinkEnds(w, c.Link, c.Inverted)
		if start != a.Q {
			end := "starts"
			if c.Inverted {
				end = "ends"
			}
			ds = append(ds, diag.Make(c.Pos, "AT2", "%s counts %s, which %s at %s, not at %s", a.Q.Name, c.Name, end, start.Name, a.Q.Name))
		}
		if slices.ContainsFunc(a.Links[:i], func(o definitions.LinkCount) bool { return o.Link == c.Link && o.Inverted == c.Inverted }) {
			ds = append(ds, diag.Make(c.Pos, "AT2", "%s counts %s twice", a.Q.Name, c.Name))
		}
	}
	return ds
}

// checkAction reports an action's problems that loading does not catch: its
// name, what it takes, and which actors can do it.
func checkAction(w definitions.World, a definitions.Action) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	if !linkName.MatchString(a.Q.Name) {
		ds = append(ds, diag.Make(a.Pos, "AC7", "action %s needs two or more words in lowerCamelCase, such as retireService", a.Q.Name))
	}
	ds = append(ds, checkTakes(w, a)...)
	if !a.HasActors || len(a.Actors) == 0 {
		ds = append(ds, diag.Make(a.Pos, "AC4", "action %s needs actors, with one actor or more: an action that no actor can do is an error", a.Q.Name))
	}
	for i, b := range a.Actors {
		if slices.ContainsFunc(a.Actors[:i], func(o definitions.ActionActor) bool { return o.Actor == b.Actor }) {
			ds = append(ds, diag.Make(b.Pos, "AC5", "%s names %s two times under actors", a.Q.Name, b.Actor.Name))
		}
	}
	return ds
}

// checkTakes reports a name under takes that is not a field or a link of
// the thing the action works on, and a name listed twice (AC3).
func checkTakes(w definitions.World, a definitions.Action) []definitions.Diagnostic {
	if a.Target == (definitions.QName{}) {
		return nil
	}
	var ds []definitions.Diagnostic
	for i, t := range a.Takes {
		if slices.ContainsFunc(a.Takes[:i], func(o definitions.ActionTake) bool { return o.Name == t.Name }) {
			ds = append(ds, diag.Make(t.Pos, "AC3", "%s takes %s two times", a.Q.Name, t.Name))
			continue
		}
		if !canThingHave(w, a.Target, t.Name) {
			ds = append(ds, diag.Make(t.Pos, "AC3", "%s takes %s, which is not a field or a link of %s", a.Q.Name, t.Name, a.Target.Name))
		}
	}
	return ds
}

// canThingHave reports whether a thing of a kind can have a field or a link
// with that name: a field of the kind or of a kind it extends, a link that
// starts at the kind, or the inverse name of a link that ends at it. For a
// union, every listed kind must have it.
func canThingHave(w definitions.World, k definitions.QName, name string) bool {
	if kind := w.Kinds[k]; len(kind.OneOf) > 0 {
		return !slices.ContainsFunc(kind.OneOf, func(l definitions.QName) bool { return !canThingHave(w, l, name) })
	}
	if _, _, ok := world.FindField(w, k, name); ok {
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

// checkIDForm reports each id part that names neither a field of the kind
// nor a link it counts as exactly 1, and checks each field part (KD20,
// KD21).
func checkIDForm(w definitions.World, k definitions.Kind) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	for _, s := range k.ID.Segments {
		if s.Part == "" {
			continue
		}
		if f, _, ok := world.FindField(w, k.Q, s.Part); ok {
			ds = append(ds, checkIDField(w, k, f)...)
			continue
		}
		if _, ok := world.FindIDLink(w, k.Q, s.Part); ok {
			continue
		}
		if isLinkCounted(w, k.Q, s.Part) {
			ds = append(ds, diag.Make(k.ID.Pos, "KD21", "the id of %s names %s, which %s does not count as exactly 1; a link part needs one thing at the other end", k.Q.Name, s.Part, k.Q.Name))
			continue
		}
		ds = append(ds, diag.Make(k.ID.Pos, "KD20", "the id of %s names %s, which is not a field of %s and not a link that it counts as exactly 1", k.Q.Name, s.Part, k.Q.Name))
	}
	return ds
}

// checkIDField reports a field part that a thing may leave out, or whose
// value is not text or a whole number (KD21).
func checkIDField(w definitions.World, k definitions.Kind, f definitions.Field) []definitions.Diagnostic {
	var ds []definitions.Diagnostic
	s := world.ResolveSchema(w, f.Schema)
	if f.Optional && s.Default == nil {
		ds = append(ds, diag.Make(k.ID.Pos, "KD21", "the id of %s names %s, which is optional and has no default; each part of an id needs a value", k.Q.Name, f.Name))
	}
	if !isIDValue(s) {
		ds = append(ds, diag.Make(k.ID.Pos, "KD21", "the id of %s names %s, which is not text or a whole number", k.Q.Name, f.Name))
	}
	return ds
}

// isLinkCounted reports whether the kind, or a kind it extends, counts a link
// with that name at all.
func isLinkCounted(w definitions.World, k definitions.QName, name string) bool {
	for _, a := range world.ListAncestors(w, k) {
		if slices.ContainsFunc(w.Kinds[a].Links, func(c definitions.LinkCount) bool { return c.Name == name }) {
			return true
		}
	}
	return false
}

// isIDValue reports whether a resolved schema's values can go in an id: they
// must be text or whole numbers, judged by the schema's type or by the
// values it lists.
func isIDValue(s definitions.Schema) bool {
	if s.Type != "" {
		return s.Type == string(definitions.ValueString) || s.Type == string(definitions.ValueInteger)
	}
	vals := slices.Clone(s.Enum)
	if s.Const != nil {
		vals = append(vals, *s.Const)
	}
	return len(vals) > 0 && !slices.ContainsFunc(vals, func(v definitions.Value) bool {
		return v.Kind != definitions.ValueString && v.Kind != definitions.ValueInteger
	})
}
