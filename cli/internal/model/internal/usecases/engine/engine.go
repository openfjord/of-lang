// SPDX-License-Identifier: Apache-2.0

// Package engine runs a package's derivatives over facts until nothing new
// appears, then checks the package's constraints and what its kinds require.
// Every fact the engine adds keeps the reason it was added, so any result can
// be explained.
package engine

import (
	"regexp"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

// IsStated reports whether a reason comes from the file itself: the fact is
// written in it, or it is the default of a field the file leaves out.
func IsStated(r definitions.Reason) bool {
	return isStated(r)
}

// MakeGraph returns an empty graph.
func MakeGraph() definitions.Graph {
	return makeGraph()
}

// IdentifyFact returns a string that identifies a fact, so facts can be looked
// up and compared across runs.
func IdentifyFact(f definitions.Fact) string {
	return identifyFact(f)
}

// AddNode records a thing. Recording the same thing again does nothing.
func AddNode(g *definitions.Graph, id string, pos definitions.Pos) {
	addNode(g, id, pos)
}

// HasNode reports whether the graph has recorded a thing.
func HasNode(g definitions.Graph, id string) bool {
	return hasNode(g, id)
}

// Add records a fact with its reason. If the fact already holds, Add keeps
// the first reason and returns false.
func Add(g *definitions.Graph, f definitions.Fact, r definitions.Reason) bool {
	return add(g, f, r)
}

// SetDefault replaces a field value that came from a default, so that a
// derivative can set the field. It returns false if the field has no value
// or its value has another reason.
func SetDefault(g *definitions.Graph, f definitions.Fact, r definitions.Reason) bool {
	return setDefault(g, f, r)
}

// Has reports whether a fact holds. A field fact holds if the field has that
// value.
func Has(g definitions.Graph, f definitions.Fact) bool {
	return has(g, f)
}

// MakeLinkFact returns a link fact.
func MakeLinkFact(from string, link definitions.QName, to string) definitions.Fact {
	return makeLinkFact(from, link, to)
}

// MakeKindFact returns a kind fact.
func MakeKindFact(node string, kind definitions.QName) definitions.Fact {
	return makeKindFact(node, kind)
}

// MakeFieldFact returns a field fact.
func MakeFieldFact(node string, field string, v definitions.Value) definitions.Fact {
	return makeFieldFact(node, field, v)
}

// IDSuffix ends the name of the rule that a kind's id form creates: the
// kind's name followed by ".id". A link name has two or more words, so no
// link is named id, and the rule's name never collides with a count's.
const IDSuffix = ".id"

// Match is one row of a match: the thing each variable stands for, and the
// facts that make the row fit.
type Match struct {
	Env      map[string]string
	Premises []definitions.Fact
}

// Find returns every row of a block: each combination of things for which
// the block's items hold and then its filter holds. start holds the
// variables an enclosing block has already bound. Rows that bind the same
// variables to the same things count as one row. With withAnonymous, ends
// that give only a kind count as variables too, as they do in a nested block.
func Find(w definitions.World, g definitions.Graph, b definitions.Block, start map[string]string, withAnonymous bool) []Match {
	return find(w, g, prepareRDF(w, g), b, start, withAnonymous)
}

// ListBlockVars returns the variables of a block's own kind items.
func ListBlockVars(b definitions.Block) []string {
	return listBlockVars(b)
}

// MessageVar matches the variables a message quotes: {$var} or
// {$var: field}.
var MessageVar = regexp.MustCompile(`\{(\$[a-z][A-Za-z0-9]*)(?:\s*:\s*([^}\s]+)\s*)?\}`)

// Run adds the facts that links imply and that the derivatives derive,
// stratum by stratum, until nothing new appears. Then it checks the
// constraints and what the kinds require.
func Run(w definitions.World, strata [][]definitions.QName, g definitions.Graph) definitions.Result {
	return run(w, strata, g)
}

// AddDefaults gives a thing the default of each of a kind's fields that the
// thing has no value for. It reports whether it added any.
func AddDefaults(w definitions.World, g *definitions.Graph, id string, kind definitions.QName, r definitions.Reason) bool {
	return addDefaults(w, g, id, kind, r)
}

// FindRows returns the rows of a test's pattern: each row its match block and
// filter give, except the rows its unless conditions hold for.
func FindRows(w definitions.World, g definitions.Graph, st definitions.Statement) []map[string]string {
	return findRows(w, g, st)
}

// Render fills in a message's {$var} and {$var: field} from the row: the
// thing's id, the field's value, or "not set" if the field has no value.
func Render(g definitions.Graph, msg string, env map[string]string) string {
	return render(g, msg, env)
}

// DescribeFact returns a fact in plain words, using the link's reads sentence
// for a link fact.
func DescribeFact(w definitions.World, f definitions.Fact) string {
	return describeFact(w, f)
}

// FormatBindings returns bindings as text, in $var = id pairs.
func FormatBindings(bs []definitions.Binding) string {
	return formatBindings(bs)
}

// Stratify orders the derivatives so that a derivative that applies none,
// count or is not set to what other derivatives add runs only after them.
// Derivatives that depend on one another in a cycle through those words can
// never settle, and are reported.
func Stratify(w definitions.World) ([][]definitions.QName, []definitions.Diagnostic) {
	return stratify(w)
}
