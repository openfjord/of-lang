// SPDX-License-Identifier: Apache-2.0

package load

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"go.yaml.in/yaml/v3"
)

var (
	packageNamePattern = regexp.MustCompile(`^(@[a-z][a-z0-9-]*/)?[a-z][a-z0-9-]*$`)
	versionPattern     = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)
	tagNamePattern     = regexp.MustCompile(`^[a-z][A-Za-z0-9]*$`)
	// authorPattern reads "Name <email> (url)"; the email and the web
	// address are optional.
	authorPattern = regexp.MustCompile(`^([^<>()]*?)\s*(?:<([^<>]*)>)?\s*(?:\(([^()]*)\))?$`)
	emailPattern  = regexp.MustCompile(`^[^@\s<>()]+@[^@\s<>()]+$`)
)

func parseManifest(path string, data []byte) (definitions.Manifest, []definitions.Diagnostic) {
	root, ds := source.ParseDocument(path, data)
	if root == nil {
		return definitions.Manifest{}, append(ds, diag.Make(definitions.Pos{File: path}, "PK4", "the manifest is empty"))
	}
	mm, ok := source.ReadMap(path, root, &ds)
	if !ok {
		return definitions.Manifest{}, ds
	}
	keys := []string{"package", "version", "authors", "rdfNamespace", "purpose", "dependsOn", "exports", "openFor", "tags"}
	reportUnknownKeys(mm, keys, "PK4", &ds)
	m := definitions.Manifest{Pos: mm.Pos, DependsOn: map[string]string{}}
	m.Package = readManifestText(mm, "package", &ds)
	m.Version = readManifestText(mm, "version", &ds)
	m.Authors = parseAuthors(path, mm, &ds)
	m.RDFNamespace = readManifestText(mm, "rdfNamespace", &ds)
	m.Purpose = definitions.PurposeKnowledge
	if n, ok := source.Get(mm, "purpose"); ok {
		p, ok := source.ReadScalar(path, n, &ds)
		switch {
		case !ok:
		case p == definitions.PurposeBlueprint || p == definitions.PurposeKnowledge:
			m.Purpose = p
		default:
			if np, old := definitions.NewPurpose(p); old {
				ds = append(ds, diag.Make(source.Locate(path, n), "PK18", "purpose %s is the old name of %s: rename it", p, np))
			} else {
				ds = append(ds, diag.Make(source.Locate(path, n), "PK18", "purpose is blueprint or knowledge, not %q", p))
			}
		}
	}
	if m.Package != "" && !packageNamePattern.MatchString(m.Package) {
		ds = append(ds, diag.Make(mm.Pos, "PK6", "package name %s must be lowercase letters, digits and hyphens, with a letter first, and an optional @namespace/ before it", m.Package))
	}
	if m.Version != "" && !versionPattern.MatchString(m.Version) {
		ds = append(ds, diag.Make(mm.Pos, "PK5", "version must be MAJOR.MINOR.PATCH, such as 1.2.3, not %q", m.Version))
	}
	if n, ok := source.Get(mm, "dependsOn"); ok {
		if dm, ok := source.ReadMap(path, n, &ds); ok {
			for _, p := range dm.Pairs {
				r, ok := source.ReadScalar(path, p.Value, &ds)
				if !ok {
					continue
				}
				if !packageNamePattern.MatchString(p.Key) {
					ds = append(ds, diag.Make(p.Pos, "PK7", "%s is not a full package name", p.Key))
				}
				if !isValidRange(r) {
					ds = append(ds, diag.Make(p.Pos, "PK9", "version range %q must be 1.2.3, ^1.2, ^1.2.3, ~1.2 or ~1.2.3", r))
				}
				m.DependsOn[p.Key] = r
			}
		}
	}
	if n, ok := source.Get(mm, "exports"); ok {
		if em, ok := source.ReadMap(path, n, &ds); ok {
			reportUnknownKeys(em, []string{"kinds", "links", "valueTypes", "actors"}, "PK4", &ds)
			m.Exports.Kinds = readOptionalStrings(path, em, "kinds", &ds)
			m.Exports.Links = readOptionalStrings(path, em, "links", &ds)
			m.Exports.ValueTypes = readOptionalStrings(path, em, "valueTypes", &ds)
			m.Exports.Actors = readOptionalStrings(path, em, "actors", &ds)
		}
	}
	if n, ok := source.Get(mm, "openFor"); ok {
		m.OpenFor = parseOpenFor(path, n, &ds)
	}
	if n, ok := source.Get(mm, "tags"); ok {
		m.Tags = parseTags(path, n, &ds)
	}
	return m, ds
}

// parseAuthors reads authors: a list where each item is the text
// "Name <email> (url)", or a mapping with name, email and url.
func parseAuthors(path string, m source.Map, ds *[]definitions.Diagnostic) []definitions.Author {
	n, ok := source.Get(m, "authors")
	if !ok {
		*ds = append(*ds, diag.Make(m.Pos, "PK4", "the manifest needs authors:"))
		return nil
	}
	items, ok := readSequence(path, n, ds)
	if !ok {
		return nil
	}
	if len(items) == 0 {
		*ds = append(*ds, diag.Make(source.Locate(path, n), "PK17", "authors lists one author or more"))
	}
	var out []definitions.Author
	for _, item := range items {
		a, ok := parseAuthor(path, item, ds)
		if ok {
			out = append(out, a)
		}
	}
	return out
}

func parseAuthor(path string, n *yaml.Node, ds *[]definitions.Diagnostic) (definitions.Author, bool) {
	a := definitions.Author{Pos: source.Locate(path, n)}
	if n.Kind == yaml.ScalarNode {
		parts := authorPattern.FindStringSubmatch(n.Value)
		if parts == nil || parts[1] == "" {
			*ds = append(*ds, diag.Make(a.Pos, "PK17", "author %q must be a name, then an optional <email>, then an optional (web address)", n.Value))
			return a, false
		}
		a.Name, a.Email, a.URL = parts[1], parts[2], parts[3]
	} else {
		am, ok := source.ReadMap(path, n, ds)
		if !ok {
			return a, false
		}
		reportUnknownKeys(am, []string{"name", "email", "url"}, "PK17", ds)
		a.Name, _ = source.GetScalar(am, "name", ds)
		a.Email, _ = source.GetScalar(am, "email", ds)
		a.URL, _ = source.GetScalar(am, "url", ds)
		if a.Name == "" {
			*ds = append(*ds, diag.Make(a.Pos, "PK17", "an author needs a name"))
			return a, false
		}
	}
	valid := true
	if a.Email != "" && !emailPattern.MatchString(a.Email) {
		*ds = append(*ds, diag.Make(a.Pos, "PK17", "%q is not an email address", a.Email))
		valid = false
	}
	if a.URL != "" {
		if u, err := url.Parse(a.URL); err != nil || !u.IsAbs() {
			*ds = append(*ds, diag.Make(a.Pos, "PK17", "%q is not an absolute web address", a.URL))
			valid = false
		}
	}
	return a, valid
}

func readManifestText(m source.Map, key string, ds *[]definitions.Diagnostic) string {
	s, ok := source.GetScalar(m, key, ds)
	if !ok || s == "" {
		*ds = append(*ds, diag.Make(m.Pos, "PK4", "the manifest needs %s:", key))
		return ""
	}
	return s
}

func parseOpenFor(path string, n *yaml.Node, ds *[]definitions.Diagnostic) []definitions.OpenPoint {
	items, ok := readSequence(path, n, ds)
	if !ok {
		return nil
	}
	var out []definitions.OpenPoint
	for _, item := range items {
		om, ok := source.ReadMap(path, item, ds)
		if !ok {
			continue
		}
		reportUnknownKeys(om, []string{"extend", "under"}, "PK13", ds)
		p := definitions.OpenPoint{Pos: om.Pos}
		p.Extend, _ = source.GetScalar(om, "extend", ds)
		p.Under, _ = source.GetScalar(om, "under", ds)
		if (p.Extend == "") == (p.Under == "") {
			*ds = append(*ds, diag.Make(om.Pos, "PK13", "an extension point is either extend: a kind or under: a link"))
			continue
		}
		out = append(out, p)
	}
	return out
}

func parseTags(path string, n *yaml.Node, ds *[]definitions.Diagnostic) []definitions.TagDecl {
	items, ok := readSequence(path, n, ds)
	if !ok {
		return nil
	}
	var out []definitions.TagDecl
	seen := map[string]bool{}
	for _, item := range items {
		tm, ok := source.ReadMap(path, item, ds)
		if !ok {
			continue
		}
		reportUnknownKeys(tm, []string{"name", "description"}, "PK15", ds)
		t := definitions.TagDecl{Pos: tm.Pos}
		t.Name, _ = source.GetScalar(tm, "name", ds)
		t.Description, _ = source.GetScalar(tm, "description", ds)
		switch {
		case t.Name == "" || t.Description == "":
			*ds = append(*ds, diag.Make(tm.Pos, "PK15", "a tag needs a name and a description"))
			continue
		case seen[t.Name]:
			*ds = append(*ds, diag.Make(tm.Pos, "PK15", "the tag %s is declared twice", t.Name))
			continue
		case !tagNamePattern.MatchString(t.Name):
			*ds = append(*ds, diag.Make(tm.Pos, "TG2", "the tag %s must be lowerCamelCase", t.Name))
		}
		seen[t.Name] = true
		out = append(out, t)
	}
	return out
}

func readOptionalStrings(path string, m source.Map, key string, ds *[]definitions.Diagnostic) []string {
	n, ok := source.Get(m, key)
	if !ok {
		return nil
	}
	s, _ := source.ReadStrings(path, n, ds)
	return s
}

func isValidRange(r string) bool {
	_, _, ok := parseRange(r)
	return ok
}

// parseRange turns a version range into an inclusive lower and an exclusive
// upper version.
func parseRange(r string) ([3]int, [3]int, bool) {
	switch {
	case strings.HasPrefix(r, "^"):
		v, parts, ok := parseVersion(strings.TrimPrefix(r, "^"))
		if !ok {
			return v, v, false
		}
		hi := [3]int{v[0] + 1, 0, 0}
		if v[0] == 0 && parts > 1 {
			hi = [3]int{0, v[1] + 1, 0}
		}
		return v, hi, true
	case strings.HasPrefix(r, "~"):
		v, _, ok := parseVersion(strings.TrimPrefix(r, "~"))
		return v, [3]int{v[0], v[1] + 1, 0}, ok
	default:
		v, parts, ok := parseVersion(r)
		if parts != 3 {
			return v, v, false
		}
		return v, [3]int{v[0], v[1], v[2] + 1}, ok
	}
}

func parseVersion(s string) ([3]int, int, bool) {
	var v [3]int
	parts := strings.Split(s, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return v, 0, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, 0, false
		}
		v[i] = n
	}
	return v, len(parts), true
}

func isVersionInRange(r, version string) bool {
	lo, hi, ok := parseRange(r)
	if !ok {
		return false
	}
	v, parts, ok := parseVersion(version)
	if !ok || parts != 3 {
		return false
	}
	return compareVersions(v, lo) >= 0 && compareVersions(v, hi) < 0
}

func compareVersions(a, b [3]int) int {
	for i := range a {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}
