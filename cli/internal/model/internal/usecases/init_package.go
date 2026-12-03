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

func initDefaultsOf(ctx context.Context, deps definitions.Dependencies, p definitions.InitDefaultsParams) (definitions.InitDefaults, error) {
	if err := notAPackage(ctx, deps); err != nil {
		return definitions.InitDefaults{}, err
	}
	pkg := nameFrom(p.Place)
	if pkg == "" {
		pkg = "package"
	}
	full := pkg
	if scope := nameFrom(p.AroundPlace); scope != "" {
		full = "@" + scope + "/" + pkg
	}
	return definitions.InitDefaults{Name: full, Version: "0.1.0", Authors: deps.DefaultAuthor(ctx), Namespace: pkg}, nil
}

func initPackage(ctx context.Context, deps definitions.Dependencies, p definitions.InitPackageParams) ([]diag.Diagnostic, error) {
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

func notAPackage(ctx context.Context, deps definitions.Dependencies) error {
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
