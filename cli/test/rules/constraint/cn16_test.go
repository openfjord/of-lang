// SPDX-License-Identifier: Apache-2.0

package constraint

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule CN16 in language/reference/constraint.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks CN16" comment marks each line that the
// tool must report.
var _ = Describe("constraint", func() {

	Describe(rules.Rule("CN16"), func() {
		const matchWithNoItems = `
			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
			  match: []  # breaks CN16
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a match with no items", func(ctx SpecContext) {
			library := rules.Defs(matchWithNoItems)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN16",
				"CN16: match needs at least one item",
			))
		})

		//
		// ---
		//

		const nestedBlockWithoutMatch = `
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
			  definition: The member who took the book home.

			ReferenceBook:
			  is: Kind
			  definition: A book that stays in the reading room.

			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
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
			        filter:  # breaks CN16
			          - node: $book
			            is a: ReferenceBook
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a nested block without match", func(ctx SpecContext) {
			library := rules.Defs(nestedBlockWithoutMatch)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN16",
				"CN16: match: is missing",
			))
		})

		//
		// ---
		//

		const nestedBlockWithMatch = `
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

			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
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
			  message: "{$member} must not borrow {$book}."
		`

		It("accepts a nested block with match", func(ctx SpecContext) {
			library := rules.Defs(nestedBlockWithMatch)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
