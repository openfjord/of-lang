// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD23 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD23"), func() {
		const factWithAnIdOfTheWrongFormDefs = `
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

		const factWithAnIdOfTheWrongFormFacts = `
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

		It("rejects a fact with an id of the wrong form", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factWithAnIdOfTheWrongFormDefs),
				rules.File("docs/examples/busy-week.of.yaml", factWithAnIdOfTheWrongFormFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.BreakRule("KD23",
				"rejected by Book.id: the id of book/dune must be book/Dune, from the form \"book/{title}\" of Book",
			))
		})

		//
		// ---
		//

		const factWithAnIdOfTheFormDefs = `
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
		`

		const factWithAnIdOfTheFormFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/Dune:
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
			    lentBook: book/Dune
			    borrowedBy: member/ana
		`

		It("accepts a fact with an id of the form", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factWithAnIdOfTheFormDefs),
				rules.File("docs/examples/busy-week.of.yaml", factWithAnIdOfTheFormFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.Pass())
		})
	})
})
