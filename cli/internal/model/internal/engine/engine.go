// SPDX-License-Identifier: Apache-2.0

// Package engine runs a package's derivatives over facts until nothing new
// appears, then checks the package's constraints and what its kinds require.
// Every fact the engine adds keeps the reason it was added, so any result can
// be explained.
package engine

import (
	"regexp"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
)

// Edge is one link between two things. It is always stored in the link's
// declared direction; an inverse name only reads it the other way.
type Edge struct {
	From string     `json:"from"`
	Link lang.QName `json:"link"`
	To   string     `json:"to"`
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
	Kind  lang.QName
	Field string
	Value lang.Value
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

// Stated reports whether a reason comes from the file itself: the fact is
// written in it, or it is the default of a field the file leaves out.
func Stated(r Reason) bool {
	return stated(r)
}

// Binding is the thing a variable stood for in a row that matched.
type Binding struct {
	Var string `json:"var"`
	ID  string `json:"id"`
}

// Reason records why a fact holds: it is written in a file, it is a field's
// default, or a derivative or a link's declaration added it.
type Reason struct {
	Type       ReasonType
	Pos        diag.Pos
	Derivative lang.QName
	Bindings   []Binding
	Premises   []Fact
}

// Graph is a set of facts with the reason each one holds.
type Graph struct {
	Nodes   []string
	Pos     map[string]diag.Pos
	Kinds   map[string][]lang.QName
	Fields  map[string]map[string]lang.Value
	Edges   map[Edge]bool
	byLink  map[lang.QName][]Edge
	out     map[string]map[lang.QName][]string
	in      map[string]map[lang.QName][]string
	Reasons map[string]Reason
	Order   []Fact
}

// NewGraph returns an empty graph.
func NewGraph() Graph {
	return newGraph()
}

// Key returns a string that identifies a fact, so facts can be looked up and
// compared across runs.
func Key(f Fact) string {
	return key(f)
}

// AddNode records a thing. Recording the same thing again does nothing.
func AddNode(g *Graph, id string, pos diag.Pos) {
	addNode(g, id, pos)
}

// HasNode reports whether the graph has recorded a thing.
func HasNode(g Graph, id string) bool {
	return hasNode(g, id)
}

// Add records a fact with its reason. If the fact already holds, Add keeps
// the first reason and returns false.
func Add(g *Graph, f Fact, r Reason) bool {
	return add(g, f, r)
}

// SetDefault replaces a field value that came from a default, so that a
// derivative can set the field. It returns false if the field has no value
// or its value has another reason.
func SetDefault(g *Graph, f Fact, r Reason) bool {
	return setDefault(g, f, r)
}

// Has reports whether a fact holds. A field fact holds if the field has that
// value.
func Has(g Graph, f Fact) bool {
	return has(g, f)
}

// LinkFact returns a link fact.
func LinkFact(from string, link lang.QName, to string) Fact {
	return linkFact(from, link, to)
}

// KindFact returns a kind fact.
func KindFact(node string, kind lang.QName) Fact {
	return kindFact(node, kind)
}

// FieldFact returns a field fact.
func FieldFact(node string, field string, v lang.Value) Fact {
	return fieldFact(node, field, v)
}

// IDSuffix ends the name of the rule that a kind's id form creates: the
// kind's name followed by ".id". A link name has two or more words, so no
// link is named id, and the rule's name never collides with a count's.
const IDSuffix = ".id"

// Match is one row of a match: the thing each variable stands for, and the
// facts that make the row fit.
type Match struct {
	Env      map[string]string
	Premises []Fact
}

// Find returns every row of a block: each combination of things for which
// the block's items hold and then its filter holds. start holds the
// variables an enclosing block has already bound. Rows that bind the same
// variables to the same things count as one row. With withAnonymous, ends
// that give only a kind count as variables too, as they do in a nested block.
func Find(w lang.World, g Graph, b lang.Block, start map[string]string, withAnonymous bool) []Match {
	return find(w, g, b, start, withAnonymous)
}

// BlockVars returns the variables of a block's own kind items.
func BlockVars(b lang.Block) []string {
	return blockVars(b)
}

// MessageVar matches the variables a message quotes: {$var} or
// {$var: field}.
var MessageVar = regexp.MustCompile(`\{(\$[a-z][A-Za-z0-9]*)(?:\s*:\s*([^}\s]+)\s*)?\}`)

// Violation is one row that breaks a constraint.
type Violation struct {
	// Constraint names the constraint. For a count that a kind states, it is
	// named Kind.link in the kind's package, and Count is set.
	Constraint lang.QName
	Count      *CountRef
	Pos        diag.Pos
	Bindings   []Binding
	Message    string
	Premises   []Fact
}

// CountRef names a count that a kind states for a link.
type CountRef struct {
	Kind     lang.QName
	Link     lang.QName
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
	Problems []diag.Diagnostic
}

// Run adds the facts that links imply and that the derivatives derive,
// stratum by stratum, until nothing new appears. Then it checks the
// constraints and what the kinds require.
func Run(w lang.World, strata [][]lang.QName, g Graph) Result {
	return run(w, strata, g)
}

// AddDefaults gives a thing the default of each of a kind's fields that the
// thing has no value for. It reports whether it added any.
func AddDefaults(w lang.World, g *Graph, id string, kind lang.QName, r Reason) bool {
	return addDefaults(w, g, id, kind, r)
}

// Rows returns the rows of a test's pattern: each row its match block and
// filter give, except the rows its unless conditions hold for.
func Rows(w lang.World, g Graph, st lang.Statement) []map[string]string {
	return rows(w, g, st)
}

// Render fills in a message's {$var} and {$var: field} from the row: the
// thing's id, the field's value, or "not set" if the field has no value.
func Render(g Graph, msg string, env map[string]string) string {
	return render(g, msg, env)
}

// Sentence returns a fact in plain words, using the link's reads sentence
// for a link fact.
func Sentence(w lang.World, f Fact) string {
	return sentence(w, f)
}

// BindingsText returns bindings as text, in $var = id pairs.
func BindingsText(bs []Binding) string {
	return bindingsText(bs)
}

// Stratify orders the derivatives so that a derivative that applies none,
// count or is not set to what other derivatives add runs only after them.
// Derivatives that depend on one another in a cycle through those words can
// never settle, and are reported.
func Stratify(w lang.World) ([][]lang.QName, []diag.Diagnostic) {
	return stratify(w)
}
