// SPDX-License-Identifier: Apache-2.0

package constraint

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule CN19 in language/reference/constraint.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks CN19" comment marks each line that the
// tool must report.
var _ = Describe("constraint", func() {

	Describe(rules.Rule("CN19"), func() {
		const countWithANumberBelow0 = `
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
			    - count:  # breaks CN19
			        match:
			          - kind: { name: Loan }
			      is at least:
			        value: -1
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects count with a number below 0", func(ctx SpecContext) {
			library := rules.Defs(countWithANumberBelow0)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN19",
				"CN19: count compares with value: and a whole number, 0 or more",
			))
		})

		//
		// ---
		//

		const countWithANumberThatIsNotWhole = `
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
			    - count:  # breaks CN19
			        match:
			          - kind: { name: Loan }
			      is at least:
			        value: 1.5
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects count with a number that is not whole", func(ctx SpecContext) {
			library := rules.Defs(countWithANumberThatIsNotWhole)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN19",
				"CN19: count compares with value: and a whole number, 0 or more",
			))
		})

		//
		// ---
		//

		const countWithIsOneOf = `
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
			    - count:  # breaks CN19
			        match:
			          - kind: { name: Loan }
			      is one of:  # breaks CN19
			        values: [1]
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects count with is one of", func(ctx SpecContext) {
			library := rules.Defs(countWithIsOneOf)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN19",
				"CN19: count takes equals, does not equal, is above, is below, is at least, is at most, not is one of",
				"CN19: is one of is not allowed here; allowed: [count equals does not equal is above is below is at least is at most]",
			))
		})

		//
		// ---
		//

		const countWithoutAComparisonWord = `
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
			    - count:  # breaks CN19
			        match:
			          - kind: { name: Loan }
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects count without a comparison word", func(ctx SpecContext) {
			library := rules.Defs(countWithoutAComparisonWord)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN19",
				"CN19: count needs one comparison word: equals, does not equal, is above, is below, is at least, is at most",
			))
		})

		//
		// ---
		//

		const countWithOneComparisonWord = `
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
			      equals:
			        value: 1
			  message: "{$member} must not borrow {$book}."
		`

		It("accepts count with one comparison word", func(ctx SpecContext) {
			library := rules.Defs(countWithOneComparisonWord)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
