// SPDX-License-Identifier: Apache-2.0

package derivative

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DV10 in language/reference/derivative.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks DV10" comment marks each line that the
// tool must report.
var _ = Describe("derivative", func() {

	Describe(rules.Rule("DV10"), func() {
		const twoThingsOfKindsThatAreNotRelated = `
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
			  filter:
			    - node: $book
			      field: title
			      is set: true
			    - node: $loan  # breaks DV10
			      does not equal:
			        same as: $book
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		It("rejects two things of kinds that are not related", func(ctx SpecContext) {
			library := rules.Defs(twoThingsOfKindsThatAreNotRelated)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV10",
				"DV10: $loan is a Loan and $book is a Book, and neither kind is the other",
			))
		})

		//
		// ---
		//

		const twoThingsOfRelatedKinds = `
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

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.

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
			    - none:
			        match:
			          - kind: { name: ReferenceBook, as: $other }
			          - link: lentBook
			            from: $loan
			            to:   $other
			        filter:
			          - node: $other
			            does not equal:
			              same as: $book
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		It("accepts two things of related kinds", func(ctx SpecContext) {
			library := rules.Defs(twoThingsOfRelatedKinds)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
