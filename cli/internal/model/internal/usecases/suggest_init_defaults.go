// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

func suggestInitDefaults(_ context.Context, _ definitions.Dependencies, args definitions.SuggestInitDefaultsArgs) (definitions.InitDefaults, error) {
	if err := reportNotAPackage(args.Package); err != nil {
		return definitions.InitDefaults{}, err
	}
	pkg := makePackageName(args.Place)
	if pkg == "" {
		pkg = "package"
	}
	full := pkg
	if scope := makePackageName(args.AroundPlace); scope != "" {
		full = "@" + scope + "/" + pkg
	}
	return definitions.InitDefaults{Name: full, Version: "0.1.0", Authors: args.Author, Namespace: pkg}, nil
}

// makePackageName makes a package name, or one part of it, from a word:
// lowercase letters, digits and hyphens, with a letter first.
func makePackageName(word string) string {
	s := notName.ReplaceAllString(strings.ToLower(word), "-")
	s = strings.TrimLeft(s, "-0123456789")
	return strings.TrimRight(s, "-")
}
