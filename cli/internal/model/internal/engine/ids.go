// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/value"
	"github.com/openfjord/of-lang/cli/internal/model/internal/world"
)

// idViolations reports each thing whose id does not follow its kind's id
// form (KD23), once the derivatives have run. A thing of several kinds
// follows the form of the narrowest kind that states one; if two kinds that
// do not extend each other both state a form, both forms apply.
func idViolations(w lang.World, g Graph) []Violation {
	var out []Violation
	for _, id := range g.Nodes {
		for _, owner := range idOwners(w, g.Kinds[id]) {
			form := *w.Kinds[owner].ID
			want, ok := expectedID(w, g, id, owner, form)
			if !ok || want == id {
				continue
			}
			out = append(out, Violation{
				Constraint: lang.QName{Pkg: owner.Pkg, Name: owner.Name + IDSuffix},
				Pos:        form.Pos,
				Bindings:   []Binding{{Var: "$thing", ID: id}},
				Message:    fmt.Sprintf("the id of %s must be %s, from the form %q of %s", id, want, form.Text, owner.Name),
			})
		}
	}
	return out
}

// idOwners returns the kinds whose id form applies to a thing that has these
// kinds: for each kind, the nearest kind that states an id, leaving out any
// such kind that another one of them extends.
func idOwners(w lang.World, kinds []lang.QName) []lang.QName {
	var owners []lang.QName
	for _, k := range kinds {
		if _, owner, ok := world.IDOf(w, k); ok && !slices.Contains(owners, owner) {
			owners = append(owners, owner)
		}
	}
	return slices.DeleteFunc(slices.Clone(owners), func(o lang.QName) bool {
		return slices.ContainsFunc(owners, func(other lang.QName) bool {
			return other != o && slices.Contains(world.Ancestors(w, other), o)
		})
	})
}

// expectedID fills in a form for one thing. It returns false if a part has
// no single value, because a field is missing or a link is not there exactly
// once; the field and count checks already report those.
func expectedID(w lang.World, g Graph, id string, owner lang.QName, form lang.IDForm) (string, bool) {
	var b strings.Builder
	for _, s := range form.Segments {
		if s.Part == "" {
			b.WriteString(s.Text)
			continue
		}
		if v, ok := g.Fields[id][s.Part]; ok {
			b.WriteString(value.Format(v))
			continue
		}
		c, ok := world.IDLink(w, owner, s.Part)
		if !ok {
			return "", false
		}
		others := g.out[id][c.Link]
		if c.Inverted {
			others = g.in[id][c.Link]
		}
		if len(others) != 1 {
			return "", false
		}
		b.WriteString(others[0])
	}
	return b.String(), true
}
