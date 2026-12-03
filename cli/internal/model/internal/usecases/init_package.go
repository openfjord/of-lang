// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"fmt"
	"io/fs"
	"regexp"
	"strconv"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/source"
)

var notName = regexp.MustCompile(`[^a-z0-9-]+`)

func initDefaultsOf(_ context.Context, _ definitions.Dependencies, args definitions.InitDefaultsArgs) (definitions.InitDefaults, error) {
	if err := notAPackage(args.Package); err != nil {
		return definitions.InitDefaults{}, err
	}
	pkg := nameFrom(args.Place)
	if pkg == "" {
		pkg = "package"
	}
	full := pkg
	if scope := nameFrom(args.AroundPlace); scope != "" {
		full = "@" + scope + "/" + pkg
	}
	return definitions.InitDefaults{Name: full, Version: "0.1.0", Authors: args.Author, Namespace: pkg}, nil
}

func initPackage(ctx context.Context, deps definitions.Dependencies, args definitions.InitPackageArgs) ([]diag.Diagnostic, error) {
	if err := notAPackage(args.Package); err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "package: %s\n", strconv.Quote(args.Name))
	fmt.Fprintf(&b, "version: %s\n", yamlText(args.Version))
	b.WriteString("authors:\n")
	for _, a := range args.Authors {
		fmt.Fprintf(&b, "  - %s\n", yamlText(a))
	}
	fmt.Fprintf(&b, "rdfNamespace: %s\n", yamlText(args.Namespace))
	if err := deps.WritePackageFile(ctx, args.Package, "package.yaml", []byte(b.String())); err != nil {
		return nil, fmt.Errorf("write package.yaml: %w", err)
	}
	for _, sub := range []string{"defs", "examples", "tests"} {
		if err := deps.MakePackageFolder(ctx, args.Package, sub); err != nil {
			return nil, fmt.Errorf("make %s/: %w", sub, err)
		}
	}
	_, ds, err := checkVersion(ctx, deps, args.Package, source.WithChange)
	return ds, err
}

func notAPackage(pkg source.Package) error {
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
