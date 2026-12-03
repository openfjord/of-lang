// SPDX-License-Identifier: Apache-2.0

package source

import (
	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/diag"
	"go.yaml.in/yaml/v3"
)

func findUnusedImports(f File) []definitions.Diagnostic {
	written := map[string]struct{}{}
	for _, e := range f.Entries {
		collectScalars(e.Node, written)
	}
	var ds []definitions.Diagnostic
	for _, imp := range f.Imports {
		for _, u := range imp.Uses {
			if _, ok := written[u.As]; !ok {
				ds = append(ds, diag.Make(u.Pos, "FL20", "%s is imported and not used", u.As))
			}
		}
	}
	return ds
}

// collectScalars adds every scalar under a node to the set.
func collectScalars(n *yaml.Node, into map[string]struct{}) {
	if n == nil {
		return
	}
	if n.Kind == yaml.ScalarNode {
		into[n.Value] = struct{}{}
		return
	}
	for _, child := range n.Content {
		collectScalars(child, into)
	}
}
