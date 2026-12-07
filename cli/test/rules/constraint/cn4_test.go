// SPDX-License-Identifier: Apache-2.0

package constraint

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// CN4 of language/reference/constraint.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("constraint", func() {

	Describe(rules.Rule("CN4"), func() {
		const endsThatTheLinkDoesNotJoin = `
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
			      from: $book  # breaks CN4
			      to:   $loan  # breaks CN4
			  filter:
			    - node: $book
			      field: title
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects ends that the link does not join", func(ctx SpecContext) {
			library := rules.Defs(endsThatTheLinkDoesNotJoin)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN4",
				"CN4: lentBook joins a Loan here, and Book is not a Loan",
				"CN4: lentBook joins a Book here, and Loan is not a Book",
			))
		})

		//
		// ---
		//

		const endWithANarrowerKind = `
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

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.

			memberBorrowsNoTitledBook:
			  is: Rule
			  type: constraint
			  says: A member must not borrow a book that has a title.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: ReferenceBook, as: $book }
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
			  message: "{$member} must not borrow {$book}."
		`

		It("accepts an end with a narrower kind", func(ctx SpecContext) {
			library := rules.Defs(endWithANarrowerKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
