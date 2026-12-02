// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/load"
	"github.com/openfjord/of-lang/cli/internal/model/source"
)

// InitDefaultsParams names the folder of the new package.
type InitDefaultsParams struct {
	Dir string
}

// InitPackageParams are the answers for a new package in Dir.
type InitPackageParams struct {
	Dir        string
	Name       string
	Version    string
	Authors    []string
	Namespace  string
	SearchDirs []string
}

var notName = regexp.MustCompile(`[^a-z0-9-]+`)

// InitDefaultsOf returns the answers that pkg init offers for a package in a
// folder: a name from the folder and the folder above it, the first version,
// the author that the user's tools know, and a namespace from the name. It is
// an error when the folder is already a package.
func InitDefaultsOf(_ context.Context, deps Dependencies, p InitDefaultsParams) (InitDefaults, error) {
	if err := notAPackage(deps, p.Dir); err != nil {
		return InitDefaults{}, err
	}
	pkg := nameFrom(filepath.Base(p.Dir))
	if pkg == "" {
		pkg = "package"
	}
	full := pkg
	if scope := nameFrom(filepath.Base(filepath.Dir(p.Dir))); scope != "" {
		full = "@" + scope + "/" + pkg
	}
	return InitDefaults{Name: full, Version: "0.1.0", Authors: deps.DefaultAuthor(), Namespace: pkg}, nil
}

// InitPackage writes package.yaml, makes defs/, examples/ and tests/, and
// checks the new package.
func InitPackage(_ context.Context, deps Dependencies, p InitPackageParams) ([]diag.Diagnostic, error) {
	if err := notAPackage(deps, p.Dir); err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "package: %s\n", strconv.Quote(p.Name))
	fmt.Fprintf(&b, "version: %s\n", yamlText(p.Version))
	b.WriteString("authors:\n")
	for _, a := range p.Authors {
		fmt.Fprintf(&b, "  - %s\n", yamlText(a))
	}
	fmt.Fprintf(&b, "rdfNamespace: %s\n", yamlText(p.Namespace))
	if err := deps.WriteFile(filepath.Join(p.Dir, "package.yaml"), []byte(b.String())); err != nil {
		return nil, fmt.Errorf("write package.yaml: %w", err)
	}
	for _, sub := range []string{"defs", "examples", "tests"} {
		if err := deps.MakeDir(filepath.Join(p.Dir, sub)); err != nil {
			return nil, fmt.Errorf("make %s/: %w", sub, err)
		}
	}
	_, ds, err := checkVersion(deps, p.Dir, p.SearchDirs, source.WithChange)
	return ds, err
}

func notAPackage(deps Dependencies, dir string) error {
	for _, name := range load.ManifestNames {
		if deps.Exists(filepath.Join(dir, name)) {
			return fmt.Errorf("%s is already a package: it has %s", dir, name)
		}
	}
	return nil
}

// nameFrom makes a package name, or one part of it, from a folder name:
// lowercase letters, digits and hyphens, with a letter first.
func nameFrom(folder string) string {
	s := notName.ReplaceAllString(strings.ToLower(folder), "-")
	s = strings.TrimLeft(s, "-0123456789")
	return strings.TrimRight(s, "-")
}

// yamlText writes a string as a YAML scalar, with quotes only when YAML
// needs them.
func yamlText(s string) string {
	out, err := yaml.Marshal(s)
	if err != nil {
		return strconv.Quote(s)
	}
	return strings.TrimSpace(string(out))
}
