// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"fmt"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"

	"github.com/openfjord/of-lang/cli/internal/model/internal/check"
	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/value"
	"github.com/openfjord/of-lang/cli/internal/model/internal/world"
)

func explainName(ctx context.Context, deps definitions.Dependencies, args definitions.ExplainNameArgs) (definitions.Explained, []diag.Diagnostic, error) {
	pr, ds, err := prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return definitions.Explained{}, ds, err
	}
	w := pr.loaded.World
	ref, err := find(w, args.Name, lang.SortKind, lang.SortValueType, lang.SortAction)
	if err != nil {
		return definitions.Explained{}, nil, err
	}
	switch ref.Sort {
	case lang.SortKind:
		return definitions.Explained{Sort: ref.Sort, Kind: kindInfo(w, w.Kinds[ref.Q])}, nil, nil
	case lang.SortAction:
		return definitions.Explained{Sort: ref.Sort, Action: actionInfo(w.Actions[ref.Q])}, nil, nil
	default:
		return definitions.Explained{Sort: ref.Sort, ValueType: valueTypeInfo(w, w.ValueTypes[ref.Q])}, nil, nil
	}
}

func kindInfo(w lang.World, k lang.Kind) definitions.KindInfo {
	info := definitions.KindInfo{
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
		info.Fields = append(info.Fields, definitions.FieldInfo{Name: f.Name, Type: fieldType(f.Schema), Optional: f.Optional, Default: f.Schema.Default})
	}
	for _, c := range k.Links {
		info.Links = append(info.Links, definitions.CountInfo{Link: c.Name, Count: c.Text(), Sentence: countSentence(w, k, c)})
	}
	return info
}

// fieldType returns the name explain gives a field's type: its value type,
// its built-in type, or the type of the values it lists.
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

// countSentence reads a count's link as a sentence about a thing of each
// kind: "a Loan is borrowed by a Member".
func countSentence(w lang.World, k lang.Kind, c lang.LinkCount) string {
	_, far := world.LinkEnds(w, c.Link, c.Inverted)
	from, to := Article(k.Q.Name), Article(far.Name)
	if c.Inverted {
		from, to = to, from
	}
	return world.Reads(w, c.Link, from, to)
}

func valueTypeInfo(w lang.World, vt lang.ValueType) definitions.ValueTypeInfo {
	return definitions.ValueTypeInfo{Name: vt.Q.Name, Definition: vt.Definition, Limits: limits(world.Resolved(w, vt.Schema))}
}

// limits returns what a schema allows, one row for each keyword that limits
// it.
func limits(s lang.Schema) []definitions.Limit {
	var out []definitions.Limit
	if s.Type != "" && len(s.Enum) == 0 && s.Const == nil {
		out = append(out, definitions.Limit{Key: "type", Text: s.Type})
	}
	if len(s.Enum) > 0 {
		vals := make([]string, 0, len(s.Enum))
		for _, v := range s.Enum {
			vals = append(vals, value.Format(v))
		}
		out = append(out, definitions.Limit{Key: "one of", Text: strings.Join(vals, ", ")})
	}
	if s.Const != nil {
		out = append(out, definitions.Limit{Key: "is", Text: value.Format(*s.Const)})
	}
	if s.Pattern != "" {
		out = append(out, definitions.Limit{Key: "pattern", Text: s.Pattern})
	}
	if s.Format != "" {
		out = append(out, definitions.Limit{Key: "format", Text: s.Format})
	}
	if s.MinLength != nil {
		out = append(out, definitions.Limit{Key: "length", Text: fmt.Sprintf("at least %d characters", *s.MinLength)})
	}
	if s.MaxLength != nil {
		out = append(out, definitions.Limit{Key: "length", Text: fmt.Sprintf("at most %d characters", *s.MaxLength)})
	}
	if s.Minimum != nil {
		out = append(out, definitions.Limit{Key: "minimum", Text: s.Minimum.RatString()})
	}
	if s.Maximum != nil {
		out = append(out, definitions.Limit{Key: "maximum", Text: s.Maximum.RatString()})
	}
	if s.Default != nil {
		out = append(out, definitions.Limit{Key: "default", Text: value.Format(*s.Default)})
	}
	return out
}

func actionInfo(a lang.Action) definitions.ActionInfo {
	info := definitions.ActionInfo{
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
