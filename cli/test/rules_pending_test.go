// SPDX-License-Identifier: Apache-2.0

package test

// aConstraint is a constraint of the library: each loan lends a book.
const aConstraint = `loanIsForABook:
  is: Rule
  type: constraint
  says: A loan must lend a book.
  match:
    - kind: { name: Loan, as: $loan }
  filter:
    - none:
        match:
          - link: lentBook
            from: $loan
            to:   Book
  message: "{$loan} must lend a book."
`

// updatedMember is Member with a pending update of its definition.
var updatedMember = replace(libDefs, "Member:\n  is: Kind\n  definition: A person with a library card.\n",
	"Member:\n  is: Kind\n  definition: A person with a library card.\n  pending:\n    updated:\n      definition: A person who reads.\n")

// Cases for the rules of pending changes (language/reference/pending.md).
var pendingRuleCases = []ruleCase{
	breaks("PD1", "pending of an unknown key", "check",
		`pending is added, removed or updated, not "changed" (PD1)`,
		addDef("Shelf:\n  is: Kind\n  pending: { changed: true }\n  definition: A shelf.\n")),
	breaks("PD1", "pending as a word", "check",
		"pending is an object with one key, such as pending: { added: true } (PD1)",
		addDef("Shelf:\n  is: Kind\n  pending: added\n  definition: A shelf.\n")),
	breaks("PD1", "pending with two keys", "check",
		"pending has one key: added, removed or updated (PD1)",
		addDef("Shelf:\n  is: Kind\n  pending: { added: true, removed: true }\n  definition: A shelf.\n")),
	breaks("PD1", "added that is not true", "check",
		"pending: { added: true } takes only true (PD1)",
		addDef("Shelf:\n  is: Kind\n  pending: { added: yes }\n  definition: A shelf.\n")),
	breaksAs("PD1", "TS19", "pending on a fact of a test", "test",
		"pending is not allowed here; a fact of anaBorrowsDune has name, kind, fields and links (TS19)",
		testFile("    - name: member/ana\n      kind: Member\n    - name: loan/1", "    - name: member/ana\n      kind: Member\n      pending: { added: true }\n    - name: loan/1")),
	keeps("PD1", "statements added, removed and updated in each folder", "test",
		addDef("Shelf:\n  is: Kind\n  pending: { added: true }\n  definition: A shelf.\n\nOldShelf:\n  is: Kind\n  pending: { removed: true }\n  definition: An old shelf.\n"),
		updatedMember,
		replace(libFacts, "member/ana:\n  is: Fact\n", "member/ana:\n  is: Fact\n  pending: { added: true }\n"),
		replace(libFacts, "book/dune:\n  is: Fact\n", "member/ben:\n  is: Fact\n  pending: { removed: true }\n  kind: Member\n\nbook/dune:\n  is: Fact\n"),
		testFile("anaBorrowsNothing:\n  is: Test\n", "anaBorrowsNothing:\n  is: Test\n  pending: { added: true }\n")),

	breaks("PD2", "updated that is not a statement", "check",
		"pending: updated: holds the whole statement as it was before the change (PD2)",
		replace(libDefs, "Member:\n  is: Kind\n", "Member:\n  is: Kind\n  pending: { updated: true }\n")),
	breaks("PD2", "updated with pending", "check",
		"pending: updated: holds the statement without pending (PD2)",
		replace(libDefs, "Member:\n  is: Kind\n  definition: A person with a library card.\n",
			"Member:\n  is: Kind\n  definition: A person with a library card.\n  pending:\n    updated:\n      pending: { added: true }\n      definition: A person who reads.\n")),
	keeps("PD2", "update with the statement before the change", "check", updatedMember),

	breaks("PD3", "update that changes is", "check",
		"pending: updated: leaves out is: an update does not change what a statement is (PD3)",
		replace(libDefs, "Member:\n  is: Kind\n  definition: A person with a library card.\n",
			"Member:\n  is: Kind\n  definition: A person with a library card.\n  pending:\n    updated:\n      is: ValueType\n      definition: A person who reads.\n      type: string\n")),
	keeps("PD3", "update that keeps is", "check", updatedMember),

	breaksAs("PD4", "FL9", "version without the change that breaks a rule", "check",
		"without the pending change: Shelf is not defined in this file or imported (FL9)",
		addDef("Shelf:\n  is: Kind\n  pending: { added: true }\n  definition: A shelf in the reading room.\n\nholdsBook:\n  is: Link\n  from: Shelf\n  to: Book\n  reads: \"{from} holds {to}\"\n  definition: The book stands on the shelf.\n")),
	breaksAs("PD4", "FL9", "version with the change that breaks a rule", "check",
		"Shelf is not defined in this file or imported (FL9)",
		addDef("Shelf:\n  is: Kind\n  pending: { removed: true }\n  definition: A shelf in the reading room.\n\nholdsBook:\n  is: Link\n  from: Shelf\n  to: Book\n  reads: \"{from} holds {to}\"\n  definition: The book stands on the shelf.\n")),
	keeps("PD4", "versions that both pass", "check",
		addDef("Shelf:\n  is: Kind\n  pending: { added: true }\n  definition: A shelf in the reading room.\n\nholdsBook:\n  is: Link\n  pending: { added: true }\n  from: Shelf\n  to: Book\n  reads: \"{from} holds {to}\"\n  definition: The book stands on the shelf.\n")),
}

// lendingTag declares the tag lending in the manifest.
var lendingTag = manifestKeys("tags:\n  - name: lending\n    description: What the desk needs to lend books.\n")

// Cases for the rules of tags (language/reference/tag.md).
var tagRuleCases = []ruleCase{
	breaks("TG2", "tag in UpperCamelCase", "check",
		"the tag Lending must be lowerCamelCase (TG2)",
		manifestKeys("tags:\n  - name: Lending\n    description: What the desk needs to lend books.\n")),
	keeps("TG2", "tag in lowerCamelCase", "check",
		manifestKeys("tags:\n  - name: lendingDesk\n    description: What the desk needs to lend books.\n")),

	breaks("TG3", "tag that the manifest does not declare", "check",
		"the tag lending is not in the tags of the manifest (TG3)",
		replace(libDefs, "  definition: A person with a library card.\n", "  tags: [lending]\n  definition: A person with a library card.\n")),
	breaks("TG3", "tags that are not a list", "check",
		"tags is a list of tag names (TG3)",
		lendingTag, replace(libDefs, "  definition: A person with a library card.\n", "  tags: lending\n  definition: A person with a library card.\n")),
	breaksAs("TG3", "FL2", "tags on a doc", "check",
		"tags is not allowed here; allowed: [is path] (FL2)",
		append(docFiles, lendingTag, replace(libDefs, "  path: file:../docs/lending.md\n", "  path: file:../docs/lending.md\n  tags: [lending]\n"))...),
	breaksAs("TG3", "FL2", "tags on a test", "test",
		"tags is not allowed here; a test has is, says, facts and expect (FL2)",
		lendingTag, testFile("anaBorrowsNothing:\n  is: Test\n", "anaBorrowsNothing:\n  is: Test\n  tags: [lending]\n")),
	keeps("TG3", "tags on each sort of definition", "check",
		lendingTag,
		replace(libDefs, "Book:\n  is: Kind\n", "Book:\n  is: Kind\n  tags: [lending]\n"),
		replace(libDefs, "Member:\n  is: Kind\n", "Member:\n  is: Kind\n  tags: [lending]\n"),
		replace(libDefs, "Loan:\n  is: Kind\n", "Loan:\n  is: Kind\n  tags: [lending]\n"),
		replace(libDefs, "lentBook:\n  is: Link\n", "lentBook:\n  is: Link\n  tags: [lending]\n"),
		addDef("Title:\n  is: ValueType\n  tags: [lending]\n  definition: The title of a book.\n  type: string\n\n"+
			"loanIsForABook:\n  is: Rule\n  type: constraint\n  tags: [lending]\n  says: A loan must lend a book.\n  match:\n    - kind: { name: Loan, as: $loan }\n  filter:\n    - none:\n        match:\n          - link: lentBook\n            from: $loan\n            to:   Book\n  message: \"{$loan} must lend a book.\"\n")),

	breaks("TG4", "tag listed twice", "check",
		"the tag lending is listed twice (TG4)",
		lendingTag, replace(libDefs, "Book:\n  is: Kind\n", "Book:\n  is: Kind\n  tags: [lending, lending]\n")),
	keeps("TG4", "two tags", "check",
		manifestKeys("tags:\n  - name: lending\n    description: What the desk needs to lend books.\n  - name: stock\n    description: What the buyers need.\n"),
		replace(libDefs, "Book:\n  is: Kind\n", "Book:\n  is: Kind\n  tags: [lending, stock]\n")),

	breaks("TG5", "tagged link to a kind without the tag", "check",
		"lentBook has the tag lending and refers to Book, which does not have it (TG5)",
		lendingTag,
		replace(libDefs, "Loan:\n  is: Kind\n", "Loan:\n  is: Kind\n  tags: [lending]\n"),
		replace(libDefs, "lentBook:\n  is: Link\n", "lentBook:\n  is: Link\n  tags: [lending]\n")),
	breaks("TG5", "tagged kind that extends a kind without the tag", "check",
		"ReferenceBook has the tag lending and refers to Book, which does not have it (TG5)",
		lendingTag, addDef(referenceBook+"  tags: [lending]\n")),
	breaks("TG5", "tagged kind with a field of a value type without the tag", "check",
		"Book has the tag lending and refers to Title, which does not have it (TG5)",
		lendingTag,
		addDef("Title:\n  is: ValueType\n  definition: The title of a book.\n  type: string\n"),
		replace(libDefs, "Book:\n  is: Kind\n", "Book:\n  is: Kind\n  tags: [lending]\n"),
		replace(libDefs, "    title: { type: string }\n", "    title: { type: Title }\n")),
	breaks("TG5", "tagged kind with a count of a link without the tag", "check",
		"Loan has the tag lending and refers to lentBook, which does not have it (TG5)",
		lendingTag, replace(libDefs, "Loan:\n  is: Kind\n", "Loan:\n  is: Kind\n  tags: [lending]\n")),
	breaks("TG5", "tagged derivative that names a kind without the tag", "check",
		"memberHasBorrowedBook has the tag lending and refers to Member, which does not have it (TG5)",
		lendingTag, replace(libDefs, "  type: derivative\n", "  type: derivative\n  tags: [lending]\n")),
	breaks("TG5", "tagged link under a link without the tag", "check",
		"keepsBook has the tag lending and refers to hasBorrowed, which does not have it (TG5)",
		lendingTag,
		replace(libDefs, "Book:\n  is: Kind\n", "Book:\n  is: Kind\n  tags: [lending]\n"),
		replace(libDefs, "Member:\n  is: Kind\n", "Member:\n  is: Kind\n  tags: [lending]\n"),
		addDef("keepsBook:\n  is: Link\n  tags: [lending]\n  from: Member\n  to: Book\n  reads: \"{from} keeps {to}\"\n  definition: The member keeps the book.\n  under: hasBorrowed\n")),
	breaks("TG5", "tagged union that lists a kind without the tag", "check",
		"Reader has the tag lending and refers to Member, which does not have it (TG5)",
		lendingTag, addDef(readerUnion+"  tags: [lending]\n"),
		replace(libDefs, "PartnerLibrary:\n  is: Kind\n", "PartnerLibrary:\n  is: Kind\n  tags: [lending]\n")),
	keeps("TG5", "tagged definitions that refer to tagged definitions", "check",
		lendingTag,
		replace(libDefs, "Book:\n  is: Kind\n", "Book:\n  is: Kind\n  tags: [lending]\n"),
		replace(libDefs, "Member:\n  is: Kind\n", "Member:\n  is: Kind\n  tags: [lending]\n"),
		replace(libDefs, "Loan:\n  is: Kind\n", "Loan:\n  is: Kind\n  tags: [lending]\n"),
		replace(libDefs, "lentBook:\n  is: Link\n", "lentBook:\n  is: Link\n  tags: [lending]\n"),
		replace(libDefs, "borrowedBy:\n  is: Link\n", "borrowedBy:\n  is: Link\n  tags: [lending]\n"),
		replace(libDefs, "hasBorrowed:\n  is: Link\n", "hasBorrowed:\n  is: Link\n  tags: [lending]\n"),
		replace(libDefs, "  type: derivative\n", "  type: derivative\n  tags: [lending]\n")),
	keeps("TG5", "untagged definition that refers to a tagged one", "check",
		lendingTag, replace(libDefs, "Book:\n  is: Kind\n", "Book:\n  is: Kind\n  tags: [lending]\n")),
}
