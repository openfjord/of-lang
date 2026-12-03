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
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/source"
	"go.yaml.in/yaml/v3"
)

var notName = regexp.MustCompile(`[^a-z0-9-]+`)

func initPackage(ctx context.Context, deps definitions.Dependencies, args definitions.InitPackageArgs) ([]definitions.Diagnostic, error) {
	if err := reportNotAPackage(args.Package); err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "package: %s\n", strconv.Quote(args.Name))
	fmt.Fprintf(&b, "version: %s\n", quoteYAML(args.Version))
	b.WriteString("authors:\n")
	for _, a := range args.Authors {
		fmt.Fprintf(&b, "  - %s\n", quoteYAML(a))
	}
	fmt.Fprintf(&b, "rdfNamespace: %s\n", quoteYAML(args.Namespace))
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

func reportNotAPackage(pkg definitions.Package) error {
	for _, name := range load.ManifestNames {
		if _, err := fs.Stat(pkg.Files, name); err == nil {
			return fmt.Errorf("%s is already a package: it has %s", pkg.Origin, name)
		}
	}
	return nil
}

// quoteYAML writes a string as a YAML scalar, with quotes only when YAML
// needs them.
func quoteYAML(s string) string {
	out, err := yaml.Marshal(s)
	if err != nil {
		return strconv.Quote(s)
	}
	return strings.TrimSpace(string(out))
}
