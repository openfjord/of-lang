// SPDX-License-Identifier: Apache-2.0

// Package engine runs a package's derivatives over facts until nothing new
// appears, then checks its constraints and what the kinds require. Every fact
// it adds keeps the reason it was added, so any result can be explained.
package engine

import (
	"regexp"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/lang"
)

// Edge is one link between two things, always stored in the link's declared
// direction; an inverse name only reads it the other way.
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

// Fact is one statement about things: a link between two, a kind one has, or
// the value of one of its fields.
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

// Stated says whether a reason is a file's own: written in it, or the
// default of a field it left out.
func Stated(r Reason) bool {
	return stated(r)
}

// Binding is the thing a variable stood for when a derivative matched.
type Binding struct {
	Var string `json:"var"`
	ID  string `json:"id"`
}

// Reason records why a fact holds: written in a file, or added by a
// derivative or by what a link declares.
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

// NewGraph makes an empty graph.
func NewGraph() Graph {
	return newGraph()
}

// Key identifies a fact, so facts can be looked up and compared across runs.
func Key(f Fact) string {
	return key(f)
}

// AddNode records a thing, once.
func AddNode(g *Graph, id string, pos diag.Pos) {
	addNode(g, id, pos)
}

// HasNode says whether a thing is known.
func HasNode(g Graph, id string) bool {
	return hasNode(g, id)
}

// Add records a fact with its reason. It returns false when the fact already
// held, keeping the first reason.
func Add(g *Graph, f Fact, r Reason) bool {
	return add(g, f, r)
}

// SetDefault replaces a field value that only a default gave, so a
// derivative can set the field. It returns false when the value has another
// reason.
func SetDefault(g *Graph, f Fact, r Reason) bool {
	return setDefault(g, f, r)
}

// Has says whether a fact holds. A field fact holds when the field has that
// value.
func Has(g Graph, f Fact) bool {
	return has(g, f)
}

// LinkFact makes a link fact.
func LinkFact(from string, link lang.QName, to string) Fact {
	return linkFact(from, link, to)
}

// KindFact makes a kind fact.
func KindFact(node string, kind lang.QName) Fact {
	return kindFact(node, kind)
}

// FieldFact makes a field fact.
func FieldFact(node string, field string, v lang.Value) Fact {
	return fieldFact(node, field, v)
}

// IDSuffix ends the name of the rule that a kind's id form gives: the
// kind's name, then ".id". No link has the name id, because a link name has
// two words or more, so it never collides with a count.
const IDSuffix = ".id"

// Match is one row of a match: what each variable stands for, and the facts
// that made it fit.
type Match struct {
	Env      map[string]string
	Premises []Fact
}

// Find returns every row of a block: each combination of things for which
// its items hold, then its filter. start holds what an enclosing block
// already bound. Rows that give the same things to the same variables are one
// row; withAnonymous counts the ends with a kind alone as variables too, as a
// nested block does.
func Find(w lang.World, g Graph, b lang.Block, start map[string]string, withAnonymous bool) []Match {
	return find(w, g, b, start, withAnonymous)
}

// BlockVars lists the variables of a block's own kind items.
func BlockVars(b lang.Block) []string {
	return blockVars(b)
}

// MessageVar finds the variables a message quotes: {$var}, or {$var: field}.
var MessageVar = regexp.MustCompile(`\{(\$[a-z][A-Za-z0-9]*)(?:\s*:\s*([^}\s]+)\s*)?\}`)

// Violation is one row that breaks a constraint.
type Violation struct {
	// Constraint names the constraint. For a count that a kind states, it is
	// the kind's package with the name Kind.link, and Count is set.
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
	// Problems are facts that break what the kinds declare: the kinds a link
	// joins, the fields a kind requires or does not list, a union, and a
	// field that derivatives give two values.
	Problems []diag.Diagnostic
}

// Run adds what links imply and what the derivatives derive, stratum by
// stratum, until nothing new appears; then it checks the constraints and
// what the kinds require.
func Run(w lang.World, strata [][]lang.QName, g Graph) Result {
	return run(w, strata, g)
}

// AddDefaults gives a thing the default of each field of a kind that it has
// no value for.
func AddDefaults(w lang.World, g *Graph, id string, kind lang.QName, r Reason) bool {
	return addDefaults(w, g, id, kind, r)
}

// Rows returns what a pattern of a test binds to its variables: each match
// of its match and filter, except those that its unless holds for.
func Rows(w lang.World, g Graph, st lang.Statement) []map[string]string {
	return rows(w, g, st)
}

// Render fills a message's {$var} and {$var: field} with what the row gives:
// the id of the thing, or the value of the field, or "not set".
func Render(g Graph, msg string, env map[string]string) string {
	return render(g, msg, env)
}

// Sentence renders a fact in plain words, using links' reads sentences.
func Sentence(w lang.World, f Fact) string {
	return sentence(w, f)
}

// BindingsText renders bindings as $var = id pairs.
func BindingsText(bs []Binding) string {
	return bindingsText(bs)
}

// Stratify orders derivatives so that one that uses none, count or is not
// set on what others add runs only after them. Derivatives that depend on
// each other in a circle through those words can never settle, and are
// reported.
func Stratify(w lang.World) ([][]lang.QName, []diag.Diagnostic) {
	return stratify(w)
}
