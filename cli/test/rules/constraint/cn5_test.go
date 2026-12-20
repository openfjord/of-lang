// SPDX-License-Identifier: Apache-2.0

package constraint

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule CN5 in language/reference/constraint.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks CN5" comment marks each line that the
// tool must report.
var _ = Describe("constraint", func() {

	Describe(rules.Rule("CN5"), func() {
		const conditionWithANameThatIsNotAVariable = `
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
			      to:   $book
			  filter:
			    - node: book  # breaks CN5
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a condition with a name that is not a variable", func(ctx SpecContext) {
			library := rules.Defs(conditionWithANameThatIsNotAVariable)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN5",
				"CN5: node: names a variable alone, not \"book\"",
			))
		})

		//
		// ---
		//

		const conditionWithAVariableThatHasNoKindItem = `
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
			      to:   $book
			  filter:
			    - node: $nobody  # breaks CN5
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a condition with a variable that has no kind item", func(ctx SpecContext) {
			library := rules.Defs(conditionWithAVariableThatHasNoKindItem)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN5",
				"CN5: $nobody has no kind item",
			))
		})

		//
		// ---
		//

		const messageWithAVariableThatHasNoKindItem = `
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

			loanOfABookWithoutATitle:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has no title.
			  match:
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan, as: $loan }
			    - link: borrowedBy
			      from: $loan
			      to:   Member
			    - link: lentBook
			      from: $loan
			      to:   $book
			  filter:
			    - node: $book
			      field: title
			      is not set: true
			  message: "{$member} must not borrow {$book}, which has no title."  # breaks CN5
		`

		It("rejects a message with a variable that has no kind item", func(ctx SpecContext) {
			library := rules.Defs(messageWithAVariableThatHasNoKindItem)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN5",
				"CN5: $member has no kind item",
			))
		})

		//
		// ---
		//

		const sameAsWithANameThatIsNotAVariable = `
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
			      to:   $book
			  filter:
			    - node: $book
			      field: title
			      is set: true
			    - node: $book
			      does not equal:
			        same as: member  # breaks CN5
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects same as with a name that is not a variable", func(ctx SpecContext) {
			library := rules.Defs(sameAsWithANameThatIsNotAVariable)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN5",
				"CN5: same as: names a variable alone, not \"member\"",
			))
		})

		//
		// ---
		//

		const conditionsOnEachVariable = `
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

			Name:
			  is: ValueType
			  definition: The name of a person.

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
			    - node: $member
			      field: name
			      is set: true
			    - node: $loan
			      is a: Loan
			  message: "{$member} must not borrow {$book}."
		`

		It("accepts conditions on each variable", func(ctx SpecContext) {
			library := rules.Defs(conditionsOnEachVariable)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const messageWithAVariableAndAField = `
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

			Name:
			  is: ValueType
			  definition: The name of a person.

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
			  message: "{$member.name} must not borrow {$book}."
		`

		It("accepts a message with a variable and a field", func(ctx SpecContext) {
			library := rules.Defs(messageWithAVariableAndAField)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
		//
		// ---
		//

		const messageWithTheOldFormOfAField = `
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

			Name:
			  is: ValueType
			  definition: The name of a person.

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
			  message: "{$member: name} must not borrow {$book}."  # breaks CN5
		`

		It("rejects a field of a variable in the form {$variable: field}", func(ctx SpecContext) {
			library := rules.Defs(messageWithTheOldFormOfAField)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN5",
				"CN5: the message writes {$member: name}; write a field of a variable as {$member.name}",
			))
		})
	})
})
