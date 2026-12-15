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

// ReadViewFileArgs names a file of views/: a view or a stylesheet.
type ReadViewFileArgs struct {
	Package definitions.Package
	Name    string
}

// ReadViewFileResult is a file of views/ as text and as plain data, with
// what is wrong with it.
type ReadViewFileResult struct {
	Text     string
	Object   map[string]any
	Version  string
	Problems []Problem
}

// ReadViewFile reads one file of views/ of a package.
func ReadViewFile(deps definitions.Dependencies, ctx context.Context, args ReadViewFileArgs) (ReadViewFileResult, error) {
	if !uimap.IsName(args.Name) {
		return ReadViewFileResult{}, fmt.Errorf("%s: %w", args.Name, ErrNotFound)
	}
	file := uimap.FilePath(args.Name)
	data, err := fs.ReadFile(args.Package.Files, file)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return ReadViewFileResult{}, fmt.Errorf("%s: %w", args.Name, ErrNotFound)
	case err != nil:
		return ReadViewFileResult{}, fmt.Errorf("read %s: %w", file, err)
	}
	object := map[string]any{}
	_ = yaml.Unmarshal(data, &object)
	views, err := uimap.ReadViews(args.Package.Files)
	if err != nil {
		return ReadViewFileResult{}, err
	}
	l, _, err := loadLeniently(deps, ctx, args.Package)
	if err != nil {
		return ReadViewFileResult{}, err
	}
	version, err := hashFiles(args.Package.Files)
	if err != nil {
		return ReadViewFileResult{}, err
	}
	problems := []Problem{}
	for _, p := range uimap.Check(l, views) {
		if p.File == file {
			problems = append(problems, p)
		}
	}
	return ReadViewFileResult{Text: string(data), Object: object, Version: version, Problems: problems}, nil
}

// WriteViewFileArgs is a file of views/ to write: its text, or its plain
// data.
type WriteViewFileArgs struct {
	Package     definitions.Package
	Name        string
	BaseVersion string
	Text        *string
	Object      map[string]any
}

// WriteViewFile writes a file of views/, making it when it does not exist.
// With plain data, each key whose value did not change keeps its text and
// its comments.
func WriteViewFile(deps definitions.Dependencies, ctx context.Context, args WriteViewFileArgs) (EditResult, error) {
	if !uimap.IsName(args.Name) {
		return EditResult{}, BadEditError{Reason: fmt.Sprintf("%s is not a name of a file of views/: lowercase letters, digits and hyphens, starting with a letter", args.Name)}
	}
	if err := checkVersion(args.Package, args.BaseVersion); err != nil {
		return EditResult{}, err
	}
	file := uimap.FilePath(args.Name)
	var data []byte
	switch {
	case args.Text != nil:
		data = []byte(*args.Text)
	case args.Object != nil:
		old, err := fs.ReadFile(args.Package.Files, file)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return EditResult{}, fmt.Errorf("read %s: %w", file, err)
		}
		merged, err := mergeViewFile(old, args.Object)
		if err != nil {
			return EditResult{}, err
		}
		data = merged
	default:
		return EditResult{}, BadEditError{Reason: "give the file as text or as an object"}
	}
	if err := deps.MakePackageFolder(ctx, args.Package, uimap.ViewsDir); err != nil {
		return EditResult{}, err
	}
	if err := writeFiles(deps, ctx, args.Package, "edit "+file, map[string][]byte{file: data}, nil); err != nil {
		return EditResult{}, err
	}
	return checkAfterEdit(deps, ctx, args.Package)
}

// DeleteViewFileArgs names a file of views/ to remove.
type DeleteViewFileArgs struct {
	Package     definitions.Package
	Name        string
	BaseVersion string
}

// DeleteViewFile removes a file of views/.
func DeleteViewFile(deps definitions.Dependencies, ctx context.Context, args DeleteViewFileArgs) (EditResult, error) {
	if !uimap.IsName(args.Name) {
		return EditResult{}, fmt.Errorf("%s: %w", args.Name, ErrNotFound)
	}
	if err := checkVersion(args.Package, args.BaseVersion); err != nil {
		return EditResult{}, err
	}
	file := uimap.FilePath(args.Name)
	if _, err := fs.Stat(args.Package.Files, file); err != nil {
		return EditResult{}, fmt.Errorf("%s: %w", args.Name, ErrNotFound)
	}
	if err := writeFiles(deps, ctx, args.Package, "remove "+file, nil, []string{file}); err != nil {
		return EditResult{}, err
	}
	return checkAfterEdit(deps, ctx, args.Package)
}

// viewKeyOrder is the order of the keys that a file of views/ does not
// have yet.
var viewKeyOrder = []string{"is", "title", "description", "stylesheet", "extends", "show", "hide", "order", "groups", "style", "anchors", "css"}

// mergeViewFile writes plain data over the text of a file of views/: a key whose
// value is the same keeps its node, with its comments; a changed key gets a
// new value; a key that the data leaves out goes.
func mergeViewFile(old []byte, object map[string]any) ([]byte, error) {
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
	for _, key := range viewKeyOrder {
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
		return nil, fmt.Errorf("write the file: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("write the file: %w", err)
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
		return nil, fmt.Errorf("write the file: %w", err)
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
