// SPDX-License-Identifier: Apache-2.0

package constraint

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule CN6 in language/reference/constraint.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks CN6" comment marks each line that the
// tool must report.
var _ = Describe("constraint", func() {

	Describe(rules.Rule("CN6"), func() {
		const messageWithAVariableOfANestedBlock = `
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

			loanWithoutAMember:
			  is: Rule
			  type: constraint
			  says: Each loan must be borrowed by a member with a name.
			  match:
			    - kind: { name: Loan, as: $loan }
			  filter:
			    - none:
			        match:
			          - kind: { name: Member, as: $reader }
			          - link: borrowedBy
			            from: $loan
			            to:   $reader
			        filter:
			          - node: $reader
			            field: name
			            is set: true
			  message: "{$loan} must be borrowed by {$reader}, who has a name."  # breaks CN6
		`

		It("rejects a message with a variable of a nested block", func(ctx SpecContext) {
			library := rules.Defs(messageWithAVariableOfANestedBlock)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN6",
				"CN6: $reader belongs to a nested block and is not used outside it",
			))
		})

		//
		// ---
		//

		const unlessWithAVariableOfANestedBlock = `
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
			  unless:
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
			    - node: $other  # breaks CN6
			      does not equal:
			        same as: $loan
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects unless with a variable of a nested block", func(ctx SpecContext) {
			library := rules.Defs(unlessWithAVariableOfANestedBlock)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN6",
				"CN6: $other belongs to a nested block and is not used outside it",
			))
		})

		//
		// ---
		//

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
			    - node: $other  # breaks CN6
			      does not equal:
			        same as: $loan
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a variable of a nested block used outside it", func(ctx SpecContext) {
			library := rules.Defs(variableOfANestedBlockUsedOutsideIt)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN6",
				"CN6: $other belongs to a nested block and is not used outside it",
			))
		})

		//
		// ---
		//

		const messageWithVariablesOfTheMatch = `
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
			  message: "{$loan} {$member} must not borrow {$book}."
		`

		It("accepts a message with variables of the match", func(ctx SpecContext) {
			library := rules.Defs(messageWithVariablesOfTheMatch)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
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

		It("accepts a variable of a nested block used inside it", func(ctx SpecContext) {
			library := rules.Defs(variableOfANestedBlockUsedInsideIt)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
