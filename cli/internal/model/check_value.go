// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/load"
	"github.com/openfjord/of-lang/cli/internal/model/value"
	"github.com/openfjord/of-lang/cli/internal/model/world"
)

// CheckValueParams names a value type, and a value as the user wrote it.
type CheckValueParams struct {
	ValueType  string
	Text       string
	SearchDirs []string
}

// CheckValue tells whether a value is a value of a value type, and what it
// must be when it is not.
func CheckValue(_ context.Context, deps Dependencies, p CheckValueParams) (ValueCheck, []diag.Diagnostic, error) {
	pr, ds, err := prepareHere(deps, p.SearchDirs)
	if err != nil || len(ds) > 0 {
		return ValueCheck{}, ds, err
	}
	w := pr.loaded.World
	ref, err := find(w, p.ValueType, lang.SortValueType)
	if err != nil {
		return ValueCheck{}, nil, err
	}
	s := world.Resolved(w, w.ValueTypes[ref.Q].Schema)
	v, err := parseValue(s, p.Text)
	if err != nil {
		return ValueCheck{}, nil, err
	}
	c := ValueCheck{ValueType: p.ValueType, Value: v}
	if len(value.Validate(w, s, v)) > 0 {
		c.Reasons = mustText(w, s, v)
	}
	return c, nil, nil
}

// parseValue reads a value as the user wrote it. For a value type of
// strings, the text is the string, even when YAML reads it as a number.
func parseValue(s lang.Schema, text string) (lang.Value, error) {
	if t, ok := world.TypeOf(s); ok && t.Builtin == "string" {
		return value.Text(text), nil
	}
	var n yaml.Node
	if err := yaml.Unmarshal([]byte(text), &n); err != nil || len(n.Content) == 0 {
		return value.Text(text), nil // text that is not YAML is a string
	}
	var ds []diag.Diagnostic
	v, ok := load.Value("command line", n.Content[0], &ds)
	if !ok {
		return lang.Value{}, fmt.Errorf("%s is not a value", text)
	}
	return v, nil
}

// mustText tells, for each keyword of a schema that a value breaks, what the
// value must be.
func mustText(w lang.World, s lang.Schema, v lang.Value) []string {
	breaks := func(one lang.Schema) bool { return len(value.Validate(w, one, v)) > 0 }
	var out []string
	if s.Type != "" && breaks(lang.Schema{Type: s.Type}) {
		return []string{"it must be " + Article(s.Type)}
	}
	if len(s.Enum) > 0 && breaks(lang.Schema{Enum: s.Enum}) {
		vals := make([]string, 0, len(s.Enum))
		for _, e := range s.Enum {
			vals = append(vals, value.Format(e))
		}
		out = append(out, "it must be one of "+strings.Join(vals, ", "))
	}
	if s.Const != nil && breaks(lang.Schema{Const: s.Const}) {
		out = append(out, "it must be "+value.Format(*s.Const))
	}
	if s.Pattern != "" && breaks(lang.Schema{Pattern: s.Pattern}) {
		out = append(out, "it must match "+s.Pattern)
	}
	if s.Format != "" && breaks(lang.Schema{Format: s.Format}) {
		out = append(out, "it must be "+Article(s.Format))
	}
	if s.MinLength != nil && breaks(lang.Schema{MinLength: s.MinLength}) {
		out = append(out, fmt.Sprintf("it must have at least %d characters", *s.MinLength))
	}
	if s.MaxLength != nil && breaks(lang.Schema{MaxLength: s.MaxLength}) {
		out = append(out, fmt.Sprintf("it must have at most %d characters", *s.MaxLength))
	}
	if s.Minimum != nil && breaks(lang.Schema{Minimum: s.Minimum}) {
		out = append(out, "it must be at least "+s.Minimum.RatString())
	}
	if s.Maximum != nil && breaks(lang.Schema{Maximum: s.Maximum}) {
		out = append(out, "it must be at most "+s.Maximum.RatString())
	}
	if len(out) == 0 {
		// Items, parts and oneOf: what Validate says.
		out = value.Validate(w, s, v)
	}
	return out
}
