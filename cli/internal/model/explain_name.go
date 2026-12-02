// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/check"
	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/value"
	"github.com/openfjord/of-lang/cli/internal/model/world"
)

// ExplainNameParams names one kind, value type or action.
type ExplainNameParams struct {
	Name       string
	SearchDirs []string
}

// ExplainName tells about one kind, value type or action of the package or
// its dependencies.
func ExplainName(_ context.Context, deps Dependencies, p ExplainNameParams) (Explained, []diag.Diagnostic, error) {
	pr, ds, err := prepareHere(deps, p.SearchDirs)
	if err != nil || len(ds) > 0 {
		return Explained{}, ds, err
	}
	w := pr.loaded.World
	ref, err := find(w, p.Name, lang.SortKind, lang.SortValueType, lang.SortAction)
	if err != nil {
		return Explained{}, nil, err
	}
	switch ref.Sort {
	case lang.SortKind:
		return Explained{Sort: ref.Sort, Kind: kindInfo(w, w.Kinds[ref.Q])}, nil, nil
	case lang.SortAction:
		return Explained{Sort: ref.Sort, Action: actionInfo(w.Actions[ref.Q])}, nil, nil
	default:
		return Explained{Sort: ref.Sort, ValueType: valueTypeInfo(w, w.ValueTypes[ref.Q])}, nil, nil
	}
}

func kindInfo(w lang.World, k lang.Kind) KindInfo {
	info := KindInfo{
		Name: k.Q.Name, Definition: k.Definition, Examples: k.Examples, NotExamples: k.NotExamples,
		Identity: check.IsIdentity(w, k.Q), IsIdentity: k.Q == lang.IdentityKind,
	}
	if k.Extends != nil {
		info.Extends = k.Extends.Name
	}
	for _, l := range k.OneOf {
		info.OneOf = append(info.OneOf, l.Name)
	}
	if form, owner, ok := world.IDOf(w, k.Q); ok {
		info.ID = form.Text
		if owner != k.Q {
			info.IDFrom = owner.Name
		}
	}
	for _, f := range world.Fields(w, k.Q) {
		info.Fields = append(info.Fields, FieldInfo{Name: f.Name, Type: fieldType(f.Schema), Optional: f.Optional, Default: f.Schema.Default})
	}
	for _, c := range k.Links {
		info.Links = append(info.Links, CountInfo{Link: c.Name, Count: c.Text(), Sentence: countSentence(w, k, c)})
	}
	return info
}

// fieldType is how explain names the type of a field: its value type, its
// built-in type, or the type of the values that it lists.
func fieldType(s lang.Schema) string {
	switch {
	case s.HasRef:
		return s.Ref.Name
	case s.Type != "":
		return s.Type
	}
	if t, ok := world.TypeOf(s); ok {
		return world.TypeText(t)
	}
	return "any"
}

// countSentence reads a count's link with a thing of each kind: "a Loan is
// borrowed by a Member".
func countSentence(w lang.World, k lang.Kind, c lang.LinkCount) string {
	_, far := world.LinkEnds(w, c.Link, c.Inverted)
	from, to := Article(k.Q.Name), Article(far.Name)
	if c.Inverted {
		from, to = to, from
	}
	return world.Reads(w, c.Link, from, to)
}

func valueTypeInfo(w lang.World, vt lang.ValueType) ValueTypeInfo {
	return ValueTypeInfo{Name: vt.Q.Name, Definition: vt.Definition, Limits: limits(world.Resolved(w, vt.Schema))}
}

// limits tells what a schema allows, one row for each keyword that limits
// it.
func limits(s lang.Schema) []Limit {
	var out []Limit
	if s.Type != "" && len(s.Enum) == 0 && s.Const == nil {
		out = append(out, Limit{"type", s.Type})
	}
	if len(s.Enum) > 0 {
		vals := make([]string, 0, len(s.Enum))
		for _, v := range s.Enum {
			vals = append(vals, value.Format(v))
		}
		out = append(out, Limit{"one of", strings.Join(vals, ", ")})
	}
	if s.Const != nil {
		out = append(out, Limit{"is", value.Format(*s.Const)})
	}
	if s.Pattern != "" {
		out = append(out, Limit{"pattern", s.Pattern})
	}
	if s.Format != "" {
		out = append(out, Limit{"format", s.Format})
	}
	if s.MinLength != nil {
		out = append(out, Limit{"length", fmt.Sprintf("at least %d characters", *s.MinLength)})
	}
	if s.MaxLength != nil {
		out = append(out, Limit{"length", fmt.Sprintf("at most %d characters", *s.MaxLength)})
	}
	if s.Minimum != nil {
		out = append(out, Limit{"minimum", s.Minimum.RatString()})
	}
	if s.Maximum != nil {
		out = append(out, Limit{"maximum", s.Maximum.RatString()})
	}
	if s.Default != nil {
		out = append(out, Limit{"default", value.Format(*s.Default)})
	}
	return out
}

func actionInfo(a lang.Action) ActionInfo {
	info := ActionInfo{
		Name: a.Q.Name, Definition: a.Definition, ActsOn: a.ActsOn.Name,
		Takes: []string{}, By: []string{}, Examples: a.Examples, NotExamples: a.NotExamples,
	}
	for _, t := range a.Takes {
		info.Takes = append(info.Takes, t.Name)
	}
	for _, b := range a.By {
		info.By = append(info.By, b.Kind.Name)
	}
	return info
}
