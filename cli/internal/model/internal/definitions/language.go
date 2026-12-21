// SPDX-License-Identifier: Apache-2.0

package definitions

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
)

// QName names a definition by its package and its name, so names from
// different packages never collide once imports are resolved.
type QName struct {
	Pkg  string `json:"package"`
	Name string `json:"name"`
	// Doc is the path of the doc of a section of a doc, whose name belongs
	// to its doc and not to the whole package. It is empty for any other
	// definition.
	Doc string `json:"doc,omitempty"`
}

// Sort says what a statement is, as given by its is: key.
type Sort string

// The sorts of statement.
const (
	SortKind      Sort = "Kind"
	SortLink      Sort = "Link"
	SortValueType Sort = "ValueType"
	SortRule      Sort = "Rule"
	SortDoc       Sort = "Doc"
	SortAction    Sort = "Action"
	SortActor     Sort = "Actor"
	SortFact      Sort = "Fact"
	SortTest      Sort = "Test"
	// SortAcceptanceTest is a test that people or the running system check;
	// the tool checks only how it is written.
	SortAcceptanceTest Sort = "AcceptanceTest"
)

// ReadRuleType says what a rule does with each match, as given by its type:
// key.
type RuleType string

// The types of rule, plus the type of a test's pattern.
const (
	RuleConstraint RuleType = "constraint"
	RuleDerivative RuleType = "derivative"
	// RuleMatches is not a type of rule. It marks a pattern under the
	// matches key of a test's expect; the pattern uses the same keys as a
	// rule's logic.
	RuleMatches RuleType = "matches"
)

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

// String returns the value as text: a string as it is, a number exactly as
// written, a list in brackets, and an object's fields in order of their names.
func (v Value) String() string {
	switch v.Kind {
	case ValueString:
		return v.Text
	case ValueInteger, ValueNumber:
		if v.Text != "" {
			return v.Text
		}
		if v.Num.IsInt() {
			return v.Num.Num().String()
		}
		return strings.TrimRight(v.Num.FloatString(20), "0")
	case ValueBoolean:
		return fmt.Sprint(v.Bool)
	case ValueArray:
		parts := make([]string, 0, len(v.Items))
		for _, it := range v.Items {
			parts = append(parts, it.String())
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case ValueObject:
		keys := make([]string, 0, len(v.Props))
		for k := range v.Props {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, k+": "+v.Props[k].String())
		}
		return "{" + strings.Join(parts, ", ") + "}"
	default:
		return ""
	}
}

// ConvertToPlain returns the value as plain Go data, for JSON output. Numbers
// become their exact text, so no precision is lost.
func (v Value) ConvertToPlain() any {
	switch v.Kind {
	case ValueString:
		return v.Text
	case ValueInteger, ValueNumber:
		return v.String()
	case ValueBoolean:
		return v.Bool
	case ValueArray:
		out := make([]any, 0, len(v.Items))
		for _, it := range v.Items {
			out = append(out, it.ConvertToPlain())
		}
		return out
	case ValueObject:
		out := make(map[string]any, len(v.Props))
		for k, p := range v.Props {
			out[k] = p.ConvertToPlain()
		}
		return out
	default:
		return nil
	}
}

// Schema describes a field's value with a subset of JSON Schema.
type Schema struct {
	Pos        Pos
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
	// Keywords lists every keyword written in the schema, so a check can see
	// what a field adds to the value type it names.
	Keywords []string
}

// Field is one field of a kind, or one part of an object value.
type Field struct {
	Name     string
	Pos      Pos
	Schema   Schema
	Optional bool
}

// Kind is a kind of thing. A kind with OneOf is a union of the listed kinds.
type Kind struct {
	Q          QName
	Pos        Pos
	Definition string
	Extends    *QName
	OneOf      []QName
	// Abstract is true when each thing of the kind is a thing of a
	// kind that extends it: no fact names the kind itself.
	Abstract    bool
	Examples    []string
	NotExamples []string
	Fields      []Field
	Tags        []Tag
	// Docs are the package's docs that describe the kind further.
	Docs []QName
	// Links are the link counts the kind states: how many of each link every
	// thing of the kind has.
	Links []LinkCount
	// ID is the form its things' ids take, if the kind states one.
	ID *IDForm
}

// IDForm is a kind's id form: fixed text and parts in braces, in order.
type IDForm struct {
	Pos      Pos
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

// Action is something an actor can do to a thing of a kind. It is only a
// declaration: the tool checks it but never runs it.
type Action struct {
	Q           QName
	Pos         Pos
	Definition  string
	Target      QName
	Takes       []ActionTake
	Actors      []ActionActor
	HasActors   bool
	Examples    []string
	NotExamples []string
	Tags        []Tag
	Docs        []QName
}

// ActionTake is one name under an action's takes: a field or a link of the
// thing the action acts on. The checker resolves it, because the field may
// be defined on a kind that the acted-on kind extends.
type ActionTake struct {
	Pos  Pos
	Name string
}

// ActionActor is one actor under an action's actors.
type ActionActor struct {
	Pos   Pos
	Actor QName
}

// Actor is who can do actions: a person in a role, an agent, or a program
// with an account of its own. It is not a kind: it has no things, no fields
// and no definition, only counts of its links.
type Actor struct {
	Q     QName
	Pos   Pos
	Links []LinkCount
}

// CountWord says how a count limits the number of links.
type CountWord string

// The count words.
const (
	CountExactly CountWord = "exactly"
	CountAtLeast CountWord = "at least"
	CountAtMost  CountWord = "at most"
	CountNone    CountWord = "none"
)

// LinkCount is one entry under a kind's links: how many of a link each thing
// of the kind has. Link is always the declared link; Inverted is set when
// the entry names the link by its inverse, so the count applies to the
// things at the link's to end.
type LinkCount struct {
	Pos      Pos
	Name     string
	Link     QName
	Inverted bool
	Word     CountWord
	N        int
}

// Doc is a Markdown file in its package's defs/ folder, whose front matter
// names it.
type Doc struct {
	Q   QName
	Pos Pos
	// Path is the absolute path of the Markdown file.
	Path string
}

// Link is a named, directed relationship between two kinds.
type Link struct {
	Q          QName
	Pos        Pos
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
	Pos        Pos
	Definition string
	Schema     Schema
	// Examples are values that the value type must allow (VT7), and
	// NotExamples values that it must not (VT8).
	Examples    []ExampleValue
	NotExamples []ExampleValue
	Tags        []Tag
}

// ExampleValue is one value under a value type's examples or notExamples.
type ExampleValue struct {
	Pos   Pos
	Value Value
}

// Tag is one tag a definition carries, with the place it is written.
type Tag struct {
	Name string
	Pos  Pos
}

// KindItem binds a variable to the things of a kind.
type KindItem struct {
	Pos  Pos
	Var  string
	Kind QName
	// Unnamed is true when the item has no as:. That is allowed only in a
	// nested block with no link items, which finds or counts the kind's
	// things.
	Unnamed bool
	// Broken is true when the item has a problem, such as a name that is
	// not a kind. Its variable is known and has no kind, so a use of the
	// variable has no problem of its own.
	Broken bool
}

// End is one end of a link item: a variable; a kind alone, for a thing
// nothing else refers to; or, in a test's pattern, the id of one fact.
type End struct {
	Pos  Pos
	Var  string
	Kind QName  // set when Var and ID are empty
	ID   string // set for the id of a fact
}

// LinkItem is one link a match must find. Link is always the declared link;
// Inverted is set when the item names it by its inverse.
type LinkItem struct {
	Pos      Pos
	From     End
	To       End
	Name     string
	Link     QName
	Inverted bool
	Repeated bool
}

// Block is a match and its filter: the statement's own, or a nested block's.
type Block struct {
	Pos    Pos
	Kinds  []KindItem
	Links  []LinkItem
	Filter []Condition
	// Unknown is true when the match is missing or has no items, so the
	// variables that the block uses cannot be known.
	Unknown bool
}

// Operand is what a comparison compares against: a literal value, a list of
// literal values, or a variable, optionally with one of its fields.
type Operand struct {
	Pos    Pos
	Value  *Value
	Values []Value
	Node   string
	Field  string
}

// CondType says which form a Condition takes.
type CondType string

// The forms of condition.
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

// Condition is one entry in a filter or an unless list.
type Condition struct {
	Type  CondType
	Pos   Pos
	Node  string
	Field string
	Part  []string
	Op    Op
	Than  Operand
	Kind  QName
	// Block is the nested block of an at least one, none or count
	// condition.
	Block *Block
	// Any holds the conditions of an any of condition.
	Any []Condition
}

// DeriveType says what a derive item adds.
type DeriveType string

// The types of derive item.
const (
	DeriveLink  DeriveType = "link"
	DeriveKind  DeriveType = "kind"
	DeriveField DeriveType = "field"
)

// Derivation is one item in a derivative's derive list.
type Derivation struct {
	Type  DeriveType
	Pos   Pos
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

// Statement is a rule (a constraint or a derivative) or a test's pattern: a
// match, plus what to do with each row it finds. A constraint with no match
// has an empty Match and NoMatch set, and is checked once against all the
// facts.
type Statement struct {
	Q       QName
	Type    RuleType
	NoMatch bool
	Pos     Pos
	Says    string
	Tags    []Tag
	Match   Block
	Unless  []Condition
	Message string
	// MessagePos is the place of the message; the place of the statement
	// when it has none.
	MessagePos Pos
	Derive     []Derivation
}

// Exports lists what a package lets others import.
type Exports struct {
	Kinds      []string
	Links      []string
	ValueTypes []string
	Actors     []string
}

// OpenPoint is an extension point a package opens to others.
type OpenPoint struct {
	Pos    Pos
	Extend string
	Under  string
}

// TagDecl is one tag a manifest declares.
type TagDecl struct {
	Pos         Pos
	Name        string
	Description string
}

// Author is one person who wrote a package. Only Name is required.
type Author struct {
	Pos   Pos
	Name  string
	Email string
	URL   string
}

// Manifest is a package's package.of.yaml.
type Manifest struct {
	Pos          Pos
	Package      string
	Version      string
	Authors      []Author
	RDFNamespace string
	// Purpose says whether the package is a blueprint that is built
	// as code (PurposeBlueprint) or is knowledge for other packages
	// to use (PurposeKnowledge, the default).
	Purpose   string
	DependsOn map[string]string
	Exports   Exports
	OpenFor   []OpenPoint
	Tags      []TagDecl
}

// The purposes of a package (PK18).
const (
	PurposeBlueprint = "blueprint"
	PurposeKnowledge = "knowledge"
)

// Definition records where a name is defined in a package.
type Definition struct {
	Sort Sort
	Pos  Pos
	File string
	// InverseOf is set for a link's inverse name, and names that link.
	InverseOf string
}

// LoadedPackage is one package as the model has loaded it.
type LoadedPackage struct {
	Name     string
	Dir      string
	Manifest Manifest
	Files    []string
	Examples []string
	Tests    []string
	Docs     []string
	// Readme is the path of README.md at the top of the package, or "".
	Readme string
	Defs   map[string]Definition
	// Sections holds the names of the sections of each doc, by the path of
	// the doc. They are not names of the package: each belongs to its doc.
	Sections map[string]map[string]Definition
}

// World is every loaded package with its definitions resolved.
type World struct {
	Root       string
	Packages   map[string]LoadedPackage
	Kinds      map[QName]Kind
	Links      map[QName]Link
	ValueTypes map[QName]ValueType
	Docs       map[QName]Doc
	Statements map[QName]Statement
	Actions    map[QName]Action
	Actors     map[QName]Actor
	// Order lists every rule in the order it was read, so output is stable.
	Order []QName
	// Inverses maps a link's inverse name to the link.
	Inverses map[QName]QName
}
