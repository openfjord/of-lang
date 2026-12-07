// SPDX-License-Identifier: Apache-2.0

package constraint

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule CN18 in language/reference/constraint.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks CN18" comment marks each line that the
// tool must report.
var _ = Describe("constraint", func() {

	Describe(rules.Rule("CN18"), func() {
		const kindItemThatNothingUses = `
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
			    - kind: { name: Book, as: $other }  # breaks CN18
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
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a kind item that nothing uses", func(ctx SpecContext) {
			library := rules.Defs(kindItemThatNothingUses)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN18",
				"CN18: $other is used at one place only; give that end its kind alone",
			))
		})

		//
		// ---
		//

		const variableAtOneLinkEndOnly = `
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
			    - kind: { name: Book, as: $other }  # breaks CN18
			    - link: lentBook
			      from: $loan
			      to:   $other
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a variable at one link end only", func(ctx SpecContext) {
			library := rules.Defs(variableAtOneLinkEndOnly)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN18",
				"CN18: $other is used at one place only; give that end its kind alone",
			))
		})

		//
		// ---
		//

		const variableOfANestedBlockAtOneLinkEndOnly = `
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
			          - kind: { name: Book, as: $other }  # breaks CN18
			          - link: lentBook
			            from: $loan
			            to:   $other
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a variable of a nested block at one link end only", func(ctx SpecContext) {
			library := rules.Defs(variableOfANestedBlockAtOneLinkEndOnly)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN18",
				"CN18: $other is used at one place only; give that end its kind alone",
			))
		})

		//
		// ---
		//

		const kindItemWithoutAsInANestedBlockWithNoLinkItems = `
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
			    - count:
			        match:
			          - kind: { name: Loan }
			      is at least:
			        value: 1
			  message: "{$member} must not borrow {$book}."
		`

		It("accepts a kind item without as in a nested block with no link items", func(ctx SpecContext) {
			library := rules.Defs(kindItemWithoutAsInANestedBlockWithNoLinkItems)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
