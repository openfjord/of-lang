// SPDX-License-Identifier: Apache-2.0

// Package lang holds what the language's files mean once their names are
// resolved: kinds, links, value types, and rules, which are constraints and
// derivatives.
// It is inert data; loading, checking and running live in other packages.
package lang

import (
	"fmt"
	"math/big"

	"github.com/openfjord/of-lang/cli/internal/model/internal/diag"
)

// QName names a definition by its package and its name, so names from
// different packages never collide once imports are resolved.
type QName struct {
	Pkg  string `json:"package"`
	Name string `json:"name"`
}

// String renders a QName for messages.
func (q QName) String() string { return q.Name }

// Sort says what a statement is: the value of its is: key.
type Sort string

// The sorts of statement.
const (
	SortKind      Sort = "Kind"
	SortLink      Sort = "Link"
	SortValueType Sort = "ValueType"
	SortRule      Sort = "Rule"
	SortDoc       Sort = "Doc"
	SortAction    Sort = "Action"
	SortFact      Sort = "Fact"
	SortTest      Sort = "Test"
)

// DefinitionSorts are the sorts that may appear in defs/.
var DefinitionSorts = []Sort{SortKind, SortLink, SortValueType, SortRule, SortAction, SortDoc}

// BuiltinPkg is the package of the definitions that the language gives.
// The parentheses make it a name that no package can have.
const BuiltinPkg = "(of-lang)"

// IdentityKind is the kind that the language gives for the things that can
// do actions. A kind is an identity only when it extends it.
var IdentityKind = QName{Pkg: BuiltinPkg, Name: "Identity"}

// TestSorts are the sorts that may appear in tests/.
var TestSorts = []Sort{SortFact, SortTest}

// RuleType says what a rule does with each match: the value of its type:
// key.
type RuleType string

// The types of rule, and the pattern of a test.
const (
	RuleConstraint RuleType = "constraint"
	RuleDerivative RuleType = "derivative"
	// RuleMatches is not a type of rule. It is a pattern under the
	// matches of a test's expect, which has the keys of a rule's logic.
	RuleMatches RuleType = "matches"
)

// RuleTypes are the values that the type of a rule can have.
var RuleTypes = []RuleType{RuleConstraint, RuleDerivative}

// Ref is what a name in a file's scope stands for. A link's inverse name is a
// Ref to the link with Inverted set.
type Ref struct {
	Sort     Sort
	Q        QName
	Inverted bool
}

// ValueKind is the JSON Schema type of a literal value.
type ValueKind string

// The kinds of value.
const (
	ValueString  ValueKind = "string"
	ValueInteger ValueKind = "integer"
	ValueNumber  ValueKind = "number"
	ValueBoolean ValueKind = "boolean"
	ValueArray   ValueKind = "array"
	ValueObject  ValueKind = "object"
)

// Value is a literal field value. Numbers are exact.
type Value struct {
	Kind  ValueKind        `json:"kind"`
	Text  string           `json:"text,omitzero"`
	Num   *big.Rat         `json:"-"`
	Bool  bool             `json:"bool,omitzero"`
	Items []Value          `json:"items,omitzero"`
	Props map[string]Value `json:"props,omitzero"`
}

// Schema describes a field's value with a subset of JSON Schema.
type Schema struct {
	Pos        diag.Pos
	Type       string // a built-in type, or "" when Ref names a value type
	Ref        QName  // a value type, when HasRef is set
	HasRef     bool
	Enum       []Value
	Const      *Value
	Default    *Value
	Pattern    string
	MinLength  *int
	MaxLength  *int
	Minimum    *big.Rat
	Maximum    *big.Rat
	Format     string
	Items      *Schema
	Properties []Field
	OneOf      []Schema
	// Keywords lists every keyword the schema wrote, so a check can tell
	// what a field adds to the value type it names.
	Keywords []string
}

// Field is one field of a kind, or one part of an object value.
type Field struct {
	Name     string
	Pos      diag.Pos
	Schema   Schema
	Optional bool
}

// Kind is a kind of thing. A kind with OneOf is a union of the listed kinds.
type Kind struct {
	Q           QName
	Pos         diag.Pos
	Definition  string
	Extends     *QName
	OneOf       []QName
	Examples    []string
	NotExamples []string
	Fields      []Field
	Tags        []Tag
	// Docs are the docs of the package that tell more about the kind.
	Docs []QName
	// Links are the counts the kind states: how many of a link each of its
	// things has.
	Links []LinkCount
	// ID is the form of the ids of the kind's things, when the kind states
	// one.
	ID *IDForm
}

// IDForm is the id of a kind: fixed text and parts in braces, in order.
type IDForm struct {
	Pos      diag.Pos
	Text     string
	Segments []IDSegment
}

// IDSegment is one piece of an id form: fixed text, or a part that names a
// field or a link of the kind.
type IDSegment struct {
	Text string
	// Part is the name in braces; Text is empty when Part is set.
	Part string
}

// Action is something that an identity can do to a thing of a kind. It
// only declares: the tool checks it, but never runs it.
type Action struct {
	Q           QName
	Pos         diag.Pos
	Definition  string
	ActsOn      QName
	Takes       []ActionTake
	By          []ActionBy
	HasBy       bool
	Examples    []string
	NotExamples []string
	Tags        []Tag
	Docs        []QName
}

// ActionTake is one name under the takes of an action: a field or a link of
// the thing that the action acts on. The checker resolves it, because a
// field can come from a kind that the kind extends.
type ActionTake struct {
	Pos  diag.Pos
	Name string
}

// ActionBy is one kind under the by of an action.
type ActionBy struct {
	Pos  diag.Pos
	Kind QName
}

// CountWord says how a count limits the number of links.
type CountWord string

// The words of a count.
const (
	CountExactly CountWord = "exactly"
	CountAtLeast CountWord = "at least"
	CountAtMost  CountWord = "at most"
	CountNone    CountWord = "none"
)

// LinkCount is one entry under links in a kind: how many of a link each
// thing of the kind has. Link is always the declared link; Inverted is set
// when the entry names it by its inverse, so the count is on the things at
// the end of the link.
type LinkCount struct {
	Pos      diag.Pos
	Name     string
	Link     QName
	Inverted bool
	Word     CountWord
	N        int
}

// Range returns the fewest and the most links a count allows; most is -1
// when there is no upper limit.
func (c LinkCount) Range() (fewest, most int) {
	switch c.Word {
	case CountExactly:
		return c.N, c.N
	case CountAtLeast:
		return c.N, -1
	case CountAtMost:
		return 0, c.N
	default:
		return 0, 0
	}
}

// Text renders a count as it is written.
func (c LinkCount) Text() string {
	if c.Word == CountNone {
		return string(CountNone)
	}
	return fmt.Sprintf("%s %d", c.Word, c.N)
}

// Doc names a Markdown file in the docs/ folder of its package.
type Doc struct {
	Q   QName
	Pos diag.Pos
	// Path is the absolute path of the Markdown file.
	Path string
}

// Link is a named, directed relationship between two kinds.
type Link struct {
	Q          QName
	Pos        diag.Pos
	From       QName
	To         QName
	Reads      string
	Definition string
	Under      *QName
	Inverse    string
	Chains     bool
	Tags       []Tag
}

// ValueType is a named, reusable schema.
type ValueType struct {
	Q          QName
	Pos        diag.Pos
	Definition string
	Schema     Schema
	Tags       []Tag
}

// Tag is one tag a definition carries, where it is written.
type Tag struct {
	Name string
	Pos  diag.Pos
}

// KindItem gives a variable to the things of a kind.
type KindItem struct {
	Pos  diag.Pos
	Var  string
	Kind QName
	// Unnamed is true when the item has no as:; it is allowed only in a
	// nested block with no link items, which finds or counts the things
	// of the kind.
	Unnamed bool
}

// End is one end of a link item: a variable, a kind alone for a thing that
// nothing else refers to, or, in a pattern of a test, the id of one fact.
type End struct {
	Pos  diag.Pos
	Var  string
	Kind QName  // set when Var and ID are empty
	ID   string // set for the id of a fact
}

// LinkItem is one link a match must find. Link is always the declared link;
// Inverted is set when the item names it by its inverse.
type LinkItem struct {
	Pos      diag.Pos
	From     End
	To       End
	Name     string
	Link     QName
	Inverted bool
	Repeated bool
}

// Block is a match and its filter: the statement's own, or a nested block's.
type Block struct {
	Pos    diag.Pos
	Kinds  []KindItem
	Links  []LinkItem
	Filter []Condition
}

// Operand is what a comparison compares with: a literal value, a list of
// them, or a variable and possibly one of its fields.
type Operand struct {
	Pos    diag.Pos
	Value  *Value
	Values []Value
	Node   string
	Field  string
}

// CondType says which kind of condition a Condition is.
type CondType string

// The kinds of condition.
const (
	CondCompare    CondType = "compare"
	CondIsA        CondType = "is a"
	CondIsSet      CondType = "is set"
	CondIsNotSet   CondType = "is not set"
	CondAtLeastOne CondType = "at least one"
	CondNone       CondType = "none"
	CondCount      CondType = "count"
	CondAnyOf      CondType = "any of"
)

// Op is a comparison word.
type Op string

// The comparison words.
const (
	OpEquals       Op = "equals"
	OpDoesNotEqual Op = "does not equal"
	OpIsAbove      Op = "is above"
	OpIsBelow      Op = "is below"
	OpIsAtLeast    Op = "is at least"
	OpIsAtMost     Op = "is at most"
	OpIsOneOf      Op = "is one of"
)

// Ops lists every comparison word, in the order messages list them.
var Ops = []Op{OpEquals, OpDoesNotEqual, OpIsAbove, OpIsBelow, OpIsAtLeast, OpIsAtMost, OpIsOneOf}

// Condition is one entry of a filter or an unless list.
type Condition struct {
	Type  CondType
	Pos   diag.Pos
	Node  string
	Field string
	Part  []string
	Op    Op
	Than  Operand
	Kind  QName
	// Block is the nested block of at least one, none and count.
	Block *Block
	// Any holds the conditions of any of.
	Any []Condition
}

// DeriveType says what a derive item adds.
type DeriveType string

// The kinds of derive item.
const (
	DeriveLink  DeriveType = "link"
	DeriveKind  DeriveType = "kind"
	DeriveField DeriveType = "field"
)

// Derivation is one item of a derivative's derive list.
type Derivation struct {
	Type  DeriveType
	Pos   diag.Pos
	From  string
	To    string
	Name  string
	Link  QName
	Inv   bool
	Node  string
	Kind  QName
	Field string
	SetTo Operand
}

// Statement is a rule, a constraint or a derivative, or a pattern of a
// test: a match with what to do with each row. A constraint with no match
// has an empty Match and NoMatch set, and is checked once against all the
// facts.
type Statement struct {
	Q       QName
	Type    RuleType
	NoMatch bool
	Pos     diag.Pos
	Says    string
	Tags    []Tag
	Match   Block
	Unless  []Condition
	Message string
	Derive  []Derivation
}

// Exports lists what a package lets others import.
type Exports struct {
	Kinds      []string
	Links      []string
	ValueTypes []string
}

// OpenPoint is an extension point a package opens to others.
type OpenPoint struct {
	Pos    diag.Pos
	Extend string
	Under  string
}

// TagDecl is one tag a manifest declares.
type TagDecl struct {
	Pos         diag.Pos
	Name        string
	Description string
}

// Author is one person who wrote a package. Only Name is required.
type Author struct {
	Pos   diag.Pos
	Name  string
	Email string
	URL   string
}

// Manifest is a package's package.yaml.
type Manifest struct {
	Pos          diag.Pos
	Package      string
	Version      string
	Authors      []Author
	RDFNamespace string
	DependsOn    map[string]string
	Exports      Exports
	OpenFor      []OpenPoint
	Tags         []TagDecl
}

// Definition records where a name is defined in a package.
type Definition struct {
	Sort Sort
	Pos  diag.Pos
	File string
	// For a link's inverse name, the link it is the inverse of.
	InverseOf string
}

// Package is one loaded package.
type Package struct {
	Name     string
	Dir      string
	Manifest Manifest
	Files    []string
	Examples []string
	Tests    []string
	Docs     []string
	Defs     map[string]Definition
}

// World is every loaded package with its definitions resolved.
type World struct {
	Root       string
	Packages   map[string]Package
	Kinds      map[QName]Kind
	Links      map[QName]Link
	ValueTypes map[QName]ValueType
	Docs       map[QName]Doc
	Statements map[QName]Statement
	Actions    map[QName]Action
	// Order is every rule in the order it was read, for
	// stable output.
	Order []QName
	// Inverses maps a link's inverse name to the link.
	Inverses map[QName]QName
}

// Rules names the rules of the specification that a constraint, a
// derivative and a pattern of a test share. Each numbers its own copy of a
// rule, so a message names the copy that applies.
type Rules struct {
	Sentence    string // the sentence is plain words, with no $ word
	Items       string // each match item is a kind item or a link item
	Ends        string // each end is a variable or a kind
	EndKinds    string // the kind at each end fits the link
	Vars        string // conditions write a variable alone, with a kind item
	Scope       string // a variable of a nested block stays in that block
	Conds       string // each condition has one of the forms
	Types       string // a comparison compares values of one type
	Fields      string // a field is a field of its node's kind
	NodeKinds   string // two nodes compared without fields have related kinds
	Parts       string // part names a part of the field's schema
	Match       string // match has at least one item
	OneKindItem string // each variable has exactly one kind item
	Unused      string // each variable is used outside its kind item
	Count       string // count has one comparison word with a whole number
}

// RulesFor returns the rule names for a type of rule, or for a pattern.
func RulesFor(t RuleType) Rules {
	return rulesFor(t)
}
