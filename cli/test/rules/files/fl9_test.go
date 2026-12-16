// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL9 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FL9" comment marks each line that the
// tool must report.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL9"), func() {
		const kindInATestThatTheFileDoesNotImportDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			Member:
			  is: Kind
			  definition: A person with a library card.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  says: A member has borrowed each book that one of their loans lends.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan, as: $loan }
			    - link: borrowedBy
			      from: $loan
			      to:   $member
			    - link: lentBook
			      from: $loan
			      to:   $book
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		const kindInATestThatTheFileDoesNotImportTests = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, Member, lentBook, borrowedBy, hasBorrowed]

			anaBorrowsDune:
			  is: Test
			  says: Ana borrows Dune, so she has borrowed it.
			  facts:
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: member/ana
			      kind: Member
			    - name: loan/1  # breaks FL9
			      kind: Loan
			      links:
			        lentBook: book/dune
			        borrowedBy: member/ana
			  expect:
			    derived:
			      - { link: hasBorrowed, from: member/ana, to: book/dune }

			whoHasBorrowedDune:
			  is: Test
			  says: Ana borrows Dune, so only Ana has borrowed Dune.
			  facts:
			    - name: member/ana
			      kind: Member
			    - name: loan/1  # breaks FL9
			      kind: Loan
			  expect:
			    matches:
			      - match:
			          - kind: { name: Member, as: $member }
			        are:
			          - $member: member/ana
		`

		It("rejects a kind in a test that the file does not import", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, kindInATestThatTheFileDoesNotImportDefs),
				rules.File("tests/loans.of.yaml", kindInATestThatTheFileDoesNotImportTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("FL9",
				"FL9: Loan is not defined in this file or imported",
				"FL9: Loan is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const kindOfAnotherFileOfDefinitionsShelf = `
			Shelf:
			  is: Kind
			  definition: A shelf.

			holdsBook:
			  is: Link
			  from: Shelf
			  to: Book  # breaks FL9
			  reads: "{from} holds {to}"
			  definition: The book stands on the shelf.
		`

		It("rejects a kind of another file of definitions", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("defs/shelf.of.yaml", kindOfAnotherFileOfDefinitionsShelf),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL9",
				"FL9: Book is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const kindThatIsNotImportedDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			referredBy:
			  is: Link
			  from: Member
			  to: Member
			  reads: "{from} was referred by {to}"
			  definition: The member who brought this member to the library.
		`

		const kindThatIsNotImportedFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member]

			member/ben:
			  is: Fact
			  kind: Member

			member/ana:  # breaks FL9
			  is: Fact
			  kind: Reader
		`

		It("rejects a kind that is not imported", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, kindThatIsNotImportedDefs),
				rules.File("docs/examples/busy-week.of.yaml", kindThatIsNotImportedFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL9",
				"FL9: Reader is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const namesThatAFileImportsDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			Member:
			  is: Kind
			  definition: A person with a library card.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.
		`

		const namesThatAFileImportsFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune

			member/ana:
			  is: Fact
			  kind: Member

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: book/dune
			    borrowedBy: member/ana
		`

		const namesThatAFileImportsTests = `
			anaBorrowsDune:
			  is: Test
			  says: Ana borrows Dune, so she has borrowed it.
			  facts:
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: member/ana
			      kind: Member
			    - name: loan/1
			      kind: Loan
			      links:
			        lentBook: book/dune
			        borrowedBy: member/ana
			  expect:
			    derived:
			      - { link: hasBorrowed, from: member/ana, to: book/dune }

			anaBorrowsNothing:
			  is: Test
			  says: Ana has no loan, so she has borrowed nothing. The facts of the other test do not count here.
			  facts:
			    - name: member/ana
			      kind: Member
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			  expect:
			    notDerived:
			      - { link: hasBorrowed, from: member/ana, to: book/dune }

			whoHasBorrowedDune:
			  is: Test
			  says: Ana borrows Dune, so only Ana has borrowed Dune.
			  facts:
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: member/ana
			      kind: Member
			    - name: loan/1
			      kind: Loan
			      links:
			        lentBook: book/dune
			        borrowedBy: member/ana
			  expect:
			    matches:
			      - match:
			          - kind: { name: Member, as: $member }
			          - link: hasBorrowed
			            from: $member
			            to:   book/dune
			        are:
			          - $member: member/ana
		`

		It("accepts names that a file imports", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, namesThatAFileImportsDefs),
				rules.File("docs/examples/busy-week.of.yaml", namesThatAFileImportsFacts),
				rules.File("tests/loans.of.yaml", namesThatAFileImportsTests),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
