// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/internal/world"
)

type read struct {
	pred     string
	negative bool
}

func stratify(w definitions.World) ([][]definitions.QName, []definitions.Diagnostic) {
	var derivs []definitions.QName
	for _, q := range w.Order {
		if w.Statements[q].Type == definitions.RuleDerivative {
			derivs = append(derivs, q)
		}
	}
	writers := map[string][]definitions.QName{}
	reads := map[definitions.QName][]read{}
	for _, q := range derivs {
		st := w.Statements[q]
		for _, p := range listWrites(w, st) {
			writers[p] = append(writers[p], q)
		}
		rs := listBlockReads(st.Match, false)
		for _, d := range st.Derive {
			if d.Type == definitions.DeriveField && d.SetTo.Field != "" {
				rs = append(rs, read{pred: nameFieldPred(d.SetTo.Field)})
			}
		}
		reads[q] = rs
	}
	level := map[definitions.QName]int{}
	limit := len(derivs)
	for range limit + 1 {
		changed := false
		for _, q := range derivs {
			for _, r := range reads[q] {
				for _, src := range writers[r.pred] {
					want := level[src]
					if r.negative {
						want++
					}
					if want > level[q] {
						level[q] = want
						changed = true
					}
				}
			}
		}
		if !changed {
			break
		}
	}
	var ds []definitions.Diagnostic
	var strata [][]definitions.QName
	for _, q := range derivs {
		if level[q] > limit {
			ds = append(ds, diag.Make(w.Statements[q].Pos, "DV17", "derivative %s depends, through none, count or is not set, on what it adds itself; it can never settle", q.Name))
			continue
		}
		for len(strata) <= level[q] {
			strata = append(strata, nil)
		}
		strata[level[q]] = append(strata[level[q]], q)
	}
	return strata, ds
}

func nameLinkPred(q definitions.QName) string {
	return "link:" + q.Pkg + "." + q.Name
}

func nameKindPred(q definitions.QName) string {
	return "kind:" + q.Pkg + "." + q.Name
}

func nameFieldPred(f string) string {
	return "field:" + f
}

// listWrites lists what a derivative can add, including what links and kinds
// imply: the links a derived link sits under, and a derived kind with every
// kind it extends.
func listWrites(w definitions.World, st definitions.Statement) []string {
	var out []string
	for _, d := range st.Derive {
		switch d.Type {
		case definitions.DeriveLink:
			out = append(out, nameLinkPred(d.Link))
			for _, s := range world.ListSuperLinks(w, d.Link) {
				out = append(out, nameLinkPred(s))
			}
		case definitions.DeriveKind:
			// The node already has the kind of its kind item and every kind
			// that kind extends; only the other kinds are new.
			var has definitions.QName
			for _, ki := range st.Match.Kinds {
				if ki.Var == d.Node {
					has = ki.Kind
				}
			}
			for _, k := range world.ListSupers(w, d.Kind) {
				if has == (definitions.QName{}) || !world.IsA(w, has, k) {
					out = append(out, nameKindPred(k))
				}
			}
		case definitions.DeriveField:
			out = append(out, nameFieldPred(d.Field))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func listBlockReads(b definitions.Block, negative bool) []read {
	var out []read
	for _, ki := range b.Kinds {
		out = append(out, read{pred: nameKindPred(ki.Kind), negative: negative})
	}
	for _, li := range b.Links {
		out = append(out, read{pred: nameLinkPred(li.Link), negative: negative})
		for _, e := range []definitions.End{li.From, li.To} {
			if e.Var == "" && e.ID == "" {
				out = append(out, read{pred: nameKindPred(e.Kind), negative: negative})
			}
		}
	}
	return append(out, listConditionReads(b.Filter, negative)...)
}

func listConditionReads(conds []definitions.Condition, negative bool) []read {
	var out []read
	for _, c := range conds {
		switch c.Type {
		case definitions.CondCompare:
			if c.Field != "" {
				out = append(out, read{pred: nameFieldPred(c.Field), negative: negative})
			}
			if c.Than.Field != "" {
				out = append(out, read{pred: nameFieldPred(c.Than.Field), negative: negative})
			}
		case definitions.CondIsA:
			out = append(out, read{pred: nameKindPred(c.Kind), negative: negative})
		case definitions.CondIsSet:
			out = append(out, read{pred: nameFieldPred(c.Field), negative: negative})
		case definitions.CondIsNotSet:
			out = append(out, read{pred: nameFieldPred(c.Field), negative: true})
		case definitions.CondAtLeastOne, definitions.CondNone, definitions.CondCount:
			out = append(out, listBlockReads(*c.Block, negative || c.Type != definitions.CondAtLeastOne)...)
		case definitions.CondAnyOf:
			out = append(out, listConditionReads(c.Any, negative)...)
		}
	}
	return out
}
