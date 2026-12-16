// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule TS22 in language/reference/test.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks TS22" comment marks each line that the
// tool must report.
var _ = Describe("test", func() {

	Describe(rules.Rule("TS22"), func() {
		const wrongIdOfAKindWithNoFormDefs = `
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

		const wrongIdOfAKindWithNoFormTests = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy, hasBorrowed]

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
			    rejected:
			      - { kind: Member, id: true }  # breaks TS22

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

		It("rejects a wrong id of a kind with no form", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, wrongIdOfAKindWithNoFormDefs),
				rules.File("tests/loans.of.yaml", wrongIdOfAKindWithNoFormTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS22",
				"TS22: Member has no id form, and no kind that it extends has one",
			))
		})

		//
		// ---
		//

		const wrongIdWithAnotherKeyDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  id: "book/{title}"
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

		const wrongIdWithAnotherKeyTests = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy, hasBorrowed]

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
			    rejected:
			      - { kind: Book, id: true, link: lentBook }  # breaks TS22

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

		It("rejects a wrong id with another key", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, wrongIdWithAnotherKeyDefs),
				rules.File("tests/loans.of.yaml", wrongIdWithAnotherKeyTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS22",
				"TS22: a wrong id under rejected has kind and id: true",
			))
		})

		//
		// ---
		//

		const testThatExpectsAWrongIdDefs = `
			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.
			  id: "shelf/{code}"
			  fields:
			    code: { type: string }

			nextTo:
			  is: Link
			  from: Shelf
			  to: Shelf
			  reads: "{from} is next to {to}"
			  definition: The shelf beside this shelf.
		`

		const testThatExpectsAWrongIdTestsShelvesOfYaml = `
			import:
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

		It("accepts a test that expects a wrong id", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, testThatExpectsAWrongIdDefs),
				rules.File("tests/shelves.of.yaml", testThatExpectsAWrongIdTestsShelvesOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
