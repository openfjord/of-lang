// SPDX-License-Identifier: Apache-2.0

package link

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule LK1 in language/reference/link.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks LK1" comment marks each line that the
// tool must report.
var _ = Describe("link", func() {

	Describe(rules.Rule("LK1"), func() {
		const inverseOfOneWord = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			borrowedBy:
			  is: Link  # breaks LK1
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  inverse: loans
			  definition: The member who took the book home.
		`

		It("rejects an inverse of one word", func(ctx SpecContext) {
			library := rules.Defs(inverseOfOneWord)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK1",
				"LK1: inverse loans needs two or more words in lowerCamelCase",
			))
		})

		//
		// ---
		//

		const linkInUppercamelcase = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			HoldsBook:
			  is: Link  # breaks LK1
			  from: Member
			  to: Book
			  reads: "{from} holds {to}"
			  definition: The member has the book at home.
		`

		It("rejects a link in UpperCamelCase", func(ctx SpecContext) {
			library := rules.Defs(linkInUppercamelcase)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK1",
				"LK1: link HoldsBook needs two or more words in lowerCamelCase, such as usesRecipe",
			))
		})

		//
		// ---
		//

		const linkOfOneWordDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			Loan:
			  is: Kind
			  definition: One book lent to one member.
			  links:
			    lends: exactly 1

			lends:
			  is: Link  # breaks LK1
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
			    - link: lends
			      from: $loan
			      to:   $book
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		const linkOfOneWordFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lends, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book

			member/ana:
			  is: Fact
			  kind: Member

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lends: book/dune
			    borrowedBy: member/ana
		`

		const linkOfOneWordTests = `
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
			        lends: book/dune
			        borrowedBy: member/ana
			  expect:
			    derived:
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
			        lends: book/dune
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

		It("rejects a link of one word", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkOfOneWordDefs),
				rules.File("docs/examples/busy-week.of.yaml", linkOfOneWordFacts),
				rules.File("tests/loans.of.yaml", linkOfOneWordTests),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK1",
				"LK1: link lends needs two or more words in lowerCamelCase, such as usesRecipe",
			))
		})

		//
		// ---
		//

		const linkAndInverseOfTwoWordsOrMoreDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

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
			  inverse: hasLoanOf
			  definition: The member who took the book home.
		`

		const linkAndInverseOfTwoWordsOrMoreFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book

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

		It("accepts a link and inverse of two words or more", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkAndInverseOfTwoWordsOrMoreDefs),
				rules.File("docs/examples/busy-week.of.yaml", linkAndInverseOfTwoWordsOrMoreFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
