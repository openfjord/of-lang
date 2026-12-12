// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/source"
	"go.yaml.in/yaml/v3"
)

// InitPackageArgs gives the new package, where it is written, and the
// answers for it.
type InitPackageArgs struct {
	// Package is the package to work on.
	Package   definitions.Package
	Name      string
	Version   string
	Authors   []string
	Namespace string
}

// InitPackageResult holds the problems found when the new package is checked.
type InitPackageResult struct {
	Diagnostics []definitions.Diagnostic
}

// InitPackage writes package.yaml and README.md, creates the defs/,
// examples/ and tests/ folders, and checks the new package (PK19).
func InitPackage(deps definitions.Dependencies, ctx context.Context, args InitPackageArgs) (InitPackageResult, error) {
	if err := setup.ReportNotAPackage(args.Package); err != nil {
		return InitPackageResult{}, err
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
		return InitPackageResult{}, fmt.Errorf("write package.yaml: %w", err)
	}
	readme := fmt.Sprintf("# %s\n\nWhat this package is for, what it holds, and where a reader starts.\n", args.Name)
	if err := deps.WritePackageFile(ctx, args.Package, "README.md", []byte(readme)); err != nil {
		return InitPackageResult{}, fmt.Errorf("write README.md: %w", err)
	}
	for _, sub := range []string{"defs", "examples", "tests"} {
		if err := deps.MakePackageFolder(ctx, args.Package, sub); err != nil {
			return InitPackageResult{}, fmt.Errorf("make %s/: %w", sub, err)
		}
	}
	_, ds, err := setup.CheckVersion(deps, ctx, args.Package, source.WithChange)
	return InitPackageResult{Diagnostics: ds}, err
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
