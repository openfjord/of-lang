// SPDX-License-Identifier: Apache-2.0

package constraint

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule CN3 in language/reference/constraint.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks CN3" comment marks each line that the
// tool must report.
var _ = Describe("constraint", func() {

	Describe(rules.Rule("CN3"), func() {
		const endThatIsNotAVariable = `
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
			      to:   $Book  # breaks CN3
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects an end that is not a variable", func(ctx SpecContext) {
			library := rules.Defs(endThatIsNotAVariable)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN3",
				"CN3: \"$Book\" is not a variable: $, a lowercase letter, then letters and digits",
			))
		})

		//
		// ---
		//

		const endWithAVariableThatHasNoKindItem = `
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
			      to:   $nobody  # breaks CN3
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects an end with a variable that has no kind item", func(ctx SpecContext) {
			library := rules.Defs(endWithAVariableThatHasNoKindItem)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN3",
				"CN3: $nobody has no kind item in this match or one that encloses it",
			))
		})

		//
		// ---
		//

		const endWithAKindAlone = `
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
			    - link: borrowedBy
			      from: $loan
			      to:   Member
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("accepts an end with a kind alone", func(ctx SpecContext) {
			library := rules.Defs(endWithAKindAlone)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
