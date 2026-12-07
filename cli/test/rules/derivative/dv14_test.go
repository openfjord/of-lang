// SPDX-License-Identifier: Apache-2.0

package derivative

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DV14 in language/reference/derivative.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks DV14" comment marks each line that the
// tool must report.
var _ = Describe("derivative", func() {

	Describe(rules.Rule("DV14"), func() {
		const deriveWithAVariableOfANestedBlock = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			Member:
			  is: Kind
			  definition: A person with a library card.
			  fields:
			    name: { type: string }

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
			  says: A member with a name has borrowed each book that one of their loans lends.
			  match:
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan, as: $loan }
			    - link: lentBook
			      from: $loan
			      to:   $book
			  filter:
			    - at least one:
			        match:
			          - kind: { name: Member, as: $reader }
			          - link: borrowedBy
			            from: $loan
			            to:   $reader
			        filter:
			          - node: $reader
			            field: name
			            is set: true
			  derive:
			    - link: hasBorrowed  # breaks DV14
			      from: $reader
			      to:   $book
		`

		It("rejects derive with a variable of a nested block", func(ctx SpecContext) {
			library := rules.Defs(deriveWithAVariableOfANestedBlock)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV14",
				"DV14: $reader has its kind item in a nested block; derive uses only variables of the derivative's own match",
			))
		})

		//
		// ---
		//

		const deriveWithVariablesOfItsOwnMatch = `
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
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		It("accepts derive with variables of its own match", func(ctx SpecContext) {
			library := rules.Defs(deriveWithVariablesOfItsOwnMatch)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
