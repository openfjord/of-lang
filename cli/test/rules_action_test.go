// SPDX-License-Identifier: Apache-2.0

package test

import "strings"

// librarian is an identity of the library, and renewLoan an action that a
// librarian can do on a loan.
const librarian = `Librarian:
  is: Kind
  extends: Identity
  definition: A person who works at the desk.

renewLoan:
  is: Action
  definition: Gives a loan more time.
  actsOn: Loan
  takes: [lentBook]
  by: [Librarian]
`

// withAction adds the librarian and the action renewLoan, with one change
// to the text of the two. The cases are built before any test runs, so a
// case that names a text the statements do not have stops the tests.
func withAction(old, new string) [3]string {
	if old == "" {
		return addDef(librarian)
	}
	before, after, found := strings.Cut(librarian, old)
	if !found {
		panic("the librarian and renewLoan have no " + old)
	}
	return addDef(before + new + after)
}

// bookID gives Book the id form book/{title}.
var bookID = replace(libDefs, "  definition: A title the library holds.\n", "  definition: A title the library holds.\n  id: \"book/{title}\"\n")

// Cases for the rules of actions and identities (language/reference/action.md).
var actionRuleCases = []ruleCase{
	breaks("ID1", "kind named Identity", "check",
		"IDENTITY is the name of a kind that the language gives; choose a different name (ID1)",
		addDef("IDENTITY:\n  is: Kind\n  definition: A kind with a name that the language keeps.\n")),
	keeps("ID1", "kind that extends Identity with no import", "check", withAction("", "")),

	breaksAs("ID2", "AC5", "kind that does not extend Identity", "check",
		"Member is not an identity, so it cannot do renewLoan; a kind is an identity when it extends Identity (AC5)",
		withAction("by: [Librarian]", "by: [Member]")),
	keeps("ID2", "kind that extends an identity", "check",
		withAction("by: [Librarian]", "by: [HeadLibrarian]\n\nHeadLibrarian:\n  is: Kind\n  extends: Librarian\n  definition: The librarian who runs the desk.")),

	breaks("ID3", "fact that names Identity", "test",
		"fact ana names Identity; a fact names a kind that extends it (ID3)",
		testFile("    - name: member/ana\n      kind: Member\n    - name: loan/1", "    - name: member/ana\n      kind: Member\n    - name: ana\n      kind: Identity\n    - name: loan/1")),
	breaks("ID3", "derivative that becomes Identity", "check",
		"becomes names Identity; a derivative names a kind that extends it (ID3)",
		withAction("", ""),
		addDef("makeIdentity:\n  is: Rule\n  type: derivative\n  says: A member becomes an identity.\n  match:\n    - kind: { name: Member, as: $who }\n  derive:\n    - node: $who\n      becomes: Identity\n")),
	keeps("ID3", "fact of an identity kind", "test",
		withAction("", ""),
		replace(libTests, "use: [Book, Member, Loan, lentBook, borrowedBy, hasBorrowed]", "use: [Book, Member, Loan, Librarian, lentBook, borrowedBy, hasBorrowed]"),
		testFile("    - name: member/ana\n      kind: Member\n    - name: loan/1", "    - name: member/ana\n      kind: Member\n    - name: ana\n      kind: Librarian\n    - name: loan/1")),

	breaks("ID4", "union that lists Identity", "check",
		"Staff lists Identity; a union lists identity kinds, never Identity itself (ID4)",
		withAction("", ""),
		addDef("Staff:\n  is: Kind\n  definition: Anyone who works here.\n  oneOf: [Librarian, Identity]\n")),
	keeps("ID4", "union of identity kinds that can do an action", "check",
		withAction("by: [Librarian]", "by: [Staff]\n\nStaff:\n  is: Kind\n  definition: Anyone who works here.\n  oneOf: [Librarian, Porter]\n\nPorter:\n  is: Kind\n  extends: Identity\n  definition: A person who carries the books.")),

	breaks("AC1", "action with no definition", "check",
		"renewLoan needs definition: (AC1)",
		withAction("  definition: Gives a loan more time.\n", "")),
	keeps("AC1", "action with a definition", "check", withAction("", "")),

	breaks("AC2", "action with no actsOn", "check",
		"action renewLoan needs actsOn: the kind that it works on (AC2)",
		withAction("  actsOn: Loan\n  takes: [lentBook]\n", "")),
	breaksAs("AC2", "FL9", "actsOn a kind the file does not have", "check",
		"Shelf is not defined in this file or imported (FL9)",
		withAction("actsOn: Loan\n  takes: [lentBook]", "actsOn: Shelf")),
	keeps("AC2", "actsOn a union", "check",
		addDef(readerUnion),
		withAction("actsOn: Loan\n  takes: [lentBook]", "actsOn: Reader")),

	breaks("AC3", "takes a name the kind does not have", "check",
		"renewLoan takes colour, which is not a field or a link of Loan (AC3)",
		withAction("takes: [lentBook]", "takes: [colour]")),
	breaks("AC3", "takes a name two times", "check",
		"renewLoan takes lentBook two times (AC3)",
		withAction("takes: [lentBook]", "takes: [lentBook, lentBook]")),
	keeps("AC3", "takes a field and a link that starts and ends at the kind", "check",
		withAction("actsOn: Loan\n  takes: [lentBook]", "actsOn: Book\n  takes: [title]")),

	breaks("AC4", "action with no by", "check",
		"action renewLoan needs by, with one identity kind or more: an action that no identity can do is an error (AC4)",
		withAction("  by: [Librarian]\n", "")),
	breaks("AC4", "action with an empty by", "check",
		"(AC4)",
		withAction("by: [Librarian]", "by: []")),
	keeps("AC4", "action with by", "check", withAction("", "")),

	breaks("AC5", "action by Identity itself", "check",
		"renewLoan names Identity under by; name the identity kinds that can do it (AC5)",
		withAction("by: [Librarian]", "by: [Identity]")),
	breaks("AC5", "identity named two times", "check",
		"renewLoan names Librarian two times under by (AC5)",
		withAction("by: [Librarian]", "by: [Librarian, Librarian]")),
	breaks("AC5", "union with a kind that is not an identity", "check",
		"Reader is a union with a kind that is not an identity, so it cannot do renewLoan; each listed kind must extend Identity (AC5)",
		addDef(readerUnion),
		withAction("by: [Librarian]", "by: [Reader]")),
	keeps("AC5", "two identities", "check",
		withAction("by: [Librarian]", "by: [Librarian, Porter]\n\nPorter:\n  is: Kind\n  extends: Identity\n  definition: A person who carries the books.")),

	breaksAs("AC6", "FL4", "action among the examples", "run examples/busy-week.of.yaml",
		"renewAll says is: Action; a file of facts holds only facts (FL4)",
		replace(libFacts, "member/ana:\n", "renewAll:\n  is: Action\n  definition: Gives each loan more time.\n  actsOn: Loan\n  by: [Member]\n\nmember/ana:\n")),
	keeps("AC6", "action among the definitions", "check", withAction("", "")),

	breaks("AC7", "action name of one word", "check",
		"action renew needs two or more words in lowerCamelCase, such as retireService (AC7)",
		withAction("renewLoan:\n", "renew:\n")),
	keeps("AC7", "action name of two words", "check", withAction("", "")),

	breaks("AC8", "exported action", "check",
		"exports renewLoan, an action; an action is internal to its package (AC8)",
		withAction("", ""),
		manifestKeys("exports:\n  kinds: [renewLoan]\n")),

	breaks("AC9", "action with docs that name a kind", "check",
		"(AC9)",
		withAction("  by: [Librarian]\n", "  by: [Librarian]\n  docs: [Book]\n")),
	keeps("AC9", "action with docs that name a doc", "check",
		append(docFiles, withAction("  by: [Librarian]\n", "  by: [Librarian]\n  docs: [LendingRules]\n"))...),
}

// Cases for the ids of things (language/reference/kind.md#ids-of-things).
var idRuleCases = []ruleCase{
	breaks("KD20", "part that names nothing", "check",
		"the id of Book names name, which is not a field of Book and not a link that it counts as exactly 1 (KD20)",
		replace(libDefs, "  definition: A title the library holds.\n", "  definition: A title the library holds.\n  id: \"book/{name}\"\n")),
	breaks("KD20", "id with no part", "check",
		`id "book" has no part in braces; an id names one field or link or more (KD20)`,
		replace(libDefs, "  definition: A title the library holds.\n", "  definition: A title the library holds.\n  id: \"book\"\n")),
	breaks("KD20", "brace with no end", "check",
		`id "book/{title" has a { with no } after it (KD20)`,
		replace(libDefs, "  definition: A title the library holds.\n", "  definition: A title the library holds.\n  id: \"book/{title\"\n")),
	keeps("KD20", "id of a field and a link", "check",
		bookID,
		replace(libDefs, "  definition: One book lent to one member.\n", "  definition: One book lent to one member.\n  id: \"{lentBook}/loan\"\n")),

	breaks("KD21", "optional field part", "check",
		"the id of Book names title, which is optional and has no default; each part of an id needs a value (KD21)",
		bookID, replace(libDefs, "title: { type: string }", "title: { type: string, optional: true }")),
	breaks("KD21", "field part that is not text or a number", "check",
		"the id of Book names title, which is not text or a whole number (KD21)",
		bookID, replace(libDefs, "title: { type: string }", "title: { type: boolean }")),
	breaks("KD21", "link part with no count of exactly 1", "check",
		"the id of Loan names lentBook, which Loan does not count as exactly 1; a link part needs one thing at the other end (KD21)",
		replace(libDefs, "  definition: One book lent to one member.\n", "  definition: One book lent to one member.\n  id: \"{lentBook}/loan\"\n"),
		replace(libDefs, "lentBook: exactly 1", "lentBook: at most 1")),
	keeps("KD21", "field part with a default", "check",
		bookID, replace(libDefs, "title: { type: string }", "title: { type: string, optional: true, default: untitled }")),

	breaks("KD22", "union with an id", "check",
		"Reader is a union, so it has no id; its listed kinds keep their own (KD22)",
		addDef(readerUnion+"  id: \"reader/{x}\"\n")),
	keeps("KD22", "narrower kind with an id of its own", "check",
		bookID, addDef(referenceBook+"  id: \"reference/{title}\"\n")),

	rejects("KD23", "fact with an id of the wrong form", "run examples/busy-week.of.yaml",
		"Book.id: the id of book/dune must be book/Dune",
		bookID),
	keeps("KD23", "fact with an id of the form", "run examples/busy-week.of.yaml",
		bookID,
		replace(libFacts, "book/dune:", "book/Dune:"),
		replace(libFacts, "lentBook: book/dune", "lentBook: book/Dune")),

	breaks("TS22", "wrong id with another key", "test",
		"a wrong id under rejected has kind and id: true (TS22)",
		bookID,
		testFile("    derived:\n      - { link: hasBorrowed, from: member/ana, to: book/dune }\n", "    rejected:\n      - { kind: Book, id: true, link: lentBook }\n")),
	breaks("TS22", "wrong id of a kind with no form", "test",
		"Member has no id form, and no kind that it extends has one (TS22)",
		testFile("    derived:\n      - { link: hasBorrowed, from: member/ana, to: book/dune }\n", "    rejected:\n      - { kind: Member, id: true }\n")),
	keeps("TS22", "test that expects a wrong id", "test",
		addDef("Shelf:\n  is: Kind\n  definition: A shelf in the reading room.\n  id: \"shelf/{code}\"\n  fields:\n    code: { type: string }\n"),
		newFile("tests/shelves.of.yaml", shelfTest)),
}

// shelfTest is a test of a shelf whose id does not have the form of Shelf.
const shelfTest = `import:
  - from: file:../defs/library.of.yaml
    use: [Shelf]

shelfWithAWrongID:
  is: Test
  says: The id of a shelf comes from its code.
  facts:
    - name: shelf/1
      kind: Shelf
      fields: { code: A }
  expect:
    rejected:
      - { kind: Shelf, id: true }
`
