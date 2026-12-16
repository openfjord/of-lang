// SPDX-License-Identifier: Apache-2.0

package link

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule LK2 in language/reference/link.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks LK2" comment marks each line that the
// tool must report.
var _ = Describe("link", func() {

	Describe(rules.Rule("LK2"), func() {
		const linkWithoutADefinition = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link  # breaks LK2
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
		`

		It("rejects a link without a definition", func(ctx SpecContext) {
			library := rules.Defs(linkWithoutADefinition)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK2",
				"LK2: lentBook needs definition:",
			))
		})

		//
		// ---
		//

		const linkWithoutReads = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link  # breaks LK2
			  from: Loan
			  to: Book
			  definition: The book that the loan lends out.
		`

		It("rejects a link without reads", func(ctx SpecContext) {
			library := rules.Defs(linkWithoutReads)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK2",
				"LK2: lentBook needs reads:",
			))
		})

		//
		// ---
		//

		const readsWithoutFrom = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "a loan is for {to}"  # breaks LK2
			  definition: The book that the loan lends out.
		`

		It("rejects reads without from", func(ctx SpecContext) {
			library := rules.Defs(readsWithoutFrom)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK2",
				"LK2: the reads of lentBook must use both {from} and {to}",
			))
		})

		//
		// ---
		//

		const linkWithReadsAndADefinitionDefs = `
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
			  links:
			    lentBook: exactly 1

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

		const linkWithReadsAndADefinitionFacts = `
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

		It("accepts a link with reads and a definition", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkWithReadsAndADefinitionDefs),
				rules.File("docs/examples/busy-week.of.yaml", linkWithReadsAndADefinitionFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
