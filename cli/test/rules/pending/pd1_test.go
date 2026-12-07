// SPDX-License-Identifier: Apache-2.0

package pending

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PD1 in language/reference/pending.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PD1" comment marks each line that the
// tool must report.
var _ = Describe("pending", func() {

	Describe(rules.Rule("PD1"), func() {
		const addedThatIsNotTrue = `
			Shelf:
			  is: Kind
			  pending: { added: yes }  # breaks PD1
			  definition: A shelf.
		`

		It("rejects added that is not true", func(ctx SpecContext) {
			library := rules.Defs(addedThatIsNotTrue)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PD1",
				"PD1: pending: { added: true } takes only true",
			))
		})

		//
		// ---
		//

		const pendingAsAWord = `
			Shelf:
			  is: Kind
			  pending: added  # breaks PD1
			  definition: A shelf.
		`

		It("rejects a pending as a word", func(ctx SpecContext) {
			library := rules.Defs(pendingAsAWord)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PD1",
				"PD1: pending is an object with one key, such as pending: { added: true }",
			))
		})

		//
		// ---
		//

		const pendingOfAnUnknownKey = `
			Shelf:
			  is: Kind
			  pending: { changed: true }  # breaks PD1
			  definition: A shelf.
		`

		It("rejects a pending of an unknown key", func(ctx SpecContext) {
			library := rules.Defs(pendingOfAnUnknownKey)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PD1",
				"PD1: pending is added, removed or updated, not \"changed\"",
			))
		})

		//
		// ---
		//

		const pendingOnAFactOfATestDefs = `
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

		const pendingOnAFactOfATestTests = `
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
			      pending: { added: true }  # breaks PD1
			    - name: loan/1
			      kind: Loan
			      links:
			        lentBook: book/dune
			        borrowedBy: member/ana
			  expect:
			    derived:
			      - { link: hasBorrowed, from: member/ana, to: book/dune }
		`

		It("rejects a pending on a fact of a test", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, pendingOnAFactOfATestDefs),
				rules.File("tests/loans.of.yaml", pendingOnAFactOfATestTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("PD1",
				"TS19: pending is not allowed here; a fact of anaBorrowsDune has name, kind, fields and links",
			))
		})

		//
		// ---
		//

		const pendingWithTwoKeys = `
			Shelf:
			  is: Kind
			  pending: { added: true, removed: true }  # breaks PD1
			  definition: A shelf.
		`

		It("rejects a pending with two keys", func(ctx SpecContext) {
			library := rules.Defs(pendingWithTwoKeys)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PD1",
				"PD1: pending has one key: added, removed or updated",
			))
		})

		//
		// ---
		//

		const statementsAddedRemovedAndUpdatedInEachFolderDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			Member:
			  is: Kind
			  definition: A person with a library card.
			  pending:
			    updated:
			      definition: A person who reads.

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			Shelf:
			  is: Kind
			  pending: { added: true }
			  definition: A shelf.

			OldShelf:
			  is: Kind
			  pending: { removed: true }
			  definition: An old shelf.
		`

		const statementsAddedRemovedAndUpdatedInEachFolderFacts = `
			member/ben:
			  is: Fact
			  pending: { removed: true }
			  kind: Member

			member/ana:
			  is: Fact
			  pending: { added: true }
			  kind: Member
		`

		const statementsAddedRemovedAndUpdatedInEachFolderTests = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, Member, hasBorrowed]

			anaBorrowsNothing:
			  is: Test
			  pending: { added: true }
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
		`

		It("accepts statements added, removed and updated in each folder", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, statementsAddedRemovedAndUpdatedInEachFolderDefs),
				rules.File("examples/busy-week.of.yaml", statementsAddedRemovedAndUpdatedInEachFolderFacts),
				rules.File("tests/loans.of.yaml", statementsAddedRemovedAndUpdatedInEachFolderTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
