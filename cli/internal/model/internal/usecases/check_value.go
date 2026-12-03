// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"fmt"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/names"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/value"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/world"
	"go.yaml.in/yaml/v3"
)

// CheckValueArgs names a value type, and a value as the user wrote it.
type CheckValueArgs struct {
	// Package is the package to work on.
	Package   definitions.Package
	ValueType string
	Text      string
}

// CheckValueResult reports whether a value belongs to a value type. Reasons is
// empty when it does.
type CheckValueResult struct {
	ValueType   string
	Value       definitions.Value
	Reasons     []string
	Diagnostics []definitions.Diagnostic
}

// CheckValue reports whether a value belongs to a value type and, if it does
// not, what the value type requires.
func CheckValue(ctx context.Context, deps definitions.Dependencies, args CheckValueArgs) (CheckValueResult, error) {
	pr, ds, err := setup.Prepare(ctx, deps, args.Package)
	if err != nil || len(ds) > 0 {
		return CheckValueResult{Diagnostics: ds}, err
	}
	w := pr.Loaded.World
	ref, err := names.Find(w, args.ValueType, definitions.SortValueType)
	if err != nil {
		return CheckValueResult{}, err
	}
	s := world.ResolveSchema(w, w.ValueTypes[ref.Q].Schema)
	v, err := parseValue(s, args.Text)
	if err != nil {
		return CheckValueResult{}, err
	}
	c := CheckValueResult{ValueType: args.ValueType, Value: v}
	if len(value.Validate(w, s, v)) > 0 {
		c.Reasons = listRequirements(w, s, v)
	}
	return c, nil
}

// parseValue reads a value as the user wrote it. For a string value type,
// the text is taken as the string even when YAML would read it as a number.
func parseValue(s definitions.Schema, text string) (definitions.Value, error) {
	if t, ok := world.DetectType(s); ok && t.Builtin == "string" {
		return value.MakeText(text), nil
	}
	var n yaml.Node
	if err := yaml.Unmarshal([]byte(text), &n); err != nil || len(n.Content) == 0 {
		return value.MakeText(text), nil // text that is not YAML is a string
	}
	var ds []definitions.Diagnostic
	v, ok := load.ReadValue("command line", n.Content[0], &ds)
	if !ok {
		return definitions.Value{}, fmt.Errorf("%s is not a value", text)
	}
	return v, nil
}

// listRequirements returns, for each schema keyword that a value breaks, what
// the value must be.
func listRequirements(w definitions.World, s definitions.Schema, v definitions.Value) []string {
	breaks := func(one definitions.Schema) bool { return len(value.Validate(w, one, v)) > 0 }
	var out []string
	if s.Type != "" && breaks(definitions.Schema{Type: s.Type}) {
		return []string{"it must be " + names.AddArticle(s.Type)}
	}
	if len(s.Enum) > 0 && breaks(definitions.Schema{Enum: s.Enum}) {
		vals := make([]string, 0, len(s.Enum))
		for _, e := range s.Enum {
			vals = append(vals, e.String())
		}
		out = append(out, "it must be one of "+strings.Join(vals, ", "))
	}
	if s.Const != nil && breaks(definitions.Schema{Const: s.Const}) {
		out = append(out, "it must be "+s.Const.String())
	}
	if s.Pattern != "" && breaks(definitions.Schema{Pattern: s.Pattern}) {
		out = append(out, "it must match "+s.Pattern)
	}
	if s.Format != "" && breaks(definitions.Schema{Format: s.Format}) {
		out = append(out, "it must be "+names.AddArticle(s.Format))
	}
	if s.MinLength != nil && breaks(definitions.Schema{MinLength: s.MinLength}) {
		out = append(out, fmt.Sprintf("it must have at least %d characters", *s.MinLength))
	}
	if s.MaxLength != nil && breaks(definitions.Schema{MaxLength: s.MaxLength}) {
		out = append(out, fmt.Sprintf("it must have at most %d characters", *s.MaxLength))
	}
	if s.Minimum != nil && breaks(definitions.Schema{Minimum: s.Minimum}) {
		out = append(out, "it must be at least "+s.Minimum.RatString())
	}
	if s.Maximum != nil && breaks(definitions.Schema{Maximum: s.Maximum}) {
		out = append(out, "it must be at most "+s.Maximum.RatString())
	}
	if len(out) == 0 {
		// For items, parts and oneOf, use what Validate reports.
		out = value.Validate(w, s, v)
	}
	return out
}
