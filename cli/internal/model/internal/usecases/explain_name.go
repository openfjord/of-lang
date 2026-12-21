// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"fmt"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/names"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/world"
)

// ExplainNameArgs names one kind, value type, action or actor.
type ExplainNameArgs struct {
	// Package is the package to work on.
	Package definitions.Package
	Name    string
}

// ExplainNameResult is one kind, value type, action or actor; Sort says
// which field holds it.
type ExplainNameResult struct {
	Sort        definitions.Sort
	Kind        definitions.KindInfo
	ValueType   definitions.ValueTypeInfo
	Action      definitions.ActionInfo
	Actor       definitions.ActorInfo
	Diagnostics []definitions.Diagnostic
}

// ExplainName describes one kind, value type, action or actor, defined in the package
// or in one of its dependencies.
func ExplainName(deps definitions.Dependencies, ctx context.Context, args ExplainNameArgs) (ExplainNameResult, error) {
	pr, ds, err := setup.Prepare(deps, ctx, args.Package)
	if err != nil || len(ds) > 0 {
		return ExplainNameResult{Diagnostics: ds}, err
	}
	w := pr.Loaded.World
	ref, err := names.Find(w, args.Name, definitions.SortKind, definitions.SortValueType, definitions.SortAction, definitions.SortActor)
	if err != nil {
		return ExplainNameResult{}, err
	}
	switch ref.Sort {
	case definitions.SortKind:
		return ExplainNameResult{Sort: ref.Sort, Kind: describeKind(w, w.Kinds[ref.Q])}, nil
	case definitions.SortAction:
		return ExplainNameResult{Sort: ref.Sort, Action: describeAction(w.Actions[ref.Q])}, nil
	case definitions.SortActor:
		return ExplainNameResult{Sort: ref.Sort, Actor: describeActor(w, w.Actors[ref.Q])}, nil
	default:
		return ExplainNameResult{Sort: ref.Sort, ValueType: describeValueType(w, w.ValueTypes[ref.Q])}, nil
	}
}

func describeKind(w definitions.World, k definitions.Kind) definitions.KindInfo {
	info := definitions.KindInfo{
		Name: k.Q.Name, Definition: k.Definition, Examples: k.Examples, NotExamples: k.NotExamples,
	}
	if k.Extends != nil {
		info.Extends = k.Extends.Name
	}
	for _, l := range k.OneOf {
		info.OneOf = append(info.OneOf, l.Name)
	}
	if form, owner, ok := world.FindIDForm(w, k.Q); ok {
		info.ID = form.Text
		if owner != k.Q {
			info.IDFrom = owner.Name
		}
	}
	for _, f := range world.ListFields(w, k.Q) {
		info.Fields = append(info.Fields, definitions.FieldInfo{Name: f.Name, Type: describeFieldType(f.Schema), Optional: f.Optional, Default: f.Schema.Default})
	}
	for _, c := range k.Links {
		info.Links = append(info.Links, definitions.CountInfo{Link: c.Name, Count: lang.CountText(c), Sentence: describeCount(w, k.Q, c)})
	}
	return info
}

// describeFieldType returns the name explain gives a field's type: its value
// type, its built-in type, or the type of the values it lists.
func describeFieldType(s definitions.Schema) string {
	switch {
	case s.HasRef:
		return s.Ref.Name
	case s.Type != "":
		return s.Type
	}
	if t, ok := world.DetectType(s); ok {
		return world.FormatType(t)
	}
	return "any"
}

// describeCount reads a count's link as a sentence about a thing of each
// kind: "a Loan is borrowed by a Member".
func describeCount(w definitions.World, near definitions.QName, c definitions.LinkCount) string {
	_, far := world.FindLinkEnds(w, c.Link, c.Inverted)
	from, to := names.AddArticle(near.Name), names.AddArticle(far.Name)
	if c.Inverted {
		from, to = to, from
	}
	return world.RenderReads(w, c.Link, from, to)
}

func describeValueType(w definitions.World, vt definitions.ValueType) definitions.ValueTypeInfo {
	return definitions.ValueTypeInfo{
		Name: vt.Q.Name, Definition: vt.Definition, Limits: listLimits(world.ResolveSchema(w, vt.Schema)),
		Examples: listValues(vt.Examples), NotExamples: listValues(vt.NotExamples),
	}
}

func listValues(es []definitions.ExampleValue) []definitions.Value {
	out := make([]definitions.Value, 0, len(es))
	for _, e := range es {
		out = append(out, e.Value)
	}
	return out
}

// listLimits returns what a schema allows, one row for each keyword that limits
// it.
func listLimits(s definitions.Schema) []definitions.Limit {
	var out []definitions.Limit
	if s.Type != "" && len(s.Enum) == 0 && s.Const == nil {
		out = append(out, definitions.Limit{Key: "type", Text: s.Type})
	}
	if len(s.Enum) > 0 {
		vals := make([]string, 0, len(s.Enum))
		for _, v := range s.Enum {
			vals = append(vals, v.String())
		}
		out = append(out, definitions.Limit{Key: "one of", Text: strings.Join(vals, ", ")})
	}
	if s.Const != nil {
		out = append(out, definitions.Limit{Key: "is", Text: s.Const.String()})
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
		out = append(out, definitions.Limit{Key: "default", Text: s.Default.String()})
	}
	return out
}

func describeAction(a definitions.Action) definitions.ActionInfo {
	info := definitions.ActionInfo{
		Name: a.Q.Name, Definition: a.Definition, Target: a.Target.Name,
		Takes: []string{}, Actors: []string{}, Examples: a.Examples, NotExamples: a.NotExamples,
	}
	for _, t := range a.Takes {
		info.Takes = append(info.Takes, t.Name)
	}
	for _, b := range a.Actors {
		info.Actors = append(info.Actors, b.Actor.Name)
	}
	return info
}

func describeActor(w definitions.World, a definitions.Actor) definitions.ActorInfo {
	info := definitions.ActorInfo{Name: a.Q.Name}
	for _, c := range a.Links {
		info.Links = append(info.Links, definitions.CountInfo{Link: c.Name, Count: lang.CountText(c), Sentence: describeCount(w, a.Q, c)})
	}
	return info
}
