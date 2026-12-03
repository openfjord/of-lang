// SPDX-License-Identifier: Apache-2.0

package definitions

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
