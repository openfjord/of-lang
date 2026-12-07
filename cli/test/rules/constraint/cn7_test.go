// SPDX-License-Identifier: Apache-2.0

package constraint

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule CN7 in language/reference/constraint.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks CN7" comment marks each line that the
// tool must report.
var _ = Describe("constraint", func() {

	Describe(rules.Rule("CN7"), func() {
		const conditionWithoutAComparisonWord = `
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
			    - node: $book  # breaks CN7
			      field: title
			      looks like: Dune  # breaks CN7
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a condition without a comparison word", func(ctx SpecContext) {
			library := rules.Defs(conditionWithoutAComparisonWord)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN7",
				"CN7: a condition needs a comparison word: one of [equals does not equal is above is below is at least is at most is one of], is a, is set or is not set",
				"CN7: looks like is not allowed here; allowed: [node field part is a is set is not set equals does not equal is above is below is at least is at most is one of]",
			))
		})

		//
		// ---
		//

		const isANextToAComparison = `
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
			    - node: $book  # breaks CN7
			      is a: ReferenceBook
			      equals:
			        value: book/dune
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects is a next to a comparison", func(ctx SpecContext) {
			library := rules.Defs(isANextToAComparison)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN7",
				"CN7: a condition has one comparison word, not [is a equals]",
			))
		})

		//
		// ---
		//

		const isAThatNamesALink = `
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
			      is a: lentBook  # breaks CN7
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects is a that names a link", func(ctx SpecContext) {
			library := rules.Defs(isAThatNamesALink)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN7",
				"CN7: lentBook is a Link, not a Kind",
			))
		})

		//
		// ---
		//

		const isSetWithoutAField = `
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
			    - node: $book  # breaks CN7
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects is set without a field", func(ctx SpecContext) {
			library := rules.Defs(isSetWithoutAField)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN7",
				"CN7: is set needs field:",
			))
		})

		//
		// ---
		//

		const twoComparisonWords = `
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
			    - node: $book  # breaks CN7
			      field: title
			      is set: true
			      is not set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects two comparison words", func(ctx SpecContext) {
			library := rules.Defs(twoComparisonWords)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN7",
				"CN7: a condition has one comparison word, not [is set is not set]",
			))
		})

		//
		// ---
		//

		const conditionOfEachForm = `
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
			    - any of:
			        - node: $book
			          is a: ReferenceBook
			        - node: $book
			          field: pages
			          is above:
			            value: 100
			    - at least one:
			        match:
			          - link: borrowedBy
			            from: Loan
			            to:   $member
			    - node: $book
			      field: pages
			      is one of:
			        values: [600, 700]
			  message: "{$member} must not borrow {$book}."
		`

		It("accepts a condition of each form", func(ctx SpecContext) {
			library := rules.Defs(conditionOfEachForm)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const unlessWithConditions = `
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
			  unless:
			    - node: $member
			      field: name
			      equals:
			        value: ana
			  message: "{$member} must not borrow {$book}."
		`

		It("accepts unless with conditions", func(ctx SpecContext) {
			library := rules.Defs(unlessWithConditions)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
