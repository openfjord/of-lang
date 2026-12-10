// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/uimap"
)

// ReadStylesheetArgs names a stylesheet of a package.
type ReadStylesheetArgs struct {
	Package    definitions.Package
	Stylesheet string
}

// ReadStylesheetResult is a stylesheet as text and as plain data, with what
// is wrong with it.
type ReadStylesheetResult struct {
	Text     string
	Object   map[string]any
	Version  string
	Problems []Problem
}

// ReadStylesheet reads one stylesheet of a package.
func ReadStylesheet(deps definitions.Dependencies, ctx context.Context, args ReadStylesheetArgs) (ReadStylesheetResult, error) {
	if !uimap.IsStylesheetName(args.Stylesheet) {
		return ReadStylesheetResult{}, fmt.Errorf("stylesheet %s: %w", args.Stylesheet, ErrNotFound)
	}
	data, err := fs.ReadFile(args.Package.Files, uimap.StylesheetPath(args.Stylesheet))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return ReadStylesheetResult{}, fmt.Errorf("stylesheet %s: %w", args.Stylesheet, ErrNotFound)
	case err != nil:
		return ReadStylesheetResult{}, fmt.Errorf("read stylesheet %s: %w", args.Stylesheet, err)
	}
	object := map[string]any{}
	_ = yaml.Unmarshal(data, &object)
	drawn, err := DrawMap(deps, ctx, DrawMapArgs{Package: args.Package, Stylesheet: args.Stylesheet})
	if err != nil {
		return ReadStylesheetResult{}, err
	}
	return ReadStylesheetResult{
		Text: string(data), Object: object, Version: drawn.Map.Version, Problems: drawn.Map.Problems,
	}, nil
}

// WriteStylesheetArgs is a stylesheet to write: its text, or its plain
// data.
type WriteStylesheetArgs struct {
	Package     definitions.Package
	Stylesheet  string
	BaseVersion string
	Text        *string
	Object      map[string]any
}

// WriteStylesheet writes a stylesheet, making it when it does not exist.
// With plain data, each key whose value did not change keeps its text and
// its comments.
func WriteStylesheet(deps definitions.Dependencies, ctx context.Context, args WriteStylesheetArgs) (EditResult, error) {
	if !uimap.IsStylesheetName(args.Stylesheet) {
		return EditResult{}, BadEditError{Reason: fmt.Sprintf("%s is not a name of a stylesheet: lowercase letters, digits and hyphens, starting with a letter", args.Stylesheet)}
	}
	if err := checkVersion(args.Package, args.BaseVersion); err != nil {
		return EditResult{}, err
	}
	file := uimap.StylesheetPath(args.Stylesheet)
	var data []byte
	switch {
	case args.Text != nil:
		data = []byte(*args.Text)
	case args.Object != nil:
		old, err := fs.ReadFile(args.Package.Files, file)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return EditResult{}, fmt.Errorf("read %s: %w", file, err)
		}
		merged, err := mergeStylesheet(old, args.Object)
		if err != nil {
			return EditResult{}, err
		}
		data = merged
	default:
		return EditResult{}, BadEditError{Reason: "give the stylesheet as text or as an object"}
	}
	if err := deps.MakePackageFolder(ctx, args.Package, uimap.StylesDir); err != nil {
		return EditResult{}, err
	}
	if err := deps.WritePackageFile(ctx, args.Package, file, data); err != nil {
		return EditResult{}, fmt.Errorf("write %s: %w", file, err)
	}
	return checkAfterEdit(deps, ctx, args.Package)
}

// DeleteStylesheetArgs names a stylesheet to remove.
type DeleteStylesheetArgs struct {
	Package     definitions.Package
	Stylesheet  string
	BaseVersion string
}

// DeleteStylesheet removes the file of a stylesheet.
func DeleteStylesheet(deps definitions.Dependencies, ctx context.Context, args DeleteStylesheetArgs) (EditResult, error) {
	if !uimap.IsStylesheetName(args.Stylesheet) {
		return EditResult{}, fmt.Errorf("stylesheet %s: %w", args.Stylesheet, ErrNotFound)
	}
	if err := checkVersion(args.Package, args.BaseVersion); err != nil {
		return EditResult{}, err
	}
	file := uimap.StylesheetPath(args.Stylesheet)
	if _, err := fs.Stat(args.Package.Files, file); err != nil {
		return EditResult{}, fmt.Errorf("stylesheet %s: %w", args.Stylesheet, ErrNotFound)
	}
	if err := deps.RemovePackageFile(ctx, args.Package, file); err != nil {
		return EditResult{}, err
	}
	return checkAfterEdit(deps, ctx, args.Package)
}

// stylesheetKeyOrder is the order of the keys that a stylesheet does not
// have yet.
var stylesheetKeyOrder = []string{"title", "description", "show", "hide", "order", "groups", "style", "anchors", "css"}

// mergeStylesheet writes plain data over a stylesheet's text: a key whose
// value is the same keeps its node, with its comments; a changed key gets a
// new value; a key that the data leaves out goes.
func mergeStylesheet(old []byte, object map[string]any) ([]byte, error) {
	var doc yaml.Node
	if len(bytes.TrimSpace(old)) > 0 {
		if err := yaml.Unmarshal(old, &doc); err != nil {
			doc = yaml.Node{}
		}
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
	}
	top := doc.Content[0]
	var kept []*yaml.Node
	for i := 0; i+1 < len(top.Content); i += 2 {
		k, v := top.Content[i], top.Content[i+1]
		want, ok := object[k.Value]
		if !ok {
			continue
		}
		next, err := makeValueNode(v, want)
		if err != nil {
			return nil, err
		}
		kept = append(kept, k, next)
	}
	for _, key := range stylesheetKeyOrder {
		want, ok := object[key]
		if !ok || slices.ContainsFunc(kept, func(n *yaml.Node) bool { return n.Value == key }) {
			continue
		}
		next, err := makeValueNode(nil, want)
		if err != nil {
			return nil, err
		}
		kept = append(kept, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, next)
	}
	top.Content = kept
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, fmt.Errorf("write the stylesheet: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("write the stylesheet: %w", err)
	}
	return buf.Bytes(), nil
}

// makeValueNode returns the node of a value: the old node when it holds the
// same value, so its comments stay, or else a new one. A new anchors
// mapping keeps the order of the boxes that it had.
func makeValueNode(old *yaml.Node, want any) (*yaml.Node, error) {
	if old != nil {
		var have any
		if old.Decode(&have) == nil && reflect.DeepEqual(normalize(have), normalize(want)) {
			return old, nil
		}
	}
	var n yaml.Node
	if err := n.Encode(want); err != nil {
		return nil, fmt.Errorf("write the stylesheet: %w", err)
	}
	if old != nil && old.Kind == yaml.MappingNode && n.Kind == yaml.MappingNode {
		n.Content = keepKeyOrder(old, n.Content)
	}
	return &n, nil
}

// keepKeyOrder orders the pairs of a new mapping as the old mapping had
// them; new keys go at the end.
func keepKeyOrder(old *yaml.Node, pairs []*yaml.Node) []*yaml.Node {
	rank := func(key string) int {
		for i := 0; i+1 < len(old.Content); i += 2 {
			if old.Content[i].Value == key {
				return i
			}
		}
		return len(old.Content)
	}
	type pair struct{ k, v *yaml.Node }
	var ps []pair
	for i := 0; i+1 < len(pairs); i += 2 {
		ps = append(ps, pair{pairs[i], pairs[i+1]})
	}
	slices.SortStableFunc(ps, func(a, b pair) int { return rank(a.k.Value) - rank(b.k.Value) })
	out := make([]*yaml.Node, 0, len(pairs))
	for _, p := range ps {
		out = append(out, p.k, p.v)
	}
	return out
}

// normalize makes values from YAML and from JSON comparable: every number
// a float64, every mapping a map[string]any.
func normalize(v any) any {
	switch t := v.(type) {
	case int:
		return float64(t)
	case int64:
		return float64(t)
	case uint64:
		return float64(t)
	case float32:
		return float64(t)
	case []any:
		out := make([]any, len(t))
		for i, x := range t {
			out[i] = normalize(x)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, x := range t {
			out[k] = normalize(x)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(t))
		for k, x := range t {
			out[fmt.Sprint(k)] = normalize(x)
		}
		return out
	default:
		return v
	}
}
