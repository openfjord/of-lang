// SPDX-License-Identifier: Apache-2.0

package definitions

import (
	"strings"
)

// Edge is one link between two things. It is always stored in the link's
// declared direction; an inverse name only reads it the other way.
type Edge struct {
	From string `json:"from"`
	Link QName  `json:"link"`
	To   string `json:"to"`
}

// FactType says what a fact states.
type FactType string

// The kinds of fact.
const (
	FactLink  FactType = "link"
	FactKind  FactType = "kind"
	FactField FactType = "field"
)

// Fact is one statement about things: a link between two things, a kind a
// thing has, or the value of one of a thing's fields.
type Fact struct {
	Type  FactType
	Edge  Edge
	Node  string
	Kind  QName
	Field string
	Value Value
}

// Identify returns a string that identifies the fact, so facts can be looked
// up and compared across runs.
func (f Fact) Identify() string {
	switch f.Type {
	case FactLink:
		return strings.Join([]string{"link", f.Edge.From, f.Edge.Link.Pkg, f.Edge.Link.Name, f.Edge.To}, "\x00")
	case FactKind:
		return strings.Join([]string{"kind", f.Node, f.Kind.Pkg, f.Kind.Name}, "\x00")
	default:
		return strings.Join([]string{"field", f.Node, f.Field}, "\x00")
	}
}

// ReasonType says why a fact holds.
type ReasonType string

// The reasons a fact can hold.
const (
	ReasonStated     ReasonType = "stated"
	ReasonDefault    ReasonType = "default"
	ReasonDerivative ReasonType = "derivative"
	ReasonUnder      ReasonType = "under"
	ReasonChains     ReasonType = "chains"
)

// Binding is the thing a variable stood for in a row that matched.
type Binding struct {
	Var string `json:"var"`
	ID  string `json:"id"`
}

// Reason records why a fact holds: it is written in a file, it is a field's
// default, or a derivative or a link's declaration added it.
type Reason struct {
	Type       ReasonType
	Pos        Pos
	Derivative QName
	Bindings   []Binding
	Premises   []Fact
}

// IsStated reports whether the fact holds because the facts state it, or
// because a field takes its default, rather than because a rule derived it.
func (r Reason) IsStated() bool {
	return r.Type == ReasonStated || r.Type == ReasonDefault
}

// Graph is a set of facts with the reason each one holds.
type Graph struct {
	Nodes  []string
	Pos    map[string]Pos
	Kinds  map[string][]QName
	Fields map[string]map[string]Value
	Edges  map[Edge]bool
	// ByLink, Out and In index the edges so the engine can find them
	// quickly: every edge of a link, and from each thing, the things it
	// links to and the things that link to it, by link.
	ByLink  map[QName][]Edge
	Out     map[string]map[QName][]string
	In      map[string]map[QName][]string
	Reasons map[string]Reason
	Order   []Fact
}

// Violation is one row that breaks a constraint.
type Violation struct {
	// Constraint names the constraint. For a count that a kind states, it is
	// named Kind.link in the kind's package, and Count is set.
	Constraint QName
	Count      *CountRef
	Pos        Pos
	Bindings   []Binding
	Message    string
	Premises   []Fact
	// Warning is true when the violation involves a future statement (FU3).
	Warning bool
}

// CountRef names a count that a kind states for a link.
type CountRef struct {
	Kind     QName
	Link     QName
	Inverted bool
}

// Result is what running a package over facts produces.
type Result struct {
	Graph      Graph
	Violations []Violation
	// Problems report facts that break what the kinds declare: a link whose
	// ends lack the kinds it joins, a field a kind requires that is missing
	// or one no kind lists, a thing that has two kinds of one union, and a
	// field that derivatives give two values.
	Problems []Diagnostic
}
