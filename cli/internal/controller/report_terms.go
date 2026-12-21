// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"fmt"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model"
)

func (r reporter) printMadePackage(pkg string) error {
	if r.json {
		return writeJSON(r.out, map[string]any{"package": pkg, "made": []string{"package.of.yaml", "defs/", "tests/"}})
	}
	return writeLines(r.out, []string{"made package.of.yaml, README.md, defs/ and tests/"})
}

func (r reporter) printKinds(kinds []model.KindSummary) error {
	if r.json {
		out := []map[string]string{}
		for _, k := range kinds {
			out = append(out, map[string]string{"name": k.Name, "definition": k.Definition})
		}
		return writeJSON(r.out, map[string]any{"kinds": out})
	}
	if len(kinds) == 0 {
		return writeLines(r.out, []string{"no kinds yet"})
	}
	rows := make([][]string, 0, len(kinds))
	for _, k := range kinds {
		rows = append(rows, []string{k.Name, strings.TrimSpace(k.Definition)})
	}
	return writeLines(r.out, alignRows(rows, 3))
}

type jsonKindNode struct {
	Name     string         `json:"name"`
	Extended []jsonKindNode `json:"extendedBy,omitzero"`
}

func encodeKindNode(n model.KindNode) jsonKindNode {
	j := jsonKindNode{Name: n.Name}
	for _, c := range n.ExtendedBy {
		j.Extended = append(j.Extended, encodeKindNode(c))
	}
	return j
}

func (r reporter) printKindTree(tree model.BuildKindTreeResult) error {
	if r.json {
		out := struct {
			Kinds  []jsonKindNode      `json:"kinds"`
			Unions map[string][]string `json:"unions"`
		}{Kinds: []jsonKindNode{}, Unions: map[string][]string{}}
		for _, n := range tree.Roots {
			out.Kinds = append(out.Kinds, encodeKindNode(n))
		}
		for _, u := range tree.Unions {
			out.Unions[u.Name] = u.OneOf
		}
		return writeJSON(r.out, out)
	}
	var lines []string
	var walk func(n model.KindNode, pad string)
	walk = func(n model.KindNode, pad string) {
		for i, c := range n.ExtendedBy {
			branch, next := "├─ ", "│  "
			if i == len(n.ExtendedBy)-1 {
				branch, next = "└─ ", "   "
			}
			lines = append(lines, pad+branch+c.Name)
			walk(c, pad+next)
		}
	}
	for _, n := range tree.Roots {
		lines = append(lines, n.Name)
		walk(n, "")
	}
	for _, u := range tree.Unions {
		lines = append(lines, u.Name+" = "+strings.Join(u.OneOf, " | "))
	}
	if len(lines) == 0 {
		lines = []string{"no kinds yet"}
	}
	return writeLines(r.out, lines)
}

func (r reporter) printRules(rules []model.RuleRow) error {
	type jsonRule struct {
		Name  string `json:"name"`
		Type  string `json:"type"`
		Says  string `json:"says,omitzero"`
		Kind  string `json:"kind,omitzero"`
		Link  string `json:"link,omitzero"`
		Count string `json:"count,omitzero"`
		ID    string `json:"id,omitzero"`
	}
	if r.json {
		js := []jsonRule{}
		for _, x := range rules {
			js = append(js, jsonRule{Name: x.Name, Type: string(x.Type), Says: x.Says, Kind: x.Kind, Link: x.Link, Count: x.Count, ID: x.ID})
		}
		return writeJSON(r.out, map[string]any{"rules": js})
	}
	if len(rules) == 0 {
		return writeLines(r.out, []string{"no constraint rules and no link counts"})
	}
	rows := make([][]string, 0, len(rules))
	for _, x := range rules {
		switch x.Type {
		case model.RuleRowCount:
			rows = append(rows, []string{x.Kind + ": " + x.Link, x.Count})
		case model.RuleRowID:
			rows = append(rows, []string{x.Kind + ": id", x.ID})
		default:
			rows = append(rows, []string{x.Name, x.Says})
		}
	}
	return writeLines(r.out, alignRows(rows, 3))
}

func (r reporter) printExplained(x model.ExplainNameResult) error {
	switch x.Sort {
	case model.SortKind:
		return r.printKind(x.Kind)
	case model.SortAction:
		return r.printAction(x.Action)
	case model.SortActor:
		return r.printActor(x.Actor)
	default:
		return r.printValueType(x.ValueType)
	}
}

type jsonField struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Optional bool   `json:"optional"`
	Default  any    `json:"default,omitzero"`
}

type jsonCount struct {
	Link     string `json:"link"`
	Count    string `json:"count"`
	Sentence string `json:"sentence"`
}

func describeFieldNeed(f model.FieldInfo) string {
	switch {
	case f.Default != nil:
		return "default " + f.Default.String()
	case f.Optional:
		return "optional"
	default:
		return "required"
	}
}

func (r reporter) printKind(k model.KindInfo) error {
	if r.json {
		out := struct {
			Name        string      `json:"name"`
			Sort        string      `json:"sort"`
			Definition  string      `json:"definition"`
			Extends     string      `json:"extends,omitzero"`
			OneOf       []string    `json:"oneOf,omitzero"`
			Examples    []string    `json:"examples,omitzero"`
			NotExamples []string    `json:"notExamples,omitzero"`
			Fields      []jsonField `json:"fields"`
			Links       []jsonCount `json:"links"`
			ID          string      `json:"id,omitzero"`
		}{
			Name: k.Name, Sort: string(model.SortKind), Definition: strings.TrimSpace(k.Definition),
			Extends: k.Extends, OneOf: k.OneOf, Examples: k.Examples, NotExamples: k.NotExamples,
			Fields: []jsonField{}, Links: []jsonCount{}, ID: k.ID,
		}
		for _, f := range k.Fields {
			j := jsonField{Name: f.Name, Type: f.Type, Optional: f.Optional}
			if f.Default != nil {
				j.Default = f.Default.ConvertToPlain()
			}
			out.Fields = append(out.Fields, j)
		}
		for _, c := range k.Links {
			out.Links = append(out.Links, jsonCount(c))
		}
		return writeJSON(r.out, out)
	}
	lines := []string{k.Name + " (Kind)"}
	if d := strings.TrimSpace(k.Definition); d != "" {
		lines = append(lines, "  "+d)
	}
	var about [][]string
	if k.Extends != "" {
		about = append(about, []string{"extends:", k.Extends})
	}
	if len(k.OneOf) > 0 {
		about = append(about, []string{"one of:", strings.Join(k.OneOf, ", ")})
	}
	if k.ID != "" {
		text := k.ID
		if k.IDFrom != "" {
			text += " (from " + k.IDFrom + ")"
		}
		about = append(about, []string{"id:", text})
	}
	if len(k.Examples) > 0 {
		about = append(about, []string{"examples:", strings.Join(k.Examples, ", ")})
	}
	if len(k.NotExamples) > 0 {
		about = append(about, []string{"not examples:", strings.Join(k.NotExamples, "; ")})
	}
	for _, l := range alignRows(about, 2) {
		lines = append(lines, "  "+l)
	}
	nameWidth := 0
	for _, f := range k.Fields {
		nameWidth = max(nameWidth, len(f.Name))
	}
	for _, c := range k.Links {
		nameWidth = max(nameWidth, len(c.Link))
	}
	if len(k.Fields) > 0 {
		lines = append(lines, "  fields:")
		rows := make([][]string, 0, len(k.Fields))
		for _, f := range k.Fields {
			rows = append(rows, []string{f.Name, f.Type, describeFieldNeed(f)})
		}
		// The type column is at least as wide as the widest built-in type,
		// integer, so the columns of different kinds line up.
		for _, l := range alignRows(rows, 3, nameWidth, len("integer")) {
			lines = append(lines, "    "+l)
		}
	}
	if len(k.Links) > 0 {
		lines = append(lines, "  links:")
		rows := make([][]string, 0, len(k.Links))
		for _, c := range k.Links {
			rows = append(rows, []string{c.Link, c.Count, c.Sentence})
		}
		for _, l := range alignRows(rows, 3, nameWidth) {
			lines = append(lines, "    "+l)
		}
	}
	return writeLines(r.out, lines)
}

func (r reporter) printValueType(vt model.ValueTypeInfo) error {
	if r.json {
		allows := map[string]string{}
		for _, l := range vt.Limits {
			allows[l.Key] = l.Text
		}
		out := map[string]any{
			"name": vt.Name, "sort": string(model.SortValueType),
			"definition": strings.TrimSpace(vt.Definition), "allows": allows,
		}
		if len(vt.Examples) > 0 {
			out["examples"] = convertToPlain(vt.Examples)
		}
		if len(vt.NotExamples) > 0 {
			out["notExamples"] = convertToPlain(vt.NotExamples)
		}
		return writeJSON(r.out, out)
	}
	lines := []string{vt.Name + " (ValueType)"}
	if d := strings.TrimSpace(vt.Definition); d != "" {
		lines = append(lines, "  "+d)
	}
	rows := make([][]string, 0, len(vt.Limits))
	for _, l := range vt.Limits {
		rows = append(rows, []string{l.Key + ":", l.Text})
	}
	if len(vt.Examples) > 0 {
		rows = append(rows, []string{"examples:", joinValues(vt.Examples)})
	}
	if len(vt.NotExamples) > 0 {
		rows = append(rows, []string{"not examples:", joinValues(vt.NotExamples)})
	}
	for _, l := range alignRows(rows, 2) {
		lines = append(lines, "  "+l)
	}
	return writeLines(r.out, lines)
}

func convertToPlain(vs []model.Value) []any {
	out := make([]any, 0, len(vs))
	for _, v := range vs {
		out = append(out, v.ConvertToPlain())
	}
	return out
}

func joinValues(vs []model.Value) string {
	texts := make([]string, 0, len(vs))
	for _, v := range vs {
		texts = append(texts, v.String())
	}
	return strings.Join(texts, ", ")
}

func (r reporter) printAction(a model.ActionInfo) error {
	if r.json {
		return writeJSON(r.out, struct {
			Name        string   `json:"name"`
			Sort        string   `json:"sort"`
			Definition  string   `json:"definition"`
			Target      string   `json:"target"`
			Takes       []string `json:"takes"`
			Actors      []string `json:"actors"`
			Examples    []string `json:"examples,omitzero"`
			NotExamples []string `json:"notExamples,omitzero"`
		}{
			Name: a.Name, Sort: string(model.SortAction), Definition: strings.TrimSpace(a.Definition),
			Target: a.Target, Takes: a.Takes, Actors: a.Actors, Examples: a.Examples, NotExamples: a.NotExamples,
		})
	}
	lines := []string{a.Name + " (Action)"}
	if d := strings.TrimSpace(a.Definition); d != "" {
		lines = append(lines, "  "+d)
	}
	about := [][]string{{"target:", a.Target}}
	if len(a.Takes) > 0 {
		about = append(about, []string{"takes:", strings.Join(a.Takes, ", ")})
	}
	about = append(about, []string{"actors:", strings.Join(a.Actors, ", ")})
	if len(a.Examples) > 0 {
		about = append(about, []string{"examples:", strings.Join(a.Examples, ", ")})
	}
	if len(a.NotExamples) > 0 {
		about = append(about, []string{"not examples:", strings.Join(a.NotExamples, "; ")})
	}
	for _, l := range alignRows(about, 2) {
		lines = append(lines, "  "+l)
	}
	return writeLines(r.out, lines)
}

func (r reporter) printActor(a model.ActorInfo) error {
	if r.json {
		out := struct {
			Name  string      `json:"name"`
			Sort  string      `json:"sort"`
			Links []jsonCount `json:"links"`
		}{Name: a.Name, Sort: string(model.SortActor), Links: []jsonCount{}}
		for _, c := range a.Links {
			out.Links = append(out.Links, jsonCount(c))
		}
		return writeJSON(r.out, out)
	}
	lines := []string{a.Name + " (Actor)", "  links:"}
	rows := make([][]string, 0, len(a.Links))
	for _, c := range a.Links {
		rows = append(rows, []string{c.Link, c.Count, c.Sentence})
	}
	for _, l := range alignRows(rows, 3) {
		lines = append(lines, "    "+l)
	}
	return writeLines(r.out, lines)
}

// printValueCheck prints whether a value is a value of a value type. The exit
// code is ExitProblems when it is not.
func (r reporter) printValueCheck(c model.CheckValueResult) (int, error) {
	code := ExitOK
	if len(c.Reasons) > 0 {
		code = ExitProblems
	}
	if r.json {
		return code, writeJSON(r.out, map[string]any{"valueType": c.ValueType, "value": c.Value.ConvertToPlain(), "valid": len(c.Reasons) == 0, "reasons": defaultToEmpty(c.Reasons)})
	}
	shown := c.Value.String()
	if c.Value.Kind == model.ValueString {
		shown = fmt.Sprintf("%q", c.Value.Text)
	}
	line := "✓ " + shown + " is " + addArticle(c.ValueType)
	if len(c.Reasons) > 0 {
		line = "✗ " + shown + " is not " + addArticle(c.ValueType) + ": " + strings.Join(c.Reasons, "; ")
	}
	return code, writeLines(r.out, []string{line})
}

// printRelation prints how one kind relates to another. The exit code is
// ExitProblems when the kinds are unrelated: neither is the other, and no
// links connect them.
func (r reporter) printRelation(x model.RelateKindsResult) (int, error) {
	code := ExitOK
	if !x.Holds && len(x.Paths) == 0 {
		code = ExitProblems
	}
	if r.json {
		return code, writeJSON(r.out, map[string]any{
			"kind": x.Kind, "other": x.Other,
			"isA":   map[string]any{"holds": x.Holds, "because": defaultToEmpty(x.Because)},
			"paths": defaultToEmpty(x.Paths),
		})
	}
	isA := "no: nothing makes " + addArticle(x.Kind) + " " + addArticle(x.Other)
	switch {
	case x.Holds && x.Same:
		isA = "yes: it is the same kind"
	case x.Holds:
		isA = "yes: " + strings.Join(x.Because, ", and ")
	}
	rows := [][]string{{"is a:", isA}}
	for i, p := range x.Paths {
		key := ""
		if i == 0 {
			key = "links:"
		}
		rows = append(rows, []string{key, strings.Join(p, "  ")})
	}
	if len(x.Paths) == 0 {
		rows = append(rows, []string{"links:", "no links connect " + x.Kind + " to " + x.Other})
	}
	return code, writeLines(r.out, alignRows(rows, 2))
}

type jsonDependency struct {
	Package string   `json:"package"`
	Range   string   `json:"range"`
	Uses    []string `json:"uses"`
}

func (r reporter) printPackageInfo(info model.DescribePackageResult) error {
	e := info.Exports
	if r.json {
		deps := []jsonDependency{}
		for _, d := range info.DependsOn {
			deps = append(deps, jsonDependency(d))
		}
		return writeJSON(r.out, map[string]any{
			"package": info.Package, "version": info.Version, "authors": info.Authors, "purpose": info.Purpose, "defines": info.Defines,
			"exports":   map[string]any{"kinds": defaultToEmpty(e.Kinds), "links": defaultToEmpty(e.Links), "valueTypes": defaultToEmpty(e.ValueTypes), "actors": defaultToEmpty(e.Actors)},
			"dependsOn": deps,
		})
	}
	var defines []string
	for _, s := range []struct {
		n    int
		word string
	}{
		{info.Defines[model.SortKind], "kind"},
		{info.Defines[model.SortValueType], "value type"},
		{info.Defines[model.SortLink], "link"},
		{info.RuleTypes[model.RuleConstraint], "constraint rule"},
		{info.RuleTypes[model.RuleDerivative], "derivative rule"},
		{info.Defines[model.SortAction], "action"},
		{info.Defines[model.SortActor], "actor"},
		{info.Defines[model.SortDoc], "doc"},
	} {
		if s.n > 0 {
			defines = append(defines, pluralize(s.n, s.word, ""))
		}
	}
	text := strings.Join(defines, ", ")
	if text == "" {
		text = "nothing yet"
	}
	rows := [][]string{{"authors:", strings.Join(info.Authors, ", ")}, {"purpose:", info.Purpose}, {"defines:", text}}
	exported := false
	for _, g := range []struct {
		key   string
		names []string
	}{{"exports kinds:", e.Kinds}, {"exports links:", e.Links}, {"exports value types:", e.ValueTypes}, {"exports actors:", e.Actors}} {
		if len(g.names) > 0 {
			rows = append(rows, []string{g.key, strings.Join(g.names, ", ")})
			exported = true
		}
	}
	if !exported {
		rows = append(rows, []string{"exports:", "nothing"})
	}
	for _, d := range info.DependsOn {
		uses := "uses nothing"
		if len(d.Uses) > 0 {
			uses = "uses " + strings.Join(d.Uses, ", ")
		}
		rows = append(rows, []string{"depends on:", d.Package + " " + d.Range + ", " + uses})
	}
	return writeLines(r.out, append([]string{info.Package + " " + info.Version}, alignRows(rows, 2)...))
}
