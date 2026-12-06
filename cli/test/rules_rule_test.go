// SPDX-License-Identifier: Apache-2.0

package test

import (
	"fmt"
	"strings"
)

// A constraint, a derivative and a pattern of a test share most of their
// rules: each has its own copy, with its own number. The cases in
// sharedCases change the same block of each of the three, and expect the
// same message with the number of that copy.

// sharedRules gives the number of each shared rule for a constraint, a
// derivative and a pattern.
var sharedRules = map[string][3]string{
	"items":       {"CN2", "DV2", "TS5"},
	"ends":        {"CN3", "DV3", "TS6"},
	"endKinds":    {"CN4", "DV4", "TS6"},
	"vars":        {"CN5", "DV5", "TS7"},
	"scope":       {"CN6", "DV6", "TS7"},
	"conds":       {"CN7", "DV7", "TS16"},
	"types":       {"CN8", "DV8", "TS8"},
	"fields":      {"CN9", "DV9", "TS8"},
	"nodeKinds":   {"CN10", "DV10", "TS8"},
	"parts":       {"CN15", "DV18", "TS11"},
	"match":       {"CN16", "DV19", "TS12"},
	"oneKindItem": {"CN17", "DV20", "TS13"},
	"unused":      {"CN18", "DV21", "TS14"},
	"count":       {"CN19", "DV22", "TS17"},
}

// richLibrary gives the library the fields and kinds that conditions
// compare: pages and a shelf for a book, a name of its own type for a
// member, and a reference book.
var richLibrary = [][3]string{
	replace(libDefs, "    title: { type: string }\n", "    title: { type: string }\n    pages: { type: integer, optional: true }\n    shelf:\n      type: object\n      optional: true\n      properties:\n        room: { type: string }\n        row: { type: integer, optional: true }\n"),
	replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  fields:\n    name: { type: Name, optional: true }\n"),
	addDef(referenceBook + "\nName:\n  is: ValueType\n  definition: The name of a person.\n  type: string\n"),
}

// sharedBlock is the match and the filter that the three share, at the
// indent of the keys of a rule.
const sharedBlock = `  match:
    - kind: { name: Member, as: $member }
    - kind: { name: Book, as: $book }
    - kind: { name: Loan, as: $loan }
    - link: borrowedBy
      from: $loan
      to:   $member
    - link: lentBook
      from: $loan
      to:   $book
  filter:
    - node: $book
      field: title
      is set: true
`

// sharedConstraint is a constraint with the shared block.
const sharedConstraint = `memberBorrowsNoTitledBook:
  is: Rule
  type: constraint
  says: A member must not borrow a book that has a title.
` + sharedBlock + `  message: "{$member} must not borrow {$book}."
`

// The derivative of the library, with the filter of the shared block.
var sharedDerivative = replace(libDefs, "      to:   $book\n  derive:\n", "      to:   $book\n  filter:\n    - node: $book\n      field: title\n      is set: true\n  derive:\n")

// patternFile is a test file with a pattern that has the shared block. The
// facts give it one row.
const patternFile = "tests/pattern.of.yaml"

var sharedPattern = newFile(patternFile, `import:
  - from: file:../defs/library.of.yaml
    use: [Book, ReferenceBook, Member, Loan, lentBook, borrowedBy]

anaBorrowsTheAtlas:
  is: Test
  says: Ana borrows the atlas. Nobody borrows Dune.
  facts:
    - name: member/ana
      kind: Member
      fields: { name: ana }
    - name: book/dune
      kind: Book
      fields: { title: Dune }
    - name: book/atlas
      kind: ReferenceBook
      fields: { title: Atlas, pages: 600, shelf: { room: A } }
    - name: loan/1
      kind: Loan
      links: { lentBook: book/atlas, borrowedBy: member/ana }
  expect:
    matches:
      - are:
          - { $member: member/ana, $book: book/atlas, $loan: loan/1 }
`+indent(sharedBlock, 6))

// indent puts n spaces in front of each line. A text with no line end is
// a part of a line, and stays as it is.
func indent(s string, n int) string {
	if !strings.Contains(s, "\n") {
		return s
	}
	pad := strings.Repeat(" ", n)
	lines := strings.SplitAfter(s, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = pad + l
		}
	}
	return strings.Join(lines, "")
}

// sharedCase is one change of the shared block.
type sharedCase struct {
	rule, name string
	// want is the message, with %s for the number of the rule; "" when the
	// case keeps the rule.
	want     string
	old, new string
	// families limits the case to some of "CN", "DV" and "TS"; empty is all.
	families string
	extra    [][3]string
}

// cond adds conditions to the filter of the shared block.
func cond(rule, name, want, conditions string) sharedCase {
	return sharedCase{rule: rule, name: name, want: want, old: "      is set: true\n", new: "      is set: true\n" + conditions}
}

// changeShared changes a text in the shared block.
func changeShared(rule, name, want, old, new string) sharedCase {
	return sharedCase{rule: rule, name: name, want: want, old: old, new: new}
}

// A nested block with its own variable, used only inside the block.
const nestedOther = `    - none:
        match:
          - kind: { name: Loan, as: $other }
          - link: lentBook
            from: $other
            to:   $book
        filter:
          - node: $other
            does not equal:
              same as: $loan
`

var sharedCases = []sharedCase{
	changeShared("items", "match item that is neither a kind item nor a link item",
		"a match item is a kind item (kind:) or a link item (link:) (%s)",
		"    - kind: { name: Loan, as: $loan }\n", "    - kind: { name: Loan, as: $loan }\n    - fact: book/dune\n"),
	changeShared("items", "kind item without as",
		"a kind item needs as:, unless it is in a nested block with no link items (%s)",
		"{ name: Loan, as: $loan }", "{ name: Loan }"),
	changeShared("items", "as that is not a variable",
		`as: must be a variable: $, a lowercase letter, then letters and digits; not "loan" (%s)`,
		"as: $loan }", "as: loan }"),
	changeShared("items", "kind item that names a link",
		"lentBook is a Link, not a Kind (%s)",
		"{ name: Loan, as: $loan }", "{ name: lentBook, as: $loan }"),
	changeShared("items", "link item without to",
		"a link item needs to: (%s)",
		"      from: $loan\n      to:   $book\n", "      from: $loan\n"),
	changeShared("items", "link item that names a kind",
		"Book is a Kind, not a Link (%s)",
		"    - link: lentBook\n", "    - link: Book\n"),
	{rule: "items", name: "link item with an inverse name", families: "CN DV",
		old: "    - link: lentBook\n      from: $loan\n      to:   $book\n", new: "    - link: lentIn\n      from: $book\n      to:   $loan\n",
		extra: [][3]string{lentIn}},
	changeShared("items", "link item with repeated",
		"",
		"      from: $loan\n      to:   $member\n", "      from: $loan\n      to:   $member\n      repeated: true\n"),

	changeShared("ends", "end with a variable that has no kind item",
		"$nobody has no kind item in this match or one that encloses it (%s)",
		"      to:   $book\n", "      to:   $nobody\n"),
	changeShared("ends", "end that is not a variable",
		`"$Book" is not a variable: $, a lowercase letter, then letters and digits (%s)`,
		"      to:   $book\n", "      to:   $Book\n"),
	changeShared("ends", "end with a kind alone",
		"",
		"      from: $loan\n      to:   $book\n", "      from: $loan\n      to:   $book\n    - link: borrowedBy\n      from: $loan\n      to:   Member\n"),

	changeShared("endKinds", "ends that the link does not join",
		"lentBook joins a Loan here, and Book is not a Loan (%s)",
		"      from: $loan\n      to:   $book\n", "      from: $book\n      to:   $loan\n"),
	changeShared("endKinds", "end with a narrower kind",
		"",
		"{ name: Book, as: $book }", "{ name: ReferenceBook, as: $book }"),

	changeShared("vars", "condition with a name that is not a variable",
		`node: names a variable alone, not "book" (%s)`,
		"    - node: $book\n", "    - node: book\n"),
	changeShared("vars", "condition with a variable that has no kind item",
		"$nobody has no kind item (%s)",
		"    - node: $book\n", "    - node: $nobody\n"),
	cond("vars", "same as with a name that is not a variable",
		`same as: names a variable alone, not "member" (%s)`,
		"    - node: $book\n      does not equal:\n        same as: member\n"),
	cond("vars", "conditions on each variable",
		"",
		"    - node: $member\n      field: name\n      is set: true\n    - node: $loan\n      is a: Loan\n"),

	cond("scope", "variable of a nested block used outside it",
		"$other belongs to a nested block and is not used outside it (%s)",
		nestedOther+"    - node: $other\n      does not equal:\n        same as: $loan\n"),
	cond("scope", "variable of a nested block used inside it",
		"",
		nestedOther),

	changeShared("conds", "condition without a comparison word",
		"a condition needs a comparison word: one of [equals does not equal is above is below is at least is at most is one of], is a, is set or is not set (%s)",
		"      is set: true\n", "      looks like: Dune\n"),
	changeShared("conds", "is set without a field",
		"is set needs field: (%s)",
		"      field: title\n      is set: true\n", "      is set: true\n"),
	cond("conds", "is a next to a comparison",
		"a condition has one comparison word, not [is a equals] (%s)",
		"    - node: $book\n      is a: ReferenceBook\n      equals:\n        value: book/dune\n"),
	cond("conds", "is a that names a link",
		"lentBook is a Link, not a Kind (%s)",
		"    - node: $book\n      is a: lentBook\n"),
	changeShared("conds", "two comparison words",
		"a condition has one comparison word, not [is set is not set] (%s)",
		"      is set: true\n", "      is set: true\n      is not set: true\n"),
	cond("conds", "condition of each form",
		"",
		`    - any of:
        - node: $book
          is a: ReferenceBook
        - node: $book
          field: pages
          is above:
            value: 100
    - at least one:
        match:
          - link: borrowedBy
            from: Loan
            to:   $member
    - node: $book
      field: pages
      is one of:
        values: [600, 700]
`),

	cond("types", "fields of different value types",
		"title is a string and name is a Name; compare values of one type (%s)",
		"    - node: $book\n      field: title\n      equals:\n        same as:\n          node: $member\n          field: name\n"),
	cond("types", "literal that the field does not allow",
		"pages does not allow many: many is not of type integer (%s)",
		"    - node: $book\n      field: pages\n      equals:\n        value: many\n"),
	cond("types", "thing compared with a literal that is not an id",
		"$book without a field is compared by its id, so the value must be the id of a fact, not 3 (%s)",
		"    - node: $book\n      equals:\n        value: 3\n"),
	cond("types", "thing compared with a field",
		"a comparison compares a thing with a thing, or a field with a field (%s)",
		"    - node: $book\n      equals:\n        same as:\n          node: $member\n          field: name\n"),
	cond("types", "comparisons of one type",
		"",
		"    - node: $book\n      field: pages\n      is above:\n        value: 1\n    - node: $book\n      does not equal:\n        value: book/dune\n    - node: $member\n      field: name\n      equals:\n        same as:\n          node: $member\n          field: name\n"),

	changeShared("fields", "condition on a field that the kind does not have",
		"color is not a field of Book (%s)",
		"      field: title\n", "      field: color\n"),
	cond("fields", "same as with a field that the kind does not have",
		"title is not a field of Loan (%s)",
		"    - node: $book\n      field: title\n      equals:\n        same as:\n          node: $loan\n          field: title\n"),
	changeShared("fields", "field of a broader kind",
		"",
		"{ name: Book, as: $book }", "{ name: ReferenceBook, as: $book }"),

	cond("nodeKinds", "two things of kinds that are not related",
		"$loan is a Loan and $book is a Book, and neither kind is the other (%s)",
		"    - node: $loan\n      does not equal:\n        same as: $book\n"),
	cond("nodeKinds", "two things of related kinds",
		"",
		"    - none:\n        match:\n          - kind: { name: ReferenceBook, as: $other }\n          - link: lentBook\n            from: $loan\n            to:   $other\n        filter:\n          - node: $other\n            does not equal:\n              same as: $book\n"),

	cond("parts", "part next to a node alone",
		"part goes only next to field (%s)",
		"    - node: $book\n      part: room\n      is not set: true\n"),
	cond("parts", "part that the schema does not define",
		"the schema of shelf has no part [color] (%s)",
		"    - node: $book\n      field: shelf\n      part: color\n      is set: true\n"),
	cond("parts", "part of an object field",
		"",
		"    - node: $book\n      field: shelf\n      part: room\n      equals:\n        value: A\n"),

	changeShared("match", "match with no items",
		"match needs at least one item (%s)",
		strings.Split(sharedBlock, "  filter:\n")[0], "  match: []\n"),
	cond("match", "nested block without match",
		"match: is missing (%s)",
		"    - none:\n        filter:\n          - node: $book\n            is a: ReferenceBook\n"),
	cond("match", "nested block with match",
		"",
		nestedOther),

	changeShared("oneKindItem", "two kind items with one variable",
		"$loan already has a kind item (%s)",
		"    - kind: { name: Loan, as: $loan }\n", "    - kind: { name: Loan, as: $loan }\n    - kind: { name: Loan, as: $loan }\n"),
	cond("oneKindItem", "kind item in a nested block for a variable of the match",
		"$loan already has a kind item (%s)",
		"    - none:\n        match:\n          - kind: { name: Loan, as: $loan }\n          - link: lentBook\n            from: $loan\n            to:   $book\n"),
	cond("oneKindItem", "two variables of one kind",
		"",
		nestedOther),

	{rule: "unused", name: "variable at one link end only", families: "CN DV",
		want: "$other is used at one place only; give that end its kind alone (%s)",
		old:  "      from: $loan\n      to:   $book\n", new: "      from: $loan\n      to:   $book\n    - kind: { name: Book, as: $other }\n    - link: lentBook\n      from: $loan\n      to:   $other\n"},
	{rule: "unused", name: "kind item that nothing uses", families: "CN DV",
		want: "$other is used at one place only; give that end its kind alone (%s)",
		old:  "    - kind: { name: Loan, as: $loan }\n", new: "    - kind: { name: Loan, as: $loan }\n    - kind: { name: Book, as: $other }\n"},
	cond("unused", "variable of a nested block at one link end only",
		"$other is used at one place only; give that end its kind alone (%s)",
		"    - none:\n        match:\n          - kind: { name: Book, as: $other }\n          - link: lentBook\n            from: $loan\n            to:   $other\n"),
	cond("unused", "kind item without as in a nested block with no link items",
		"",
		"    - count:\n        match:\n          - kind: { name: Loan }\n      is at least:\n        value: 1\n"),

	cond("count", "count without a comparison word",
		"count needs one comparison word: equals, does not equal, is above, is below, is at least, is at most (%s)",
		"    - count:\n        match:\n          - kind: { name: Loan }\n"),
	cond("count", "count with is one of",
		"count takes equals, does not equal, is above, is below, is at least, is at most, not is one of (%s)",
		"    - count:\n        match:\n          - kind: { name: Loan }\n      is one of:\n        values: [1]\n"),
	cond("count", "count with a number that is not whole",
		"count compares with value: and a whole number, 0 or more (%s)",
		"    - count:\n        match:\n          - kind: { name: Loan }\n      is at least:\n        value: 1.5\n"),
	cond("count", "count with a number below 0",
		"count compares with value: and a whole number, 0 or more (%s)",
		"    - count:\n        match:\n          - kind: { name: Loan }\n      is at least:\n        value: -1\n"),
	cond("count", "count with one comparison word",
		"",
		"    - count:\n        match:\n          - kind: { name: Loan }\n      equals:\n        value: 1\n"),
}

// sharedRuleCases makes the cases of sharedCases for a constraint, a
// derivative and a pattern.
func sharedRuleCases() []ruleCase {
	var out []ruleCase
	for _, c := range sharedCases {
		numbers, ok := sharedRules[c.rule]
		if !ok {
			panic("no shared rule " + c.rule)
		}
		for i, family := range []string{"CN", "DV", "TS"} {
			if c.families != "" && !strings.Contains(c.families, family) {
				continue
			}
			rule := numbers[i]
			changes := append([][3]string{}, richLibrary...)
			command := "check"
			switch family {
			case "CN":
				changes = append(changes, addDef(sharedConstraint), replace(libDefs, c.old, c.new))
			case "DV":
				changes = append(changes, sharedDerivative, replace(libDefs, c.old, c.new))
			default:
				changes = append(changes, sharedPattern, replace(patternFile, indent(c.old, 6), indent(c.new, 6)))
				command = "test"
			}
			changes = append(changes, c.extra...)
			if c.want == "" {
				out = append(out, keeps(rule, c.name, command, changes...))
			} else {
				out = append(out, breaks(rule, c.name, command, fmt.Sprintf(c.want, rule), changes...))
			}
		}
	}
	return out
}

// constraint adds the shared constraint with one change.
func constraint(old, new string) [][3]string {
	out := append(append([][3]string{}, richLibrary...), addDef(sharedConstraint))
	if old != "" {
		out = append(out, replace(libDefs, old, new))
	}
	return out
}

// derivative changes the derivative of the library, with the shared
// filter.
func derivative(old, new string) [][3]string {
	out := append(append([][3]string{}, richLibrary...), sharedDerivative)
	if old != "" {
		out = append(out, replace(libDefs, old, new))
	}
	return out
}

// Cases for the rules of constraints (language/reference/constraint.md),
// next to the shared ones.
var constraintRuleCases = append(sharedRuleCases(), []ruleCase{
	breaks("CN1", "says with a variable", "check",
		"says names $member; the sentence is plain words, and variables belong to the logic (CN1)",
		constraint("says: A member must not", "says: $member must not")...),
	breaks("CN1", "constraint without says", "check",
		"memberBorrowsNoTitledBook needs says: (CN1)",
		constraint("  says: A member must not borrow a book that has a title.\n", "")...),
	keeps("CN1", "says in plain words", "check", constraint("", "")...),

	breaks("CN5", "message with a variable that has no kind item", "check",
		"$nobody has no kind item (CN5)",
		constraint(`message: "{$member} must`, `message: "{$nobody} must`)...),
	keeps("CN5", "message with a variable and a field", "check",
		constraint(`message: "{$member} must`, `message: "{$member: name} must`)...),

	breaks("CN6", "message with a variable of a nested block", "check",
		"$other belongs to a nested block and is not used outside it (CN6)",
		constraint("      is set: true\n  message: \"{$member}", "      is set: true\n"+nestedOther+"  message: \"{$other}")...),
	keeps("CN6", "message with variables of the match", "check",
		constraint("      is set: true\n  message: \"{$member}", "      is set: true\n"+nestedOther+"  message: \"{$loan} {$member}")...),

	breaks("CN9", "message with a field that the kind does not have", "check",
		"the message names color of $book, which is not a field of Book (CN9)",
		constraint(`borrow {$book}.`, `borrow {$book: color}.`)...),

	breaksAs("VT5", "CN8", "a value type and the built-in type of its schema", "check",
		"title is a string and name is a Name; compare values of one type (CN8)",
		constraint("      is set: true\n  message:", "      is set: true\n    - node: $book\n      field: title\n      equals:\n        same as:\n          node: $member\n          field: name\n  message:")...),
	keeps("VT5", "a field that narrows a value type keeps its type", "check",
		append(constraint("      is set: true\n  message:", "      is set: true\n    - node: $book\n      field: author\n      equals:\n        same as:\n          node: $member\n          field: name\n  message:"),
			replace(libDefs, "    pages: { type: integer, optional: true }\n", "    pages: { type: integer, optional: true }\n    author: { type: Name, maxLength: 40, optional: true }\n"))...),

	breaks("CN12", "constraint without a message", "check",
		"memberBorrowsNoTitledBook needs message: (CN12)",
		constraint("  message: \"{$member} must not borrow {$book}.\"\n", "")...),
	keeps("CN12", "constraint with a message", "check", constraint("", "")...),

	breaks("CN13", "constraint with derive", "check",
		"a constraint adds no facts, so it has no derive (CN13)",
		constraint("  message:", "  derive:\n    - link: hasBorrowed\n      from: $member\n      to:   $book\n  message:")...),
	keeps("CN13", "constraint without derive", "check", constraint("", "")...),

	breaks("CN20", "constraint with no match and no filter", "check",
		"constraint aRule has no match, so it needs filter: (CN20)",
		addDef("aRule:\n  is: Rule\n  type: constraint\n  says: Nothing.\n  message: Nothing.\n")),
	breaks("CN20", "constraint with no match and a placeholder", "check",
		"the message names {$book}, but a constraint with no match has no variables; its message has no placeholders (CN20)",
		addDef(strings.Replace(noMatch, "message: The library must hold one book or more.", `message: "{$book} must exist."`, 1))),
	keeps("CN20", "constraint with no match", "check",
		addDef(noMatch)),

	breaks("CN6", "unless with a variable of a nested block", "check",
		"$other belongs to a nested block and is not used outside it (CN6)",
		constraint("  message:", "  unless:\n"+nestedOther+"    - node: $other\n      does not equal:\n        same as: $loan\n  message:")...),
	keeps("CN7", "unless with conditions", "check",
		constraint("  message:", "  unless:\n    - node: $member\n      field: name\n      equals:\n        value: ana\n  message:")...),
}...)

// Cases for the rules of derivatives (language/reference/derivative.md),
// next to the shared ones.
var derivativeRuleCases = []ruleCase{
	breaks("DV1", "says with a variable", "check",
		"says names $member; the sentence is plain words, and variables belong to the logic (DV1)",
		derivative("says: A member has borrowed", "says: $member has borrowed")...),
	breaks("DV1", "derivative without says", "check",
		"memberHasBorrowedBook needs says: (DV1)",
		derivative("  says: A member has borrowed each book that one of their loans lends.\n", "")...),
	keeps("DV1", "says in plain words", "check", derivative("", "")...),

	breaks("DV5", "derive with a variable that has no kind item", "check",
		"$nobody has no kind item (DV5)",
		derivative("      from: $member\n      to:   $book\n", "      from: $nobody\n      to:   $book\n")...),
	keeps("DV5", "derive with variables of the match", "check", derivative("", "")...),

	breaks("DV12", "derivative without derive", "check",
		"derivative memberHasBorrowedBook needs derive: (DV12)",
		derivative("  derive:\n    - link: hasBorrowed\n      from: $member\n      to:   $book\n", "")...),
	breaks("DV12", "derive with no items", "check",
		"derive of memberHasBorrowedBook needs at least one item (DV12)",
		derivative("  derive:\n    - link: hasBorrowed\n      from: $member\n      to:   $book\n", "  derive: []\n")...),
	breaks("DV12", "derive item of an unknown form", "check",
		"a derive item adds a link (link:), a kind (becomes:) or a field value (set to:) (DV12)",
		derivative("      is set: true\n  derive:\n", "      is set: true\n  derive:\n    - node: $book\n      removes: title\n")...),
	keeps("DV12", "derive with an item of each form", "check",
		derivative("      is set: true\n  derive:\n", "      is set: true\n  derive:\n    - node: $book\n      becomes: ReferenceBook\n    - node: $book\n      field: pages\n      set to:\n        value: 100\n")...),

	breaks("DV13", "derived link between kinds that the link does not join", "check",
		"hasBorrowed joins a Member to a Book, not a Book to a Member (DV13)",
		derivative("      from: $member\n      to:   $book\n", "      from: $book\n      to:   $member\n")...),
	breaks("DV13", "derived kind that does not extend the kind of the variable", "check",
		"ReferenceBook does not extend Member, the kind of $member (DV13)",
		derivative("    - link: hasBorrowed\n      from: $member\n      to:   $book\n", "    - node: $member\n      becomes: ReferenceBook\n")...),
	breaks("DV13", "derived field that the kind does not have", "check",
		"title is not a field of Member (DV13)",
		derivative("    - link: hasBorrowed\n      from: $member\n      to:   $book\n", "    - node: $member\n      field: title\n      set to:\n        value: Ana\n")...),
	breaks("DV13", "derived field value that the field does not allow", "check",
		"pages does not allow",
		derivative("    - link: hasBorrowed\n      from: $member\n      to:   $book\n", "    - node: $book\n      field: pages\n      set to:\n        value: many\n")...),
	breaks("DV13", "derived field from a field of another type", "check",
		"pages is a number and name is a Name; a field takes a value of its own type (DV13)",
		derivative("    - link: hasBorrowed\n      from: $member\n      to:   $book\n", "    - node: $book\n      field: pages\n      set to:\n        same as:\n          node: $member\n          field: name\n")...),
	keeps("DV13", "derived link, kind and field", "check",
		derivative("    - link: hasBorrowed\n      from: $member\n      to:   $book\n", "    - link: hasBorrowed\n      from: $member\n      to:   $book\n    - node: $book\n      becomes: ReferenceBook\n    - node: $book\n      field: pages\n      set to:\n        value: 100\n")...),

	breaks("DV14", "derive with a variable of a nested block", "check",
		"$other has its kind item in a nested block; derive uses only variables of the derivative's own match (DV14)",
		derivative("      is set: true\n  derive:\n    - link: hasBorrowed\n      from: $member\n", "      is set: true\n"+nestedOther+"  derive:\n    - link: hasBorrowed\n      from: $other\n")...),
	keeps("DV14", "derive with variables of its own match", "check", derivative("", "")...),

	breaks("DV15", "two derivatives that set a field to different values", "check",
		"memberHasBorrowedBook and bookHasPages can both set pages of a Book, to different values; a field has one value (DV15)",
		append(derivative("    - link: hasBorrowed\n      from: $member\n      to:   $book\n", "    - link: hasBorrowed\n      from: $member\n      to:   $book\n    - node: $book\n      field: pages\n      set to:\n        value: 100\n"),
			replace(libDefs, "      set to:\n        value: 100\n", "      set to:\n        value: 100\n\nbookHasPages:\n  is: Rule\n  type: derivative\n  says: Each book has two hundred pages.\n  match:\n    - kind: { name: Book, as: $book }\n  derive:\n    - node: $book\n      field: pages\n      set to:\n        value: 200\n"))...),
	breaks("DV15", "derivative that gives two values to a field of one thing", "run examples/busy-week.of.yaml",
		"derivative memberHasBorrowedBook sets name of member/ana to Ben, but it is already Ana; a field has one value (DV15)",
		append(derivative("    - link: hasBorrowed\n      from: $member\n      to:   $book\n", "    - node: $member\n      field: name\n      set to:\n        same as:\n          node: $other\n          field: name\n"),
			replace(libDefs, "    - kind: { name: Loan, as: $loan }\n    - link: borrowedBy\n      from: $loan\n      to:   $member\n    - link: lentBook\n      from: $loan\n      to:   $book\n  filter:", "    - kind: { name: Loan, as: $loan }\n    - kind: { name: Member, as: $other }\n    - link: borrowedBy\n      from: $loan\n      to:   $member\n    - link: lentBook\n      from: $loan\n      to:   $book\n  filter:"),
			replace(libFacts, "member/ana:\n  is: Fact\n  kind: Member\n", "member/ana:\n  is: Fact\n  kind: Member\n  fields:\n    name: Ana\n\nmember/ben:\n  is: Fact\n  kind: Member\n  fields:\n    name: Ben\n"))...),
	keeps("DV15", "two derivatives that set a field to one value", "check",
		append(derivative("    - link: hasBorrowed\n      from: $member\n      to:   $book\n", "    - link: hasBorrowed\n      from: $member\n      to:   $book\n    - node: $book\n      field: pages\n      set to:\n        value: 100\n"),
			replace(libDefs, "      set to:\n        value: 100\n", "      set to:\n        value: 100\n\nbookHasPages:\n  is: Rule\n  type: derivative\n  says: Each book has one hundred pages.\n  match:\n    - kind: { name: Book, as: $book }\n  derive:\n    - node: $book\n      field: pages\n      set to:\n        value: 100\n"))...),

	breaks("DV16", "derivative with a message", "check",
		"a derivative rejects nothing, so it has no message (DV16)",
		derivative("  derive:\n", "  message: x\n  derive:\n")...),
	breaks("DV16", "derivative with unless", "check",
		"a derivative rejects nothing, so it has no unless (DV16)",
		derivative("  derive:\n", "  unless:\n    - node: $book\n      field: pages\n      is set: true\n  derive:\n")...),
	keeps("DV16", "derivative without message and unless", "check", derivative("", "")...),

	breaks("DV17", "derivatives that wait for each other", "check",
		"derivative readerIsTrusted depends, through none, count or is not set, on what it adds itself; it can never settle (DV17)",
		addDef(`readerIsTrusted:
  is: Rule
  type: derivative
  says: A member who has borrowed nothing is a trusted member.
  match:
    - kind: { name: Member, as: $member }
  filter:
    - none:
        match:
          - link: hasBorrowed
            from: $member
            to:   Book
  derive:
    - node: $member
      becomes: TrustedMember

TrustedMember:
  is: Kind
  extends: Member
  definition: A member whom the desk trusts.

trustedMemberHasBorrowedEachBook:
  is: Rule
  type: derivative
  says: A member who is not trusted has borrowed each book.
  match:
    - kind: { name: Member, as: $member }
    - kind: { name: Book, as: $book }
  filter:
    - none:
        match:
          - kind: { name: TrustedMember, as: $trusted }
        filter:
          - node: $trusted
            equals:
              same as: $member
  derive:
    - link: hasBorrowed
      from: $member
      to:   $book
`)),
	keeps("DV17", "derivative that waits for another", "check",
		addDef(`readerIsTrusted:
  is: Rule
  type: derivative
  says: A member who has borrowed nothing is a trusted member.
  match:
    - kind: { name: Member, as: $member }
  filter:
    - none:
        match:
          - link: hasBorrowed
            from: $member
            to:   Book
  derive:
    - node: $member
      becomes: TrustedMember

TrustedMember:
  is: Kind
  extends: Member
  definition: A member whom the desk trusts.
`)),
}

// The test file of the library, with one change.
func testFile(old, new string) [3]string { return replace(libTests, old, new) }

// Cases for the rules of tests (language/reference/test.md), next to the
// shared ones.
var testRuleCases = []ruleCase{
	breaks("TS1", "test file with no tests", "test",
		"a test file holds one or more Tests (TS1)",
		newFile("tests/empty.of.yaml", "import:\n  - from: file:../defs/library.of.yaml\n    use: []\n")),
	breaks("TS1", "test without says", "test",
		"test anaBorrowsDune needs says: (TS1)",
		testFile("  says: Ana borrows Dune, so she has borrowed it.\n", "")),
	breaks("TS1", "test without expect", "test",
		"test anaBorrowsDune needs expect: (TS1)",
		testFile("    derived:\n      - { link: hasBorrowed, from: member/ana, to: book/dune }\n\nanaBorrowsNothing:", "\nanaBorrowsNothing:"),
		testFile("  expect:\n\nanaBorrowsNothing:", "\nanaBorrowsNothing:")),
	keeps("TS1", "file of tests with says and expect", "test"),

	breaks("TS19", "fact of a test with is", "test",
		"a fact under facts needs no is:; everything under facts is a fact (TS19)",
		testFile("    - name: member/ana\n      kind: Member\n    - name: loan/1", "    - name: member/ana\n      is: Fact\n      kind: Member\n    - name: loan/1")),
	breaks("TS19", "fact of a test without a name", "test",
		"a fact under facts needs name: (TS19)",
		testFile("    - name: member/ana\n      kind: Member\n    - name: loan/1", "    - kind: Member\n    - name: loan/1")),
	breaks("TS19", "two facts of a test with one name", "test",
		"member/ana is already a fact of anaBorrowsDune (TS19)",
		testFile("    - name: loan/1", "    - name: member/ana\n      kind: Member\n    - name: loan/1")),
	breaks("TS19", "fact of a test with another key", "test",
		"owner is not allowed here; a fact of anaBorrowsDune has name, kind, fields and links (TS19)",
		testFile("    - name: member/ana\n      kind: Member\n    - name: loan/1", "    - name: member/ana\n      kind: Member\n      owner: ana\n    - name: loan/1")),
	breaks("TS19", "facts that are not a list", "test",
		"facts of anaBorrowsNothing is a list of facts, each with name, kind, fields and links (TS19)",
		testFile("  facts:\n    - name: member/ana\n      kind: Member\n    - name: book/dune\n      kind: Book\n      fields: { title: Dune }\n  expect:\n    notDerived:", "  facts:\n    member/ana:\n      kind: Member\n  expect:\n    notDerived:")),
	keeps("TS19", "facts with names, kinds, fields and links", "test"),

	rejects("TS2", "fact under derived that does not hold", "test",
		"expected derived, but not: member/ana has borrowed book/dune",
		testFile("        lentBook: book/dune\n        borrowedBy: member/ana\n  expect:\n    derived:", "        lentBook: book/dune\n  expect:\n    derived:")),
	rejects("TS2", "fact under notDerived that holds", "test",
		"expected not derived, but was: member/ana has borrowed book/dune",
		testFile("    - name: book/dune\n      kind: Book\n      fields: { title: Dune }\n  expect:\n    notDerived:", "    - name: book/dune\n      kind: Book\n      fields: { title: Dune }\n    - name: loan/1\n      kind: Loan\n      links:\n        lentBook: book/dune\n        borrowedBy: member/ana\n  expect:\n    notDerived:")),
	rejects("TS2", "fact that breaks a count the test does not expect", "test",
		"rejected unexpectedly by Loan.lentBook",
		testFile("        lentBook: book/dune\n        borrowedBy: member/ana\n  expect:\n    derived:", "        lentBook: book/dune\n        borrowedBy: member/ana\n    - name: loan/2\n      kind: Loan\n      links:\n        borrowedBy: member/ana\n  expect:\n    derived:")),
	rejects("TS2", "fact that does not obey its kind", "test",
		"book/dune needs title, which every Book has (FC3)",
		testFile("    - name: book/dune\n      kind: Book\n      fields: { title: Dune }\n    - name: member/ana\n      kind: Member\n    - name: loan/1", "    - name: book/dune\n      kind: Book\n    - name: member/ana\n      kind: Member\n    - name: loan/1")),
	keeps("TS2", "tests that pass", "test"),

	breaks("TS3", "rejected that names a derivative", "test",
		"memberHasBorrowedBook is a derivative rule; rejected names constraint rules and counts (TS3)",
		newFile("tests/rejected.of.yaml", "import:\n  - from: file:../defs/library.of.yaml\n    use: [Member, memberHasBorrowedBook]\n\nanaIsAMember:\n  is: Test\n  says: Ana is a member.\n  facts:\n    - name: member/ana\n      kind: Member\n  expect:\n    rejected: [memberHasBorrowedBook]\n")),
	breaks("TS3", "rejected that names a kind", "test",
		"Member is a Kind, not a Rule (TS3)",
		newFile("tests/rejected.of.yaml", "import:\n  - from: file:../defs/library.of.yaml\n    use: [Member]\n\nanaIsAMember:\n  is: Test\n  says: Ana is a member.\n  facts:\n    - name: member/ana\n      kind: Member\n  expect:\n    rejected: [Member]\n")),
	breaksAs("TS3", "FL9", "derived that names a link the file does not import", "test",
		"hasBorrowed is not defined in this file or imported (FL9)",
		testFile("    use: [Book, Member, Loan, lentBook, borrowedBy, hasBorrowed]", "    use: [Book, Member, Loan, lentBook, borrowedBy]"),
		testFile("          - link: hasBorrowed\n            from: $member\n            to:   book/dune\n", "          - link: lentBook\n            from: Loan\n            to:   book/dune\n          - link: borrowedBy\n            from: Loan\n            to:   $member\n")),
	keeps("TS3", "rejected that names a constraint", "test",
		addDef(noMatch),
		newFile("tests/rejected.of.yaml", "import:\n  - from: file:../defs/library.of.yaml\n    use: [Member, atLeastOneBook]\n\nanaIsAMember:\n  is: Test\n  says: Ana is a member, and the library has no book.\n  facts:\n    - name: member/ana\n      kind: Member\n  expect:\n    rejected: [atLeastOneBook]\n")),

	breaks("TS18", "count with another key", "test",
		"a count under rejected has kind and link (TS18)",
		newFile("tests/counts.of.yaml", loanWithoutBook("{ kind: Loan, link: lentBook, count: 0 }"))),
	breaks("TS18", "count without link", "test",
		"a count under rejected has kind and link (TS18)",
		newFile("tests/counts.of.yaml", loanWithoutBook("{ kind: Loan }"))),
	breaks("TS18", "count that the kind does not state", "test",
		"Loan states no count for borrowedBy (TS18)",
		newFile("tests/counts.of.yaml", strings.Replace(loanWithoutBook("{ kind: Loan, link: borrowedBy }"), "use: [Loan, lentBook]", "use: [Loan, lentBook, borrowedBy]", 1))),
	breaks("TS18", "count in the other direction", "test",
		"Book states no count for lentBook (TS18)",
		newFile("tests/counts.of.yaml", strings.Replace(loanWithoutBook("{ kind: Book, link: lentBook }"), "use: [Loan, lentBook]", "use: [Loan, Book, lentBook]", 1))),
	keeps("TS18", "count with kind and link", "test",
		newFile("tests/counts.of.yaml", loanWithoutBook("{ kind: Loan, link: lentBook }"))),

	breaks("TS15", "term of an unknown form", "test",
		"an expected item is a fact (link, from, to; node, becomes; node, field, set to) or a term (kind with is a, never is or can have; link with implies, chains or inverse of) (TS15)",
		newFile("tests/terms.of.yaml", terms("Book, Member", "      - kind: Book\n        is like: Member\n"))),
	breaks("TS15", "test with no facts and rejected", "test",
		"a test with no facts lists only terms, and no rejected (TS15)",
		newFile("tests/terms.of.yaml", terms("Book, lentIn", "      - kind: Book\n        can have: lentIn\n")+"    rejected: []\n"),
		lentIn),
	breaks("TS15", "test with no facts and a fact under derived", "test",
		"a test with no facts lists only terms (TS15)",
		newFile("tests/terms.of.yaml", terms("hasBorrowed", "      - { link: hasBorrowed, from: member/ana, to: book/dune }\n"))),
	keeps("TS15", "test with only terms", "test",
		newFile("tests/terms.of.yaml", terms("Book, lentBook, lentIn", "      - kind: Book\n        can have: lentIn\n      - link: lentIn\n        inverse of: lentBook\n")),
		lentIn),

	breaks("TS21", "pattern without are", "test",
		"a pattern under matches needs are: with the rows that it must find, or are: [] (TS21)",
		testFile("        are:\n          - $member: member/ana\n", "")),
	breaks("TS21", "matches that is not a list", "test",
		"matches is a list of patterns, each with match and are (TS21)",
		testFile("    matches:\n      - match:", "    matches:\n      x:\n      - match:")),
	breaks("TS21", "pattern with a key of a rule", "test",
		"message is not allowed here; allowed: [match filter unless are] (TS21)",
		testFile("        are:\n", "        message: Ana.\n        are:\n")),
	keeps("TS21", "pattern with match, filter, unless and are", "test",
		testFile("        are:\n", "        filter:\n          - node: $member\n            does not equal:\n              value: member/ben\n        unless:\n          - node: $member\n            equals:\n              value: member/ben\n        are:\n")),

	breaks("TS6", "id that is not a fact of the test", "test",
		"book/emma is not a kind, and not a fact of whoHasBorrowedDune (TS6)",
		testFile("to:   book/dune", "to:   book/emma")),
	keeps("TS6", "end with the id of a fact of the test", "test"),

	breaks("TS9", "row with a name that is not a variable", "test",
		"$reader is not a variable of the match; a row gives each of $member (TS9)",
		testFile("- $member: member/ana", "- $reader: member/ana")),
	breaks("TS9", "row without a variable", "test",
		"the row gives no $book; a row gives each variable of the match (TS9)",
		testFile("            to:   book/dune\n        are:\n", "            to:   $book\n          - kind: { name: Book, as: $book }\n        are:\n")),
	breaks("TS9", "are that is not a list", "test",
		"are is a list of rows, or [] when the pattern finds nothing (TS9)",
		testFile("        are:\n          - $member: member/ana\n", "        are: member/ana\n")),
	keeps("TS9", "rows with each variable", "test",
		testFile("            to:   book/dune\n        are:\n          - $member: member/ana\n", "            to:   $book\n          - kind: { name: Book, as: $book }\n        are:\n          - { $member: member/ana, $book: book/dune }\n")),

	rejects("TS10", "pattern that finds a row it does not list", "test",
		"matched unexpectedly: $member: member/ana",
		testFile("        are:\n          - $member: member/ana\n", "        are: []\n")),
	rejects("TS10", "pattern that does not find a row it lists", "test",
		"expected a match with $member: member/ben, but there is none",
		testFile("          - $member: member/ana\n", "          - $member: member/ana\n          - $member: member/ben\n")),
	keeps("TS10", "pattern with unless that removes its row", "test",
		testFile("        are:\n          - $member: member/ana\n", "        unless:\n          - node: $member\n            equals:\n              value: member/ana\n        are: []\n")),
}

// loanWithoutBook is a test file with a loan of no book, and an item under
// rejected.
func loanWithoutBook(item string) string {
	return `import:
  - from: file:../defs/library.of.yaml
    use: [Loan, lentBook]

aLoanOfNoBook:
  is: Test
  says: A loan lends no book.
  facts:
    - name: loan/1
      kind: Loan
  expect:
    rejected:
      - ` + item + "\n"
}

// terms is a test file that imports use, with a test with no facts and
// the terms under derived.
func terms(use, derived string) string {
	return `import:
  - from: file:../defs/library.of.yaml
    use: [` + use + `]

booksAreLent:
  is: Test
  says: A book can be lent.
  expect:
    derived:
` + derived
}
