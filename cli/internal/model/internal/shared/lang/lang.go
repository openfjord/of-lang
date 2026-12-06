// SPDX-License-Identifier: Apache-2.0

// Package lang holds the language's fixed lists: which sorts of definition
// may appear where, the built-in package, the comparison words, and the ids
// of the rules that constraints, derivatives and patterns share. The types
// these lists use are in definitions.
package lang

import (
	"fmt"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

// DefinitionSorts are the sorts that may appear in defs/.
var DefinitionSorts = []definitions.Sort{definitions.SortKind, definitions.SortLink, definitions.SortValueType, definitions.SortRule, definitions.SortAction, definitions.SortDoc}

// BuiltinPkg is the package that holds the language's built-in definitions.
// The parentheses make it a name no package can have.
const BuiltinPkg = "(of-lang)"

// IdentityKind is the built-in kind for things that can perform actions. A
// kind is an identity only if it extends IdentityKind.
var IdentityKind = definitions.QName{Pkg: BuiltinPkg, Name: "Identity"}

// TestSorts are the sorts that may appear in tests/.
var TestSorts = []definitions.Sort{definitions.SortFact, definitions.SortTest}

// RuleTypes lists the values a rule's type can take.
var RuleTypes = []definitions.RuleType{definitions.RuleConstraint, definitions.RuleDerivative}

// Ref is what a name in a file's scope stands for. A link's inverse name is a
// Ref to the link with Inverted set.
type Ref struct {
	Sort     definitions.Sort
	Q        definitions.QName
	Inverted bool
	// Broken marks a name that the file imports from an import that
	// failed. The import has the problem, so a use of the name has none.
	Broken bool
}

// CountRange returns the fewest and the most links a count allows; most is -1
// when there is no upper limit.
func CountRange(c definitions.LinkCount) (fewest, most int) {
	switch c.Word {
	case definitions.CountExactly:
		return c.N, c.N
	case definitions.CountAtLeast:
		return c.N, -1
	case definitions.CountAtMost:
		return 0, c.N
	default:
		return 0, 0
	}
}

// CountText renders a count as it is written.
func CountText(c definitions.LinkCount) string {
	if c.Word == definitions.CountNone {
		return string(definitions.CountNone)
	}
	return fmt.Sprintf("%s %d", c.Word, c.N)
}

// Ops lists every comparison word, in the order messages list them.
var Ops = []definitions.Op{definitions.OpEquals, definitions.OpDoesNotEqual, definitions.OpIsAbove, definitions.OpIsBelow, definitions.OpIsAtLeast, definitions.OpIsAtMost, definitions.OpIsOneOf}

// Rules names the specification's rules that constraints, derivatives and
// test patterns share. Each of the three numbers its own copy of a rule, so
// a message can name the copy that applies.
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

// FindRules returns the rule names for a type of rule, or for a pattern.
func FindRules(t definitions.RuleType) Rules {
	return findRules(t)
}
