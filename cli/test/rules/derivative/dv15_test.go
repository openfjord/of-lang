// SPDX-License-Identifier: Apache-2.0

package derivative

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DV15 in language/reference/derivative.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks DV15" comment marks each line that the
// tool must report.
var _ = Describe("derivative", func() {

	Describe(rules.Rule("DV15"), func() {
		const derivativeThatGivesTwoValuesToAFieldOfOneThingDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			Member:
			  is: Kind
			  definition: A person with a library card.
			  fields:
			    name: { type: Name, optional: true }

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

			Name:
			  is: ValueType
			  definition: The name of a person.

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  says: A member has borrowed each book that one of their loans lends.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan, as: $loan }
			    - kind: { name: Member, as: $other }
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
			  derive:
			    - node: $member  # breaks DV15
			      field: name
			      set to:
			        same as:
			          node: $other
			          field: name
		`

		const derivativeThatGivesTwoValuesToAFieldOfOneThingFacts = `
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
			  fields:
			    name: Ana

			member/ben:
			  is: Fact
			  kind: Member
			  fields:
			    name: Ben

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: book/dune
			    borrowedBy: member/ana
		`

		It("rejects a derivative that gives two values to a field of one thing", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, derivativeThatGivesTwoValuesToAFieldOfOneThingDefs),
				rules.File("docs/examples/busy-week.of.yaml", derivativeThatGivesTwoValuesToAFieldOfOneThingFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.BreakRule("DV15",
				"DV15: derivative memberHasBorrowedBook sets name of member/ana to Ben, but it is already Ana; a field has one value",
			))
		})

		//
		// ---
		//

		const twoDerivativesThatSetAFieldToDifferentValues = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages: { type: integer, optional: true }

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
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
			    - node: $book
			      field: pages
			      set to:
			        value: 100

			bookHasPages:
			  is: Rule
			  type: derivative
			  says: Each book has two hundred pages.
			  match:
			    - kind: { name: Book, as: $book }
			  derive:
			    - node: $book  # breaks DV15
			      field: pages
			      set to:
			        value: 200
		`

		It("rejects two derivatives that set a field to different values", func(ctx SpecContext) {
			library := rules.Defs(twoDerivativesThatSetAFieldToDifferentValues)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV15",
				"DV15: memberHasBorrowedBook and bookHasPages can both set pages of a Book, to different values; a field has one value",
			))
		})

		//
		// ---
		//

		const twoDerivativesThatSetAFieldToOneValue = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages: { type: integer, optional: true }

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
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
			    - node: $book
			      field: pages
			      set to:
			        value: 100

			bookHasPages:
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
		`

		It("accepts two derivatives that set a field to one value", func(ctx SpecContext) {
			library := rules.Defs(twoDerivativesThatSetAFieldToOneValue)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
