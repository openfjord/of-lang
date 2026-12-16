// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule VT5 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks VT5" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("VT5"), func() {
		const aValueTypeAndTheBuiltInTypeOfItsSchema = `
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
			    - node: $book  # breaks VT5
			      field: title
			      equals:
			        same as:
			          node: $member
			          field: name
			  message: "{$member} must not borrow {$book}."
		`

		It("rejects a value type and the built-in type of its schema", func(ctx SpecContext) {
			library := rules.Defs(aValueTypeAndTheBuiltInTypeOfItsSchema)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("VT5",
				"CN8: title is a string and name is a Name; compare values of one type",
			))
		})

		//
		// ---
		//

		const aFieldThatNarrowsAValueTypeKeepsItsTypeDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages: { type: integer, optional: true }
			    author: { type: Name, maxLength: 40, optional: true }
			    shelf:
			      type: object
			      optional: true
			      properties:
			        room: { type: string }
			        row: { type: integer, optional: true }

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
			    - node: $book
			      field: author
			      equals:
			        same as:
			          node: $member
			          field: name
			  message: "{$member} must not borrow {$book}."
		`

		const aFieldThatNarrowsAValueTypeKeepsItsTypeFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts a field that narrows a value type and keeps its type", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, aFieldThatNarrowsAValueTypeKeepsItsTypeDefs),
				rules.File("docs/examples/busy-week.of.yaml", aFieldThatNarrowsAValueTypeKeepsItsTypeFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
