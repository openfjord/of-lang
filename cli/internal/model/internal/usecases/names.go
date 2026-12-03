// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/lang"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/load"
)

// listDefined returns the names the root package defines, in the order its
// files define them, each with what it is.
func listDefined(l load.Loaded) []lang.Ref {
	w := l.World
	root := w.Packages[w.Root]
	var out []lang.Ref
	for _, path := range root.Files {
		for _, e := range l.Files[path].Entries {
			d, ok := root.Defs[e.Name]
			if !ok || d.InverseOf != "" || slices.ContainsFunc(out, func(r lang.Ref) bool { return r.Q.Name == e.Name }) {
				continue
			}
			q := definitions.QName{Pkg: w.Root, Name: e.Name}
			if !isInWorld(w, d.Sort, q) {
				continue
			}
			out = append(out, lang.Ref{Sort: d.Sort, Q: q})
		}
	}
	return out
}

// isInWorld reports whether a definition is in the world. A pending change can
// remove a definition that a file still names.
func isInWorld(w definitions.World, s definitions.Sort, q definitions.QName) bool {
	var ok bool
	switch s {
	case definitions.SortKind:
		_, ok = w.Kinds[q]
	case definitions.SortLink:
		_, ok = w.Links[q]
	case definitions.SortValueType:
		_, ok = w.ValueTypes[q]
	case definitions.SortDoc:
		_, ok = w.Docs[q]
	case definitions.SortAction:
		_, ok = w.Actions[q]
	default:
		_, ok = w.Statements[q]
	}
	return ok
}

// listDefinedOfSort returns the names of one sort that the root package
// defines, in the order its files define them.
func listDefinedOfSort(l load.Loaded, s definitions.Sort) []definitions.QName {
	var out []definitions.QName
	for _, r := range listDefined(l) {
		if r.Sort == s {
			out = append(out, r.Q)
		}
	}
	return out
}

// findPackageRef looks up a name among the root package's definitions, for a
// derived link or kind that a file of facts need not import.
func findPackageRef(w definitions.World, name string) (lang.Ref, bool) {
	d, ok := w.Packages[w.Root].Defs[name]
	switch {
	case !ok:
		return lang.Ref{}, false
	case d.InverseOf != "":
		return lang.Ref{Sort: definitions.SortLink, Q: definitions.QName{Pkg: w.Root, Name: d.InverseOf}, Inverted: true}, true
	default:
		return lang.Ref{Sort: d.Sort, Q: definitions.QName{Pkg: w.Root, Name: name}}, true
	}
}

// find resolves a name the user gives: the kind Identity, a definition in
// the root package, or else a definition in the first package, in name
// order, that defines it.
func find(w definitions.World, name string, sorts ...definitions.Sort) (lang.Ref, error) {
	if name == lang.IdentityKind.Name && slices.Contains(sorts, definitions.SortKind) {
		return lang.Ref{Sort: definitions.SortKind, Q: lang.IdentityKind}, nil
	}
	if ref, ok := findPackageRef(w, name); ok && slices.Contains(sorts, ref.Sort) {
		return ref, nil
	}
	for _, pkg := range sortNames(w.Packages) {
		if d, ok := w.Packages[pkg].Defs[name]; ok && d.InverseOf == "" && slices.Contains(sorts, d.Sort) {
			return lang.Ref{Sort: d.Sort, Q: definitions.QName{Pkg: pkg, Name: name}}, nil
		}
	}
	words := make([]string, 0, len(sorts))
	for _, s := range sorts {
		words = append(words, addArticle(string(s)))
	}
	return lang.Ref{}, fmt.Errorf("%s is not %s of the package or its dependencies", name, joinOr(words))
}

func sortNames[V any](m map[string]V) []string {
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

func addArticle(word string) string {
	if word != "" && strings.ContainsRune("AEIOUaeiou", rune(word[0])) {
		return "an " + word
	}
	return "a " + word
}
