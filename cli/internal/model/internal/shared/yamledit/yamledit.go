// SPDX-License-Identifier: Apache-2.0

// Package yamledit edits the statements of a file in the YAML form as text,
// so that everything around an edited statement stays exactly as it was:
// comments, blank lines and the order of the keys. A statement's text runs
// from the comment lines right above its name to its last line.
package yamledit

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// ErrNoStatement is the error when a file has no statement with a name.
var ErrNoStatement = errors.New("no such statement")

// span is the lines of one statement, 0-based, end exclusive.
type span struct {
	name       string
	start, end int
}

// listSpans returns the statements of a file, in file order.
func listSpans(data []byte) ([]span, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("read the file: %w", err)
	}
	if len(doc.Content) == 0 {
		return nil, nil
	}
	top := doc.Content[0]
	if top.Kind != yaml.MappingNode {
		return nil, errors.New("the file is not a mapping of statements")
	}
	lines := splitLines(data)
	var out []span
	for i := 0; i+1 < len(top.Content); i += 2 {
		k := top.Content[i]
		start := k.Line - 1
		for start > 0 && isComment(lines[start-1]) {
			start--
		}
		out = append(out, span{name: k.Value, start: start})
	}
	for i := range out {
		end := len(lines)
		if i+1 < len(out) {
			end = out[i+1].start
		}
		for end > out[i].start+1 && strings.TrimSpace(lines[end-1]) == "" {
			end--
		}
		out[i].end = end
	}
	return out, nil
}

// splitLines returns the lines of a file, without their line ends.
func splitLines(data []byte) []string {
	s := strings.TrimSuffix(string(data), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// joinLines writes lines back, with a line end after the last.
func joinLines(lines []string) []byte {
	if len(lines) == 0 {
		return nil
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

// isComment says whether a line holds only a comment.
func isComment(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "#")
}

// findSpan returns the lines of a statement.
func findSpan(data []byte, name string) (span, []string, error) {
	spans, err := listSpans(data)
	if err != nil {
		return span{}, nil, err
	}
	for _, s := range spans {
		if s.name == name {
			return s, splitLines(data), nil
		}
	}
	return span{}, nil, fmt.Errorf("%s: %w", name, ErrNoStatement)
}

// ReadStatement returns the text of a statement, with the comment lines
// right above it, and its first line, 1-based.
func ReadStatement(data []byte, name string) (string, int, error) {
	s, lines, err := findSpan(data, name)
	if err != nil {
		return "", 0, err
	}
	return string(joinLines(lines[s.start:s.end])), s.start + 1, nil
}

// HasStatement says whether a file has a statement with a name.
func HasStatement(data []byte, name string) bool {
	_, _, err := findSpan(data, name)
	return err == nil
}

// ListNames returns the names of the statements of a file, in file order.
func ListNames(data []byte) ([]string, error) {
	spans, err := listSpans(data)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(spans))
	for _, s := range spans {
		out = append(out, s.name)
	}
	return out, nil
}

// ReplaceStatement puts new text in the place of a statement.
func ReplaceStatement(data []byte, name, text string) ([]byte, error) {
	s, lines, err := findSpan(data, name)
	if err != nil {
		return nil, err
	}
	out := append(append(append([]string{}, lines[:s.start]...), splitLines([]byte(text))...), lines[s.end:]...)
	return joinLines(out), nil
}

// DeleteStatement removes a statement, and the blank line after it.
func DeleteStatement(data []byte, name string) ([]byte, error) {
	s, lines, err := findSpan(data, name)
	if err != nil {
		return nil, err
	}
	end := s.end
	for end < len(lines) && strings.TrimSpace(lines[end]) == "" {
		end++
	}
	start := s.start
	if end == len(lines) {
		for start > 0 && strings.TrimSpace(lines[start-1]) == "" {
			start--
		}
	}
	return joinLines(append(append([]string{}, lines[:start]...), lines[end:]...)), nil
}

// InsertStatement adds text after a statement, or at the end of the file
// when after is "", with a blank line between.
func InsertStatement(data []byte, after, text string) ([]byte, error) {
	lines := splitLines(data)
	at := len(lines)
	if after != "" {
		s, _, err := findSpan(data, after)
		if err != nil {
			return nil, err
		}
		at = s.end
	}
	for at > 0 && at == len(lines) && strings.TrimSpace(lines[at-1]) == "" {
		lines = lines[:at-1]
		at--
	}
	block := splitLines([]byte(strings.TrimSpace(text) + "\n"))
	var out []string
	out = append(out, lines[:at]...)
	if at > 0 {
		out = append(out, "")
	}
	out = append(out, block...)
	if at < len(lines) {
		out = append(out, "")
		rest := lines[at:]
		for len(rest) > 0 && strings.TrimSpace(rest[0]) == "" {
			rest = rest[1:]
		}
		out = append(out, rest...)
	}
	return joinLines(out), nil
}

// EditStatement changes a statement through its YAML node: edit gets the
// statement's value, a mapping, and changes it. The statement is written
// again with its comments; the rest of the file stays as it was.
func EditStatement(data []byte, name string, edit func(value *yaml.Node) error) ([]byte, error) {
	return editValue(data, name, func(v *yaml.Node) error {
		if v.Kind != yaml.MappingNode {
			return fmt.Errorf("%s is not a mapping", name)
		}
		return edit(v)
	})
}

// editValue changes the value of a top-level key of a file through its
// node, and writes the key again.
func editValue(data []byte, name string, edit func(value *yaml.Node) error) ([]byte, error) {
	text, _, err := ReadStatement(data, name)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	top := doc.Content[0]
	if len(top.Content) < 2 {
		return nil, fmt.Errorf("%s has no value", name)
	}
	if err := edit(top.Content[1]); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, fmt.Errorf("write %s: %w", name, err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("write %s: %w", name, err)
	}
	return ReplaceStatement(data, name, buf.String())
}

// FindKey returns the value of a key in a mapping, or nil.
func FindKey(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// SetKey sets a key of a mapping, adding it at the end when it is missing.
func SetKey(m *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = value
			return
		}
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, value)
}

// RemoveKey removes a key of a mapping, if it is there.
func RemoveKey(m *yaml.Node, key string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return
		}
	}
}

// MakeScalar returns a node for a string.
func MakeScalar(v string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v}
}

// MakeFlowList returns a node for a list of strings, written in brackets.
func MakeFlowList(vs []string) *yaml.Node {
	n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Style: yaml.FlowStyle}
	for _, v := range vs {
		n.Content = append(n.Content, MakeScalar(v))
	}
	return n
}

// RenameNames replaces a name wherever a key or a value of the file is
// exactly that name, and returns how many places changed. Prose, such as a
// definition that holds the name inside a sentence, stays as it is.
func RenameNames(data []byte, from, to string) ([]byte, int, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, 0, fmt.Errorf("read the file: %w", err)
	}
	type place struct{ line, col int }
	var places []place
	var walk func(n *yaml.Node)
	walk = func(n *yaml.Node) {
		if n.Kind == yaml.ScalarNode && n.Value == from {
			places = append(places, place{n.Line - 1, n.Column - 1})
		}
		for _, c := range n.Content {
			walk(c)
		}
	}
	walk(&doc)
	lines := splitLines(data)
	// Later places first, so earlier columns stay right.
	slices.SortFunc(places, func(a, b place) int {
		if a.line != b.line {
			return b.line - a.line
		}
		return b.col - a.col
	})
	n := 0
	for _, p := range places {
		if p.line >= len(lines) {
			continue
		}
		line := lines[p.line]
		i := strings.Index(line[min(p.col, len(line)):], from)
		if i < 0 {
			continue
		}
		at := min(p.col, len(line)) + i
		lines[p.line] = line[:at] + to + line[at+len(from):]
		n++
	}
	if n == 0 {
		return data, 0, nil
	}
	return joinLines(lines), n, nil
}

// EnsureImport makes a file import a name from a place, such as
// file:names.of.yaml or pkg:@acme/org: it adds the name to the import of
// that place, or adds the import.
func EnsureImport(data []byte, from, name string) ([]byte, error) {
	if !HasStatement(data, "import") {
		block := "import:\n  - from: " + from + "\n    use: [" + name + "]\n"
		lines := splitLines(data)
		return joinLines(append(splitLines([]byte(block+"\n")), lines...)), nil
	}
	return editValue(data, "import", func(list *yaml.Node) error {
		if list.Kind != yaml.SequenceNode {
			return errors.New("import is not a list")
		}
		for _, it := range list.Content {
			if f := FindKey(it, "from"); f != nil && f.Value == from {
				use := FindKey(it, "use")
				if use == nil {
					SetKey(it, "use", MakeFlowList([]string{name}))
					return nil
				}
				for _, u := range use.Content {
					if u.Value == name {
						return nil
					}
				}
				use.Content = append(use.Content, MakeScalar(name))
				return nil
			}
		}
		entry := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		SetKey(entry, "from", MakeScalar(from))
		SetKey(entry, "use", MakeFlowList([]string{name}))
		list.Content = append(list.Content, entry)
		return nil
	})
}

// RemoveImport takes a name out of the import of a place, and the import
// out when it uses nothing else.
func RemoveImport(data []byte, from, name string) ([]byte, error) {
	if !HasStatement(data, "import") {
		return data, nil
	}
	return editValue(data, "import", func(list *yaml.Node) error {
		var kept []*yaml.Node
		for _, it := range list.Content {
			f := FindKey(it, "from")
			use := FindKey(it, "use")
			if f != nil && f.Value == from && use != nil {
				use.Content = slices.DeleteFunc(use.Content, func(u *yaml.Node) bool { return u.Value == name })
				if len(use.Content) == 0 {
					continue
				}
			}
			kept = append(kept, it)
		}
		list.Content = kept
		return nil
	})
}

// ListImports returns the places a file imports from, with the names it
// uses from each.
func ListImports(data []byte) map[string][]string {
	out := map[string][]string{}
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil || len(doc.Content) == 0 {
		return out
	}
	list := FindKey(doc.Content[0], "import")
	if list == nil {
		return out
	}
	for _, it := range list.Content {
		f := FindKey(it, "from")
		use := FindKey(it, "use")
		if f == nil || use == nil {
			continue
		}
		for _, u := range use.Content {
			out[f.Value] = append(out[f.Value], u.Value)
		}
	}
	return out
}
