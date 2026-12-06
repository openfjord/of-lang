// SPDX-License-Identifier: Apache-2.0

package test

// Cases for the rules of facts (language/reference/fact.md).
var factRuleCases = []ruleCase{
	breaks("FC1", "fact without a kind", "check",
		"fact member/ana needs kind: (FC1)",
		replace(libFacts, "member/ana:\n  is: Fact\n  kind: Member\n", "member/ana:\n  is: Fact\n")),
	breaks("FC1", "fact of a link", "check",
		"lentBook is a Link, not a Kind (FC1)",
		replace(libFacts, "member/ana:\n  is: Fact\n  kind: Member\n", "member/ana:\n  is: Fact\n  kind: lentBook\n")),
	breaksAs("FC1", "FL9", "fact of a kind that the file does not import", "check",
		"Loan is not defined in this file or imported (FL9)",
		replace(libFacts, "use: [Book, Member, Loan,", "use: [Book, Member,")),
	keeps("FC1", "facts of imported kinds", "check"),

	breaksAs("FC6", "FL2", "fact that declares a field", "check",
		"definition is not allowed here; a fact has is, kind, fields and links (FL2)",
		replace(libFacts, "member/ana:\n  is: Fact\n", "member/ana:\n  is: Fact\n  definition: A reader.\n")),
	keeps("FC6", "facts with kinds, fields and links", "check"),

	breaks("FC2", "field that the kind does not have", "check",
		"color is not a field of Book (FC2)",
		replace(libFacts, "    title: Dune\n", "    title: Dune\n    color: red\n")),
	breaks("FC2", "link that the file does not import", "check",
		"hasBorrowed is not a link that this file imports (FC2)",
		replace(libFacts, "member/ana:\n  is: Fact\n  kind: Member\n", "member/ana:\n  is: Fact\n  kind: Member\n  links:\n    hasBorrowed: book/dune\n")),
	breaks("FC2", "link that the kind cannot have", "check",
		"lentBook starts at a Loan, so a Member cannot have it (FC2)",
		replace(libFacts, "member/ana:\n  is: Fact\n  kind: Member\n", "member/ana:\n  is: Fact\n  kind: Member\n  links:\n    lentBook: book/dune\n")),
	keeps("FC2", "field and link of a broader kind", "check",
		addDef(referenceBook+"\nShortLoan:\n  is: Kind\n  extends: Loan\n  definition: A loan of one day.\n"),
		replace(libFacts, "use: [Book, Member, Loan,", "use: [ReferenceBook, ShortLoan, Member,"),
		replace(libFacts, "  kind: Book\n", "  kind: ReferenceBook\n"),
		replace(libFacts, "  kind: Loan\n", "  kind: ShortLoan\n")),

	breaks("FC3", "fact without a required field", "run examples/busy-week.of.yaml",
		"book/dune needs title, which every Book has (FC3)",
		replace(libFacts, "  fields:\n    title: Dune\n", "")),
	keeps("FC3", "required field that a derivative sets, and a field with a default", "run examples/busy-week.of.yaml",
		withField("pages", "      type: integer\n"),
		withField("genre", "      enum: [fiction, history]\n      default: fiction\n"),
		addDef(`everyBookHasPages:
  is: Rule
  type: derivative
  says: Each book has one hundred pages.
  match:
    - kind: { name: Book, as: $book }
  derive:
    - node: $book
      field: pages
      set to:
        value: 100
`)),

	breaks("FC4", "value of the wrong type", "check",
		"title: 5 is not of type string (FC4)",
		replace(libFacts, "    title: Dune\n", "    title: 5\n")),
	breaks("FC4", "value that breaks a value type", "check",
		`code: "ABCDEFGHIJK" is longer than 10 characters (from Code) (FC4)`,
		addDef("Code:\n  is: ValueType\n  definition: A short code.\n  type: string\n  maxLength: 10\n"),
		withField("code", "      type: Code\n      optional: true\n"),
		bookFact("    code: ABCDEFGHIJK\n")),
	keeps("FC4", "values that the fields allow", "check",
		withField("pages", "      type: integer\n      minimum: 1\n      optional: true\n"),
		withField("shelf", "      type: object\n      properties:\n        room: { type: string }\n        row: { type: integer, optional: true }\n      optional: true\n"),
		bookFact("    pages: 300\n    shelf: { room: A }\n")),

	breaks("FC5", "link to a fact that is not in the file", "check",
		"member/ben is not a fact in this file (FC5)",
		replace(libFacts, "borrowedBy: member/ana", "borrowedBy: member/ben")),
	breaks("FC5", "link to a fact of another test", "test",
		"member/ben is not a fact of anaBorrowsNothing (FC5)",
		replace(libTests, "  expect:\n    notDerived:", "    - name: loan/2\n      kind: Loan\n      links:\n        lentBook: book/dune\n        borrowedBy: member/ben\n  expect:\n    notDerived:")),
	breaks("FC5", "link to a fact of another kind", "run examples/busy-week.of.yaml",
		"lentBook links loan/1 to member/ana, but member/ana is not a Book (FC5)",
		replace(libFacts, "    lentBook: book/dune\n", "    lentBook: member/ana\n")),
	keeps("FC5", "links to facts in the file, as a list and by an inverse name", "run examples/busy-week.of.yaml",
		lentIn,
		replace(libFacts, "use: [Book, Member, Loan, lentBook, borrowedBy]", "use: [Book, Member, Loan, lentIn, borrowedBy]"),
		replace(libFacts, "    title: Dune\n", "    title: Dune\n  links:\n    lentIn: [loan/1]\n"),
		replace(libFacts, "    lentBook: book/dune\n", "")),
}
