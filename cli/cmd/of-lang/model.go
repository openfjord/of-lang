// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/check"
	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/engine"
	"github.com/openfjord/of-lang/cli/internal/model/lang"
	"github.com/openfjord/of-lang/cli/internal/model/load"
	"github.com/openfjord/of-lang/cli/internal/model/source"
	"github.com/openfjord/of-lang/cli/internal/model/value"
	"github.com/openfjord/of-lang/cli/internal/model/world"
)

// explainTerms answers one form of explain about the package of the
// current folder: each kind, the tree of kinds, the rules, one name, a value
// of a value type, or two kinds.
func explainTerms(r reporter, opts load.Options, c explainCmd) (int, error) {
	if err := explainForm(c); err != nil {
		return exitBroken, err
	}
	p, code, err := preparedHere(r, opts)
	if err != nil || code != exitOK {
		return code, err
	}
	m := modelView{files: p.files, l: p.loaded, w: p.loaded.World, r: r}
	switch names := c.Names; {
	case c.Rules:
		return exitOK, m.rules()
	case len(names) == 0 && c.Tree:
		return exitOK, m.kindTree()
	case len(names) == 0:
		return exitOK, m.kinds()
	case len(names) == 2:
		return m.relate(names[0], names[1])
	case c.Value != nil:
		return m.validate(names[0], *c.Value)
	default:
		return m.explain(names[0])
	}
}

// packageInfo tells about the package of the current folder: its name,
// version and authors, what it defines and exports, and what it uses from
// each dependency.
func packageInfo(r reporter, opts load.Options) (int, error) {
	p, code, err := preparedHere(r, opts)
	if err != nil || code != exitOK {
		return code, err
	}
	m := modelView{files: p.files, l: p.loaded, w: p.loaded.World, r: r}
	return m.packageInfo()
}

// explainForm refuses the flags that do not fit the arguments of explain.
func explainForm(c explainCmd) error {
	switch args := c.Names; {
	case len(args) > 2:
		return fmt.Errorf("explain takes one name or two: %w", errUsage)
	case c.Rules && (len(args) > 0 || c.Tree || c.Value != nil):
		return fmt.Errorf("explain --rules takes no name and no other flag: %w", errUsage)
	case c.Tree && len(args) > 0:
		return fmt.Errorf("explain --tree takes no name: %w", errUsage)
	case c.Value != nil && len(args) != 1:
		return fmt.Errorf("explain --value takes the name of one value type: %w", errUsage)
	}
	return nil
}

type modelView struct {
	files source.Files
	l     load.Loaded
	w     lang.World
	r     reporter
}

func (m modelView) root() lang.Package { return m.w.Packages[m.w.Root] }

// defined returns the names that the root package defines, in the order of
// its files, with what each one is.
func (m modelView) defined() []lang.Ref {
	var out []lang.Ref
	for _, path := range m.root().Files {
		for _, e := range m.l.Files[path].Entries {
			d, ok := m.root().Defs[e.Name]
			if !ok || d.InverseOf != "" || slices.ContainsFunc(out, func(r lang.Ref) bool { return r.Q.Name == e.Name }) {
				continue
			}
			q := lang.QName{Pkg: m.w.Root, Name: e.Name}
			if !m.exists(d.Sort, q) {
				continue
			}
			out = append(out, lang.Ref{Sort: d.Sort, Q: q})
		}
	}
	return out
}

// exists says whether a definition is in the world: a pending change can
// remove one that a file still names.
func (m modelView) exists(s lang.Sort, q lang.QName) bool {
	var ok bool
	switch s {
	case lang.SortKind:
		_, ok = m.w.Kinds[q]
	case lang.SortLink:
		_, ok = m.w.Links[q]
	case lang.SortValueType:
		_, ok = m.w.ValueTypes[q]
	case lang.SortDoc:
		_, ok = m.w.Docs[q]
	case lang.SortAction:
		_, ok = m.w.Actions[q]
	default:
		_, ok = m.w.Statements[q]
	}
	return ok
}

func (m modelView) definedOf(s lang.Sort) []lang.QName {
	var out []lang.QName
	for _, r := range m.defined() {
		if r.Sort == s {
			out = append(out, r.Q)
		}
	}
	return out
}

// find resolves a name that the command line gives: a definition of the
// root package, or else of the one package that defines it.
func (m modelView) find(name string, sorts ...lang.Sort) (lang.Ref, error) {
	if name == lang.IdentityKind.Name && slices.Contains(sorts, lang.SortKind) {
		return lang.Ref{Sort: lang.SortKind, Q: lang.IdentityKind}, nil
	}
	if ref, ok := packageRef(m.w, name); ok && slices.Contains(sorts, ref.Sort) {
		return ref, nil
	}
	for _, pkg := range sortedNames(m.w.Packages) {
		if d, ok := m.w.Packages[pkg].Defs[name]; ok && d.InverseOf == "" && slices.Contains(sorts, d.Sort) {
			return lang.Ref{Sort: d.Sort, Q: lang.QName{Pkg: pkg, Name: name}}, nil
		}
	}
	words := make([]string, 0, len(sorts))
	for _, s := range sorts {
		words = append(words, article(string(s)))
	}
	return lang.Ref{}, fmt.Errorf("%s is not %s of the package or its dependencies", name, joinOr(words))
}

func sortedNames[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func joinOr(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " or " + words[len(words)-1]
}

// article puts a or an before a word.
func article(word string) string {
	if word != "" && strings.ContainsRune("AEIOUaeiou", rune(word[0])) {
		return "an " + word
	}
	return "a " + word
}

func authorText(a lang.Author) string {
	s := a.Name
	if a.Email != "" {
		s += " <" + a.Email + ">"
	}
	if a.URL != "" {
		s += " (" + a.URL + ")"
	}
	return s
}

func (m modelView) kinds() error {
	kinds := m.definedOf(lang.SortKind)
	if m.r.json {
		out := []map[string]string{}
		for _, q := range kinds {
			out = append(out, map[string]string{"name": q.Name, "definition": m.w.Kinds[q].Definition})
		}
		return writeJSON(m.r.out, map[string]any{"kinds": out})
	}
	if len(kinds) == 0 {
		return writeLines(m.r.out, []string{"no kinds yet"})
	}
	rows := make([][]string, 0, len(kinds))
	for _, q := range kinds {
		rows = append(rows, []string{q.Name, strings.TrimSpace(m.w.Kinds[q].Definition)})
	}
	return writeLines(m.r.out, table(rows, 3))
}

// treeRoots returns the kinds at the top of the tree: each kind that is not
// a union and extends no kind of the package, in the order of the files.
// The kinds that a union lists stay together, after the first of them.
func (m modelView) treeRoots(kinds []lang.QName) []lang.QName {
	var roots []lang.QName
	for _, q := range kinds {
		k := m.w.Kinds[q]
		if len(k.OneOf) == 0 && (k.Extends == nil || !slices.Contains(kinds, *k.Extends)) {
			roots = append(roots, q)
		}
	}
	for _, q := range kinds {
		anchor := -1
		for _, l := range m.w.Kinds[q].OneOf {
			i := slices.Index(roots, l)
			switch {
			case i < 0:
				continue
			case anchor >= 0 && i != anchor+1:
				roots = slices.Delete(roots, i, i+1)
				if i < anchor {
					anchor--
				}
				roots = slices.Insert(roots, anchor+1, l)
				i = anchor + 1
			}
			anchor = i
		}
	}
	return roots
}

type jsonKindNode struct {
	Name     string         `json:"name"`
	Extended []jsonKindNode `json:"extendedBy,omitzero"`
}

func (m modelView) kindTree() error {
	kinds := m.definedOf(lang.SortKind)
	children := func(q lang.QName) []lang.QName {
		var out []lang.QName
		for _, c := range kinds {
			if e := m.w.Kinds[c].Extends; e != nil && *e == q {
				out = append(out, c)
			}
		}
		return out
	}
	roots := m.treeRoots(kinds)
	var unions []lang.QName
	for _, q := range kinds {
		if len(m.w.Kinds[q].OneOf) > 0 {
			unions = append(unions, q)
		}
	}
	if m.r.json {
		var node func(q lang.QName) jsonKindNode
		node = func(q lang.QName) jsonKindNode {
			n := jsonKindNode{Name: q.Name}
			for _, c := range children(q) {
				n.Extended = append(n.Extended, node(c))
			}
			return n
		}
		out := struct {
			Kinds  []jsonKindNode      `json:"kinds"`
			Unions map[string][]string `json:"unions"`
		}{Kinds: []jsonKindNode{}, Unions: map[string][]string{}}
		for _, q := range roots {
			out.Kinds = append(out.Kinds, node(q))
		}
		for _, q := range unions {
			for _, l := range m.w.Kinds[q].OneOf {
				out.Unions[q.Name] = append(out.Unions[q.Name], l.Name)
			}
		}
		return writeJSON(m.r.out, out)
	}
	var lines []string
	var walk func(q lang.QName, pad string)
	walk = func(q lang.QName, pad string) {
		cs := children(q)
		for i, c := range cs {
			branch, next := "├─ ", "│  "
			if i == len(cs)-1 {
				branch, next = "└─ ", "   "
			}
			lines = append(lines, pad+branch+c.Name)
			walk(c, pad+next)
		}
	}
	for _, q := range roots {
		lines = append(lines, q.Name)
		walk(q, "")
	}
	for _, q := range unions {
		var names []string
		for _, l := range m.w.Kinds[q].OneOf {
			names = append(names, l.Name)
		}
		lines = append(lines, q.Name+" = "+strings.Join(names, " | "))
	}
	if len(lines) == 0 {
		lines = []string{"no kinds yet"}
	}
	return writeLines(m.r.out, lines)
}

func (m modelView) explain(name string) (int, error) {
	ref, err := m.find(name, lang.SortKind, lang.SortValueType, lang.SortAction)
	if err != nil {
		return exitBroken, err
	}
	switch ref.Sort {
	case lang.SortKind:
		return exitOK, m.explainKind(m.w.Kinds[ref.Q])
	case lang.SortAction:
		return exitOK, m.explainAction(m.w.Actions[ref.Q])
	default:
		// A value type, below.
	}
	return exitOK, m.explainValueType(m.w.ValueTypes[ref.Q])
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

func fieldNeed(f lang.Field) string {
	switch {
	case f.Schema.Default != nil:
		return "default " + value.Format(*f.Schema.Default)
	case f.Optional:
		return "optional"
	default:
		return "required"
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

// countSentence reads a count's link with a thing of each kind: "a Loan is
// borrowed by a Member".
func (m modelView) countSentence(k lang.Kind, c lang.LinkCount) string {
	_, far := world.LinkEnds(m.w, c.Link, c.Inverted)
	from, to := article(k.Q.Name), article(far.Name)
	if c.Inverted {
		from, to = to, from
	}
	return world.Reads(m.w, c.Link, from, to)
}

func (m modelView) explainKind(k lang.Kind) error {
	fields := world.Fields(m.w, k.Q)
	if m.r.json {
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
			Identity    bool        `json:"identity,omitzero"`
		}{
			Name: k.Q.Name, Sort: string(lang.SortKind), Definition: strings.TrimSpace(k.Definition),
			Fields: []jsonField{}, Links: []jsonCount{}, Identity: check.IsIdentity(m.w, k.Q),
		}
		if form, _, ok := world.IDOf(m.w, k.Q); ok {
			out.ID = form.Text
		}
		out.Examples, out.NotExamples = k.Examples, k.NotExamples
		if k.Extends != nil {
			out.Extends = k.Extends.Name
		}
		for _, l := range k.OneOf {
			out.OneOf = append(out.OneOf, l.Name)
		}
		for _, f := range fields {
			j := jsonField{Name: f.Name, Type: fieldType(f.Schema), Optional: f.Optional}
			if f.Schema.Default != nil {
				j.Default = value.Plain(*f.Schema.Default)
			}
			out.Fields = append(out.Fields, j)
		}
		for _, c := range k.Links {
			out.Links = append(out.Links, jsonCount{Link: c.Name, Count: c.Text(), Sentence: m.countSentence(k, c)})
		}
		return writeJSON(m.r.out, out)
	}
	lines := []string{k.Q.Name + " (Kind)"}
	if d := strings.TrimSpace(k.Definition); d != "" {
		lines = append(lines, "  "+d)
	}
	var about [][]string
	if k.Extends != nil {
		about = append(about, []string{"extends:", k.Extends.Name})
	}
	if len(k.OneOf) > 0 {
		var names []string
		for _, l := range k.OneOf {
			names = append(names, l.Name)
		}
		about = append(about, []string{"one of:", strings.Join(names, ", ")})
	}
	if form, owner, ok := world.IDOf(m.w, k.Q); ok {
		text := form.Text
		if owner != k.Q {
			text += " (from " + owner.Name + ")"
		}
		about = append(about, []string{"id:", text})
	}
	if k.Q != lang.IdentityKind && check.IsIdentity(m.w, k.Q) {
		about = append(about, []string{"identity:", "yes: its things can do actions"})
	}
	if len(k.Examples) > 0 {
		about = append(about, []string{"examples:", strings.Join(k.Examples, ", ")})
	}
	if len(k.NotExamples) > 0 {
		about = append(about, []string{"not examples:", strings.Join(k.NotExamples, "; ")})
	}
	for _, l := range table(about, 2) {
		lines = append(lines, "  "+l)
	}
	nameWidth := 0
	for _, f := range fields {
		nameWidth = max(nameWidth, len(f.Name))
	}
	for _, c := range k.Links {
		nameWidth = max(nameWidth, len(c.Name))
	}
	if len(fields) > 0 {
		lines = append(lines, "  fields:")
		rows := make([][]string, 0, len(fields))
		for _, f := range fields {
			rows = append(rows, []string{f.Name, fieldType(f.Schema), fieldNeed(f)})
		}
		// The type column is at least as wide as the widest built-in type,
		// integer, so the columns of different kinds line up.
		for _, l := range table(rows, 3, nameWidth, len("integer")) {
			lines = append(lines, "    "+l)
		}
	}
	if len(k.Links) > 0 {
		lines = append(lines, "  links:")
		rows := make([][]string, 0, len(k.Links))
		for _, c := range k.Links {
			rows = append(rows, []string{c.Name, c.Text(), m.countSentence(k, c)})
		}
		for _, l := range table(rows, 3, nameWidth) {
			lines = append(lines, "    "+l)
		}
	}
	return writeLines(m.r.out, lines)
}

// schemaRows tells what a schema allows, one row for each keyword that
// limits it.
func schemaRows(s lang.Schema) [][]string {
	var rows [][]string
	if s.Type != "" && len(s.Enum) == 0 && s.Const == nil {
		rows = append(rows, []string{"type:", s.Type})
	}
	if len(s.Enum) > 0 {
		vals := make([]string, 0, len(s.Enum))
		for _, v := range s.Enum {
			vals = append(vals, value.Format(v))
		}
		rows = append(rows, []string{"one of:", strings.Join(vals, ", ")})
	}
	if s.Const != nil {
		rows = append(rows, []string{"is:", value.Format(*s.Const)})
	}
	if s.Pattern != "" {
		rows = append(rows, []string{"pattern:", s.Pattern})
	}
	if s.Format != "" {
		rows = append(rows, []string{"format:", s.Format})
	}
	if s.MinLength != nil {
		rows = append(rows, []string{"length:", fmt.Sprintf("at least %d characters", *s.MinLength)})
	}
	if s.MaxLength != nil {
		rows = append(rows, []string{"length:", fmt.Sprintf("at most %d characters", *s.MaxLength)})
	}
	if s.Minimum != nil {
		rows = append(rows, []string{"minimum:", s.Minimum.RatString()})
	}
	if s.Maximum != nil {
		rows = append(rows, []string{"maximum:", s.Maximum.RatString()})
	}
	if s.Default != nil {
		rows = append(rows, []string{"default:", value.Format(*s.Default)})
	}
	return rows
}

func (m modelView) explainValueType(vt lang.ValueType) error {
	s := world.Resolved(m.w, vt.Schema)
	rows := schemaRows(s)
	if m.r.json {
		allows := map[string]string{}
		for _, r := range rows {
			allows[strings.TrimSuffix(r[0], ":")] = r[1]
		}
		return writeJSON(m.r.out, map[string]any{
			"name": vt.Q.Name, "sort": string(lang.SortValueType),
			"definition": strings.TrimSpace(vt.Definition), "allows": allows,
		})
	}
	lines := []string{vt.Q.Name + " (ValueType)"}
	if d := strings.TrimSpace(vt.Definition); d != "" {
		lines = append(lines, "  "+d)
	}
	for _, l := range table(rows, 2) {
		lines = append(lines, "  "+l)
	}
	return writeLines(m.r.out, lines)
}

// parseValue reads a value from the command line. For a value type of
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
		return []string{"it must be " + article(s.Type)}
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
		out = append(out, "it must be "+article(s.Format))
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

func (m modelView) validate(name, text string) (int, error) {
	ref, err := m.find(name, lang.SortValueType)
	if err != nil {
		return exitBroken, err
	}
	s := world.Resolved(m.w, m.w.ValueTypes[ref.Q].Schema)
	v, err := parseValue(s, text)
	if err != nil {
		return exitBroken, err
	}
	shown := value.Format(v)
	if v.Kind == lang.ValueString {
		shown = fmt.Sprintf("%q", v.Text)
	}
	var why []string
	if len(value.Validate(m.w, s, v)) > 0 {
		why = mustText(m.w, s, v)
	}
	if m.r.json {
		if why == nil {
			why = []string{}
		}
		if err := writeJSON(m.r.out, map[string]any{"valueType": name, "value": value.Plain(v), "valid": len(why) == 0, "reasons": why}); err != nil {
			return exitBroken, err
		}
	} else {
		line := "✓ " + shown + " is " + article(name)
		if len(why) > 0 {
			line = "✗ " + shown + " is not " + article(name) + ": " + strings.Join(why, "; ")
		}
		if err := writeLines(m.r.out, []string{line}); err != nil {
			return exitBroken, err
		}
	}
	if len(why) > 0 {
		return exitProblems, nil
	}
	return exitOK, nil
}

// step is one link from one kind to another, as path shows it.
type step struct {
	text string
	to   lang.QName
}

// allLinks returns the links of the root package in the order of its files,
// then those of the other packages.
func (m modelView) allLinks() []lang.QName {
	out := m.definedOf(lang.SortLink)
	var rest []lang.QName
	for q := range m.w.Links {
		if !slices.Contains(out, q) {
			rest = append(rest, q)
		}
	}
	slices.SortFunc(rest, func(a, b lang.QName) int { return strings.Compare(a.Pkg+"\x00"+a.Name, b.Pkg+"\x00"+b.Name) })
	return append(out, rest...)
}

// steps returns the links that a thing of a kind can have: in the
// direction of the link, by its inverse name, or back against a link that
// has no inverse name.
func (m modelView) steps(k lang.QName) []step {
	var out []step
	for _, q := range m.allLinks() {
		l := m.w.Links[q]
		if world.IsA(m.w, k, l.From) {
			out = append(out, step{"—" + q.Name + "→", l.To})
		}
		if world.IsA(m.w, k, l.To) {
			if l.Inverse != "" {
				out = append(out, step{"—" + l.Inverse + "→", l.From})
			} else {
				out = append(out, step{"←" + q.Name + "—", l.From})
			}
		}
	}
	return out
}

// paths returns the shortest chains of links that connect one kind to
// another, each as the kinds and the links in turn.
func (m modelView) paths(from, to lang.QName) [][]string {
	reached := func(k lang.QName) bool { return world.Compatible(m.w, k, to) }
	// Find the length of the shortest path, then each path of that length.
	var paths [][]string
	frontier := [][]step{{{text: "", to: from}}}
	for depth := 0; depth < len(m.w.Kinds) && len(paths) == 0; depth++ {
		var next [][]step
		for _, p := range frontier {
			last := p[len(p)-1].to
			for _, s := range m.steps(last) {
				if slices.ContainsFunc(p, func(o step) bool { return o.to == s.to }) {
					continue
				}
				np := append(slices.Clone(p), s)
				if reached(s.to) {
					text := []string{from.Name}
					for _, x := range np[1:] {
						text = append(text, x.text, x.to.Name)
					}
					paths = append(paths, text)
					continue
				}
				next = append(next, np)
			}
		}
		frontier = next
	}
	return paths
}

// isAReasons returns the steps that make a kind another kind: a kind that it
// extends, or a union that lists it. It is nil when the kind is not the
// other kind.
func (m modelView) isAReasons(a, b lang.QName) []string {
	type node struct {
		q   lang.QName
		why []string
	}
	queue := []node{{q: a}}
	seen := []lang.QName{a}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if n.q == b {
			return n.why
		}
		var next []node
		if e := m.w.Kinds[n.q].Extends; e != nil {
			next = append(next, node{*e, append(slices.Clone(n.why), n.q.Name+" extends "+e.Name)})
		}
		for _, u := range world.Unions(m.w) {
			if slices.Contains(u.OneOf, n.q) {
				next = append(next, node{u.Q, append(slices.Clone(n.why), u.Q.Name+" lists "+n.q.Name)})
			}
		}
		for _, x := range next {
			if !slices.Contains(seen, x.q) {
				seen = append(seen, x.q)
				queue = append(queue, x)
			}
		}
	}
	return nil
}

func (m modelView) rules() error {
	var rows [][]string
	type jsonRule struct {
		Name  string `json:"name"`
		Type  string `json:"type"`
		Says  string `json:"says,omitzero"`
		Kind  string `json:"kind,omitzero"`
		Link  string `json:"link,omitzero"`
		Count string `json:"count,omitzero"`
		ID    string `json:"id,omitzero"`
	}
	var js []jsonRule
	for _, q := range m.definedOf(lang.SortRule) {
		if m.w.Statements[q].Type != lang.RuleConstraint {
			continue
		}
		says := strings.TrimSpace(m.w.Statements[q].Says)
		rows = append(rows, []string{q.Name, says})
		js = append(js, jsonRule{Name: q.Name, Type: string(lang.RuleConstraint), Says: says})
	}
	for _, q := range m.definedOf(lang.SortKind) {
		for _, c := range m.w.Kinds[q].Links {
			rows = append(rows, []string{q.Name + ": " + c.Name, c.Text()})
			js = append(js, jsonRule{Name: q.Name + "." + c.Name, Type: "count", Kind: q.Name, Link: c.Name, Count: c.Text()})
		}
	}
	for _, q := range m.definedOf(lang.SortKind) {
		if f := m.w.Kinds[q].ID; f != nil {
			rows = append(rows, []string{q.Name + ": id", f.Text})
			js = append(js, jsonRule{Name: q.Name + engine.IDSuffix, Type: "id", Kind: q.Name, ID: f.Text})
		}
	}
	if m.r.json {
		if js == nil {
			js = []jsonRule{}
		}
		return writeJSON(m.r.out, map[string]any{"rules": js})
	}
	if len(rows) == 0 {
		return writeLines(m.r.out, []string{"no constraint rules and no link counts"})
	}
	return writeLines(m.r.out, table(rows, 3))
}

// uses returns the names that the files of the root package import from
// another package, in the order of the files.
func (m modelView) uses(pkg string) ([]string, error) {
	root := m.root()
	var out []string
	for _, path := range slices.Concat(root.Files, root.Examples, root.Tests) {
		f, ok := m.l.Files[path]
		if !ok {
			read, _, err := source.ReadFile(m.files, path)
			if err != nil {
				return nil, err
			}
			f = read
		}
		for _, imp := range f.Imports {
			if imp.From != "pkg:"+pkg {
				continue
			}
			for _, u := range imp.Uses {
				if !slices.Contains(out, u.Name) {
					out = append(out, u.Name)
				}
			}
		}
	}
	return out, nil
}

// dependency is one package that the package depends on, with the names
// that its files use from it.
type dependency struct {
	Package string   `json:"package"`
	Range   string   `json:"range"`
	Uses    []string `json:"uses"`
}

func (m modelView) dependencies() ([]dependency, error) {
	man := m.root().Manifest
	deps := []dependency{}
	for _, name := range sortedNames(man.DependsOn) {
		uses, err := m.uses(name)
		if err != nil {
			return nil, err
		}
		if uses == nil {
			uses = []string{}
		}
		deps = append(deps, dependency{Package: name, Range: man.DependsOn[name], Uses: uses})
	}
	return deps, nil
}

// packageInfo tells about the package as a whole: its name, version and
// authors, what it defines, what it exports, and what it uses from each
// package that it depends on.
func (m modelView) packageInfo() (int, error) {
	man := m.root().Manifest
	authors := []string{}
	for _, a := range man.Authors {
		authors = append(authors, authorText(a))
	}
	counts := map[lang.Sort]int{}
	types := map[lang.RuleType]int{}
	for _, r := range m.defined() {
		counts[r.Sort]++
		if r.Sort == lang.SortRule {
			types[m.w.Statements[r.Q].Type]++
		}
	}
	deps, err := m.dependencies()
	if err != nil {
		return exitBroken, err
	}
	e := man.Exports
	orEmpty := func(s []string) []string {
		if s == nil {
			return []string{}
		}
		return s
	}
	if m.r.json {
		return exitOK, writeJSON(m.r.out, map[string]any{
			"package": man.Package, "version": man.Version, "authors": authors, "defines": counts,
			"exports":   map[string]any{"kinds": orEmpty(e.Kinds), "links": orEmpty(e.Links), "valueTypes": orEmpty(e.ValueTypes)},
			"dependsOn": deps,
		})
	}
	var defines []string
	for _, s := range []struct {
		n    int
		word string
	}{
		{counts[lang.SortKind], "kind"},
		{counts[lang.SortValueType], "value type"},
		{counts[lang.SortLink], "link"},
		{types[lang.RuleConstraint], "constraint rule"},
		{types[lang.RuleDerivative], "derivative rule"},
		{counts[lang.SortAction], "action"},
		{counts[lang.SortDoc], "doc"},
	} {
		if s.n > 0 {
			defines = append(defines, plural(s.n, s.word, ""))
		}
	}
	text := strings.Join(defines, ", ")
	if text == "" {
		text = "nothing yet"
	}
	rows := [][]string{{"authors:", strings.Join(authors, ", ")}, {"defines:", text}}
	exported := false
	for _, g := range []struct {
		key   string
		names []string
	}{{"exports kinds:", e.Kinds}, {"exports links:", e.Links}, {"exports value types:", e.ValueTypes}} {
		if len(g.names) > 0 {
			rows = append(rows, []string{g.key, strings.Join(g.names, ", ")})
			exported = true
		}
	}
	if !exported {
		rows = append(rows, []string{"exports:", "nothing"})
	}
	for _, d := range deps {
		uses := "uses nothing"
		if len(d.Uses) > 0 {
			uses = "uses " + strings.Join(d.Uses, ", ")
		}
		rows = append(rows, []string{"depends on:", d.Package + " " + d.Range + ", " + uses})
	}
	return exitOK, writeLines(m.r.out, append([]string{man.Package + " " + man.Version}, table(rows, 2)...))
}

// relate tells how one kind relates to another: whether it is the other
// kind, and the shortest chains of links that connect it to the other. The
// exit code is exitProblems when neither holds, so the kinds are unrelated.
func (m modelView) relate(aName, bName string) (int, error) {
	a, err := m.find(aName, lang.SortKind)
	if err != nil {
		return exitBroken, err
	}
	b, err := m.find(bName, lang.SortKind)
	if err != nil {
		return exitBroken, err
	}
	holds := world.IsA(m.w, a.Q, b.Q)
	why := m.isAReasons(a.Q, b.Q)
	paths := m.paths(a.Q, b.Q)
	code := exitOK
	if !holds && len(paths) == 0 {
		code = exitProblems
	}
	if m.r.json {
		if why == nil {
			why = []string{}
		}
		if paths == nil {
			paths = [][]string{}
		}
		return code, writeJSON(m.r.out, map[string]any{
			"kind": a.Q.Name, "other": b.Q.Name,
			"isA":   map[string]any{"holds": holds, "because": why},
			"paths": paths,
		})
	}
	isA := "no: nothing makes " + article(a.Q.Name) + " " + article(b.Q.Name)
	switch {
	case holds && a.Q == b.Q:
		isA = "yes: it is the same kind"
	case holds:
		isA = "yes: " + strings.Join(why, ", and ")
	}
	rows := [][]string{{"is a:", isA}}
	for i, p := range paths {
		key := ""
		if i == 0 {
			key = "links:"
		}
		rows = append(rows, []string{key, strings.Join(p, "  ")})
	}
	if len(paths) == 0 {
		rows = append(rows, []string{"links:", "no links connect " + a.Q.Name + " to " + b.Q.Name})
	}
	return code, writeLines(m.r.out, table(rows, 2))
}

// explainAction tells what an action works on, what it takes, and which
// identities can do it.
func (m modelView) explainAction(a lang.Action) error {
	takes := make([]string, 0, len(a.Takes))
	for _, t := range a.Takes {
		takes = append(takes, t.Name)
	}
	by := make([]string, 0, len(a.By))
	for _, b := range a.By {
		by = append(by, b.Kind.Name)
	}
	if m.r.json {
		return writeJSON(m.r.out, struct {
			Name        string   `json:"name"`
			Sort        string   `json:"sort"`
			Definition  string   `json:"definition"`
			ActsOn      string   `json:"actsOn"`
			Takes       []string `json:"takes"`
			By          []string `json:"by"`
			Examples    []string `json:"examples,omitzero"`
			NotExamples []string `json:"notExamples,omitzero"`
		}{
			Name: a.Q.Name, Sort: string(lang.SortAction), Definition: strings.TrimSpace(a.Definition),
			ActsOn: a.ActsOn.Name, Takes: takes, By: by, Examples: a.Examples, NotExamples: a.NotExamples,
		})
	}
	lines := []string{a.Q.Name + " (Action)"}
	if d := strings.TrimSpace(a.Definition); d != "" {
		lines = append(lines, "  "+d)
	}
	about := [][]string{{"acts on:", a.ActsOn.Name}}
	if len(takes) > 0 {
		about = append(about, []string{"takes:", strings.Join(takes, ", ")})
	}
	about = append(about, []string{"by:", strings.Join(by, ", ")})
	if len(a.Examples) > 0 {
		about = append(about, []string{"examples:", strings.Join(a.Examples, ", ")})
	}
	if len(a.NotExamples) > 0 {
		about = append(about, []string{"not examples:", strings.Join(a.NotExamples, "; ")})
	}
	for _, l := range table(about, 2) {
		lines = append(lines, "  "+l)
	}
	return writeLines(m.r.out, lines)
}
