// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"regexp"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/shared/setup"
)

// SuggestInitDefaultsArgs gives the new package, the words its name is built
// from, and the author to offer. The words are the place where the package
// lives, as its caller sees it, and the place that contains it. For a package
// in a folder, these are the names of the folder and of its parent folder.
type SuggestInitDefaultsArgs struct {
	// Package is the package to work on.
	Package     definitions.Package
	Place       string
	AroundPlace string
	// Author is the author to offer, as the caller knows it.
	Author string
}

// SuggestInitDefaultsResult are the default answers that pkg init offers.
type SuggestInitDefaultsResult struct {
	Name      string
	Version   string
	Authors   string
	Namespace string
}

// SuggestInitDefaults returns the answers a new package is offered by default:
// a name built from its place and the place that contains it, the first
// version, the author the caller gives, and a namespace built from the name. It
// returns an error if the package already has a manifest.
func SuggestInitDefaults(_ context.Context, _ definitions.Dependencies, args SuggestInitDefaultsArgs) (SuggestInitDefaultsResult, error) {
	if err := setup.ReportNotAPackage(args.Package); err != nil {
		return SuggestInitDefaultsResult{}, err
	}
	pkg := makePackageName(args.Place)
	if pkg == "" {
		pkg = "package"
	}
	full := pkg
	if scope := makePackageName(args.AroundPlace); scope != "" {
		full = "@" + scope + "/" + pkg
	}
	return SuggestInitDefaultsResult{Name: full, Version: "0.1.0", Authors: args.Author, Namespace: pkg}, nil
}

var notName = regexp.MustCompile(`[^a-z0-9-]+`)

// makePackageName makes a package name, or one part of it, from a word:
// lowercase letters, digits and hyphens, with a letter first.
func makePackageName(word string) string {
	s := notName.ReplaceAllString(strings.ToLower(word), "-")
	s = strings.TrimLeft(s, "-0123456789")
	return strings.TrimRight(s, "-")
}
