// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"
	"fmt"
	"io/fs"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/diag"
	"github.com/openfjord/of-lang/cli/internal/model/load"
	"github.com/openfjord/of-lang/cli/internal/model/source"
)

// InitDefaultsParams gives the words that a new package's name is made
// from: where the package lives, as its caller sees it, and the place around
// that. For a package in a folder, they are the names of the folder and of
// the folder above it.
type InitDefaultsParams struct {
	Place       string
	AroundPlace string
}

// InitPackageParams are the answers for the new package.
type InitPackageParams struct {
	Name      string
	Version   string
	Authors   []string
	Namespace string
}

var notName = regexp.MustCompile(`[^a-z0-9-]+`)

// InitDefaultsOf returns the answers that a new package is offered: a name
// from its place and the place around it, the first version, the default
// author, and a namespace from the name. It is an error when the package
// exists already.
func InitDefaultsOf(ctx context.Context, deps Dependencies, p InitDefaultsParams) (InitDefaults, error) {
	if err := notAPackage(ctx, deps); err != nil {
		return InitDefaults{}, err
	}
	pkg := nameFrom(p.Place)
	if pkg == "" {
		pkg = "package"
	}
	full := pkg
	if scope := nameFrom(p.AroundPlace); scope != "" {
		full = "@" + scope + "/" + pkg
	}
	return InitDefaults{Name: full, Version: "0.1.0", Authors: deps.DefaultAuthor(ctx), Namespace: pkg}, nil
}

// InitPackage writes package.yaml, makes defs/, examples/ and tests/, and
// checks the new package.
func InitPackage(ctx context.Context, deps Dependencies, p InitPackageParams) ([]diag.Diagnostic, error) {
	if err := notAPackage(ctx, deps); err != nil {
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
	if err := deps.WritePackageFile(ctx, "package.yaml", []byte(b.String())); err != nil {
		return nil, fmt.Errorf("write package.yaml: %w", err)
	}
	for _, sub := range []string{"defs", "examples", "tests"} {
		if err := deps.MakePackageFolder(ctx, sub); err != nil {
			return nil, fmt.Errorf("make %s/: %w", sub, err)
		}
	}
	_, ds, err := checkVersion(ctx, deps, source.WithChange)
	return ds, err
}

func notAPackage(ctx context.Context, deps Dependencies) error {
	pkg, err := deps.ReadPackage(ctx)
	if err != nil {
		return err
	}
	for _, name := range load.ManifestNames {
		if _, err := fs.Stat(pkg.Files, name); err == nil {
			return fmt.Errorf("%s is already a package: it has %s", pkg.Origin, name)
		}
	}
	return nil
}

// nameFrom makes a package name, or one part of it, from a word:
// lowercase letters, digits and hyphens, with a letter first.
func nameFrom(word string) string {
	s := notName.ReplaceAllString(strings.ToLower(word), "-")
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
