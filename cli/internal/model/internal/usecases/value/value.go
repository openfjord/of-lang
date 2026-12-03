// SPDX-License-Identifier: Apache-2.0

// Package value compares literal values, renders them, and checks them
// against the language's subset of JSON Schema.
package value

import (
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

// MakeText makes a string value. A thing's id is compared as one.
func MakeText(s string) definitions.Value {
	return definitions.Value{Kind: definitions.ValueString, Text: s}
}

// MakeInteger makes an integer value.
func MakeInteger(n int) definitions.Value {
	return definitions.Value{Kind: definitions.ValueInteger, Num: big.NewRat(int64(n), 1), Text: fmt.Sprint(n)}
}

// Format renders a value the way it would be written in YAML.
func Format(v definitions.Value) string {
	switch v.Kind {
	case definitions.ValueString:
		return v.Text
	case definitions.ValueInteger, definitions.ValueNumber:
		if v.Text != "" {
			return v.Text
		}
		if v.Num.IsInt() {
			return v.Num.Num().String()
		}
		return strings.TrimRight(v.Num.FloatString(20), "0")
	case definitions.ValueBoolean:
		return fmt.Sprint(v.Bool)
	case definitions.ValueArray:
		parts := make([]string, 0, len(v.Items))
		for _, it := range v.Items {
			parts = append(parts, Format(it))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case definitions.ValueObject:
		keys := make([]string, 0, len(v.Props))
		for k := range v.Props {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, k+": "+Format(v.Props[k]))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	default:
		return ""
	}
}

// ConvertToPlain turns a value into plain Go data for JSON output.
func ConvertToPlain(v definitions.Value) any {
	switch v.Kind {
	case definitions.ValueString:
		return v.Text
	case definitions.ValueInteger, definitions.ValueNumber:
		return Format(v)
	case definitions.ValueBoolean:
		return v.Bool
	case definitions.ValueArray:
		out := make([]any, 0, len(v.Items))
		for _, it := range v.Items {
			out = append(out, ConvertToPlain(it))
		}
		return out
	case definitions.ValueObject:
		out := make(map[string]any, len(v.Props))
		for k, p := range v.Props {
			out[k] = ConvertToPlain(p)
		}
		return out
	default:
		return nil
	}
}

func isNumber(v definitions.Value) bool {
	return v.Kind == definitions.ValueInteger || v.Kind == definitions.ValueNumber
}

// IsEqual reports whether two values are the same. Integers and numbers
// compare by value.
func IsEqual(a, b definitions.Value) bool {
	if isNumber(a) && isNumber(b) {
		return a.Num.Cmp(b.Num) == 0
	}
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case definitions.ValueString:
		return a.Text == b.Text
	case definitions.ValueBoolean:
		return a.Bool == b.Bool
	case definitions.ValueArray:
		return slices.EqualFunc(a.Items, b.Items, IsEqual)
	case definitions.ValueObject:
		if len(a.Props) != len(b.Props) {
			return false
		}
		for k, av := range a.Props {
			bv, ok := b.Props[k]
			if !ok || !IsEqual(av, bv) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// HasSameType reports whether two values have the same type, which a comparison
// between them needs in order to hold. Integers and numbers count as one
// type.
func HasSameType(a, b definitions.Value) bool {
	return isNumber(a) && isNumber(b) || a.Kind == b.Kind
}

// Compare orders two numbers or two strings; dates in ISO form order
// correctly as strings. ok is false for values that have no order.
func Compare(a, b definitions.Value) (int, bool) {
	switch {
	case isNumber(a) && isNumber(b):
		return a.Num.Cmp(b.Num), true
	case a.Kind == definitions.ValueString && b.Kind == definitions.ValueString:
		return strings.Compare(a.Text, b.Text), true
	default:
		return 0, false
	}
}

var durationPattern = regexp.MustCompile(`^P(\d+Y)?(\d+M)?(\d+W)?(\d+D)?(T(\d+H)?(\d+M)?(\d+(\.\d+)?S)?)?$`)

// Validate checks a value against a schema and returns what is wrong with it.
func Validate(w definitions.World, s definitions.Schema, v definitions.Value) []string {
	var errs []string
	if s.HasRef {
		if vt, ok := w.ValueTypes[s.Ref]; ok {
			for _, e := range Validate(w, vt.Schema, v) {
				errs = append(errs, e+" (from "+s.Ref.Name+")")
			}
		}
	}
	if s.Type != "" && !hasType(s.Type, v) {
		return append(errs, fmt.Sprintf("%s is not of type %s", Format(v), s.Type))
	}
	if len(s.Enum) > 0 && !slices.ContainsFunc(s.Enum, func(e definitions.Value) bool { return IsEqual(e, v) }) {
		allowed := make([]string, 0, len(s.Enum))
		for _, e := range s.Enum {
			allowed = append(allowed, Format(e))
		}
		errs = append(errs, fmt.Sprintf("%s is not one of %s", Format(v), strings.Join(allowed, ", ")))
	}
	if s.Const != nil && !IsEqual(*s.Const, v) {
		errs = append(errs, fmt.Sprintf("%s must be %s", Format(v), Format(*s.Const)))
	}
	if v.Kind == definitions.ValueString {
		errs = append(errs, validateString(s, v.Text)...)
	}
	if isNumber(v) {
		if s.Minimum != nil && v.Num.Cmp(s.Minimum) < 0 {
			errs = append(errs, fmt.Sprintf("%s is below the minimum %s", Format(v), s.Minimum.RatString()))
		}
		if s.Maximum != nil && v.Num.Cmp(s.Maximum) > 0 {
			errs = append(errs, fmt.Sprintf("%s is above the maximum %s", Format(v), s.Maximum.RatString()))
		}
	}
	if v.Kind == definitions.ValueArray && s.Items != nil {
		for i, it := range v.Items {
			for _, e := range Validate(w, *s.Items, it) {
				errs = append(errs, fmt.Sprintf("item %d: %s", i+1, e))
			}
		}
	}
	if v.Kind == definitions.ValueObject && len(s.Properties) > 0 {
		errs = append(errs, validateObject(w, s.Properties, v)...)
	}
	if len(s.OneOf) > 0 {
		n := 0
		for _, c := range s.OneOf {
			if len(Validate(w, c, v)) == 0 {
				n++
			}
		}
		if n != 1 {
			errs = append(errs, fmt.Sprintf("%s matches %d choices of oneOf, not exactly one", Format(v), n))
		}
	}
	return errs
}

func validateString(s definitions.Schema, text string) []string {
	var errs []string
	n := utf8.RuneCountInString(text)
	if s.MinLength != nil && n < *s.MinLength {
		errs = append(errs, fmt.Sprintf("%q is shorter than %d characters", text, *s.MinLength))
	}
	if s.MaxLength != nil && n > *s.MaxLength {
		errs = append(errs, fmt.Sprintf("%q is longer than %d characters", text, *s.MaxLength))
	}
	if s.Pattern != "" {
		if re, err := regexp.Compile(s.Pattern); err == nil && !re.MatchString(text) {
			errs = append(errs, fmt.Sprintf("%q does not match %s", text, s.Pattern))
		}
	}
	if s.Format != "" && !hasFormat(s.Format, text) {
		errs = append(errs, fmt.Sprintf("%q is not a %s", text, s.Format))
	}
	return errs
}

func validateObject(w definitions.World, props []definitions.Field, v definitions.Value) []string {
	var errs []string
	for _, p := range props {
		pv, ok := v.Props[p.Name]
		if !ok {
			if !p.Optional && p.Schema.Default == nil {
				errs = append(errs, fmt.Sprintf("%s is missing", p.Name))
			}
			continue
		}
		for _, e := range Validate(w, p.Schema, pv) {
			errs = append(errs, p.Name+": "+e)
		}
	}
	for k := range v.Props {
		if !slices.ContainsFunc(props, func(f definitions.Field) bool { return f.Name == k }) {
			errs = append(errs, fmt.Sprintf("%s is not a listed part", k))
		}
	}
	slices.Sort(errs)
	return errs
}

func hasType(t string, v definitions.Value) bool {
	switch t {
	case "string":
		return v.Kind == definitions.ValueString
	case "integer":
		return isNumber(v) && v.Num.IsInt()
	case "number":
		return isNumber(v)
	case "boolean":
		return v.Kind == definitions.ValueBoolean
	case "array":
		return v.Kind == definitions.ValueArray
	case "object":
		return v.Kind == definitions.ValueObject
	default:
		return false
	}
}

func hasFormat(format, text string) bool {
	switch format {
	case "date":
		_, err := time.Parse(time.DateOnly, text)
		return err == nil
	case "date-time":
		_, err := time.Parse(time.RFC3339, text)
		return err == nil
	case "duration":
		return text != "P" && !strings.HasSuffix(text, "T") && durationPattern.MatchString(text)
	case "uri":
		u, err := url.Parse(text)
		return err == nil && u.Scheme != "" && (u.Host != "" || u.Opaque != "")
	default:
		return true
	}
}
