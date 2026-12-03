// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/facts"
)

// loadExampleFacts returns the facts that ShowThing and ExplainFact look in:
// the file of facts the user names, if any, or else all the files in examples/
// that the rules accept, merged. rejected lists the files the rules reject,
// which are left out.
func loadExampleFacts(p prepared, given definitions.Content) (g definitions.Graph, rejected []string, ds []definitions.Diagnostic, err error) {
	if given.Path != "" {
		f, ds := facts.Parse(p.loaded, given)
		if len(ds) > 0 {
			return g, nil, ds, nil
		}
		return engine.Run(p.loaded.World, p.strata, f.Graph).Graph, nil, nil, nil
	}
	all := engine.MakeGraph()
	for _, file := range p.loaded.World.Packages[p.loaded.World.Root].Examples {
		f, fds, err := facts.Read(p.loaded, file)
		if err != nil {
			return g, nil, nil, err
		}
		if len(fds) > 0 {
			ds = append(ds, fds...)
			continue
		}
		res := engine.Run(p.loaded.World, p.strata, f.Graph)
		if len(res.Violations) > 0 || len(res.Problems) > 0 {
			rejected = append(rejected, file)
			continue
		}
		for _, id := range f.Graph.Nodes {
			engine.AddNode(&all, id, f.Graph.Pos[id])
		}
		for _, fact := range f.Graph.Order {
			engine.Add(&all, fact, f.Graph.Reasons[engine.IdentifyFact(fact)])
		}
	}
	if len(ds) > 0 {
		return g, nil, diag.Sort(ds), nil
	}
	return engine.Run(p.loaded.World, p.strata, all).Graph, rejected, nil, nil
}

// reportNotFound returns the error for a thing the facts do not have, naming a
// rejected file in examples/ that has it, if there is one.
func reportNotFound(p prepared, id string, given definitions.Content, rejected []string) error {
	if given.Path != "" {
		return definitions.NotFoundError{ID: id, Path: given.Path}
	}
	for _, file := range rejected {
		f, _, err := facts.Read(p.loaded, file)
		if err == nil && engine.HasNode(f.Graph, id) {
			return definitions.NotFoundError{ID: id, OnlyIn: file}
		}
	}
	return definitions.NotFoundError{ID: id}
}
