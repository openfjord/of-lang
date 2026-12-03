// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/value"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/world"
)

// findIDViolations reports each thing whose id does not follow its kind's id
// form (KD23), once the derivatives have run. A thing of several kinds
// follows the form of the narrowest kind that states one; if two kinds that
// do not extend each other both state a form, both forms apply.
func findIDViolations(w definitions.World, g definitions.Graph) []definitions.Violation {
	var out []definitions.Violation
	for _, id := range g.Nodes {
		for _, owner := range findIDOwners(w, g.Kinds[id]) {
			form := *w.Kinds[owner].ID
			want, ok := buildExpectedID(w, g, id, owner, form)
			if !ok || want == id {
				continue
			}
			out = append(out, definitions.Violation{
				Constraint: definitions.QName{Pkg: owner.Pkg, Name: owner.Name + IDSuffix},
				Pos:        form.Pos,
				Bindings:   []definitions.Binding{{Var: "$thing", ID: id}},
				Message:    fmt.Sprintf("the id of %s must be %s, from the form %q of %s", id, want, form.Text, owner.Name),
			})
		}
	}
	return out
}

// findIDOwners returns the kinds whose id form applies to a thing that has
// these kinds: for each kind, the nearest kind that states an id, leaving out
// any such kind that another one of them extends.
func findIDOwners(w definitions.World, kinds []definitions.QName) []definitions.QName {
	var owners []definitions.QName
	for _, k := range kinds {
		if _, owner, ok := world.FindIDForm(w, k); ok && !slices.Contains(owners, owner) {
			owners = append(owners, owner)
		}
	}
	return slices.DeleteFunc(slices.Clone(owners), func(o definitions.QName) bool {
		return slices.ContainsFunc(owners, func(other definitions.QName) bool {
			return other != o && slices.Contains(world.ListAncestors(w, other), o)
		})
	})
}

// buildExpectedID fills in a form for one thing. It returns false if a part has
// no single value, because a field is missing or a link is not there exactly
// once; the field and count checks already report those.
func buildExpectedID(w definitions.World, g definitions.Graph, id string, owner definitions.QName, form definitions.IDForm) (string, bool) {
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
		c, ok := world.FindIDLink(w, owner, s.Part)
		if !ok {
			return "", false
		}
		others := g.Out[id][c.Link]
		if c.Inverted {
			others = g.In[id][c.Link]
		}
		if len(others) != 1 {
			return "", false
		}
		b.WriteString(others[0])
	}
	return b.String(), true
}
