// SPDX-License-Identifier: Apache-2.0

package constraint

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule CN15 in language/reference/constraint.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks CN15" comment marks each line that the
// tool must report.
var _ = Describe("constraint", func() {

	Describe(rules.Rule("CN15"), func() {
		const partNextToANodeAlone = `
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
			      part: room  # breaks CN15
			      is not set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects part next to a node alone", func(ctx SpecContext) {
			library := rules.Defs(partNextToANodeAlone)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN15",
				"CN15: part goes only next to field",
			))
		})

		//
		// ---
		//

		const partThatTheSchemaDoesNotDefine = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    shelf:
			      properties:
			        row: { type: integer, optional: true }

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
			    - node: $book  # breaks CN15
			      field: shelf
			      part: color
			      is set: true
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a part that the schema does not define", func(ctx SpecContext) {
			library := rules.Defs(partThatTheSchemaDoesNotDefine)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("CN15",
				"CN15: the schema of shelf has no part [color]",
			))
		})

		//
		// ---
		//

		const partOfAnObjectField = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    shelf:
			      properties:
			        room: { type: string }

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
			      field: shelf
			      part: room
			      equals:
			        value: A
			  message: "{$member} must not borrow {$book}."
		`

		It("accepts a part of an object field", func(ctx SpecContext) {
			library := rules.Defs(partOfAnObjectField)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
