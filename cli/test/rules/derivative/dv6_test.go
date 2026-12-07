// SPDX-License-Identifier: Apache-2.0

package derivative

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DV6 in language/reference/derivative.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks DV6" comment marks each line that the
// tool must report.
var _ = Describe("derivative", func() {

	Describe(rules.Rule("DV6"), func() {
		const variableOfANestedBlockUsedOutsideIt = `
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
			    - none:
			        match:
			          - kind: { name: Loan, as: $other }
			          - link: lentBook
			            from: $other
			            to:   $book
			        filter:
			          - node: $other
			            does not equal:
			              same as: $loan
			    - node: $other  # breaks DV6
			      does not equal:
			        same as: $loan
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		It("rejects a variable of a nested block used outside it", func(ctx SpecContext) {
			library := rules.Defs(variableOfANestedBlockUsedOutsideIt)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV6",
				"DV6: $other belongs to a nested block and is not used outside it",
			))
		})

		//
		// ---
		//

		const variableOfANestedBlockUsedInsideIt = `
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
			    - none:
			        match:
			          - kind: { name: Loan, as: $other }
			          - link: lentBook
			            from: $other
			            to:   $book
			        filter:
			          - node: $other
			            does not equal:
			              same as: $loan
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		It("accepts a variable of a nested block used inside it", func(ctx SpecContext) {
			library := rules.Defs(variableOfANestedBlockUsedInsideIt)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
