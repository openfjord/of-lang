// SPDX-License-Identifier: Apache-2.0

package derivative

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DV8 in language/reference/derivative.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks DV8" comment marks each line that the
// tool must report.
var _ = Describe("derivative", func() {

	Describe(rules.Rule("DV8"), func() {
		const fieldsOfDifferentValueTypes = `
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

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			Name:
			  is: ValueType
			  definition: The name of a person.

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  says: A member has borrowed each book that one of their loans lends.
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
			    - node: $book  # breaks DV8
			      field: title
			      equals:
			        same as:
			          node: $member
			          field: name
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		It("rejects fields of different value types", func(ctx SpecContext) {
			library := rules.Defs(fieldsOfDifferentValueTypes)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV8",
				"DV8: title is a string and name is a Name; compare values of one type",
			))
		})

		//
		// ---
		//

		const literalThatTheFieldDoesNotAllow = `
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

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  says: A member has borrowed each book that one of their loans lends.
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
			      field: pages
			      equals:
			        value: many  # breaks DV8
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		It("rejects a literal that the field does not allow", func(ctx SpecContext) {
			library := rules.Defs(literalThatTheFieldDoesNotAllow)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV8",
				"DV8: pages does not allow many: many is not of type integer",
			))
		})

		//
		// ---
		//

		const thingComparedWithAField = `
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

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			Name:
			  is: ValueType
			  definition: The name of a person.

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  says: A member has borrowed each book that one of their loans lends.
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
			    - node: $book  # breaks DV8
			      equals:
			        same as:
			          node: $member
			          field: name
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		It("rejects a thing compared with a field", func(ctx SpecContext) {
			library := rules.Defs(thingComparedWithAField)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV8",
				"DV8: a comparison compares a thing with a thing, or a field with a field",
			))
		})

		//
		// ---
		//

		const thingComparedWithALiteralThatIsNotAnId = `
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

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  says: A member has borrowed each book that one of their loans lends.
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
			      equals:
			        value: 3  # breaks DV8
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		It("rejects a thing compared with a literal that is not an id", func(ctx SpecContext) {
			library := rules.Defs(thingComparedWithALiteralThatIsNotAnId)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV8",
				"DV8: $book without a field is compared by its id, so the value must be the id of a fact, not 3",
			))
		})

		//
		// ---
		//

		const comparisonsOfOneType = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    pages: { type: integer, optional: true }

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

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			Name:
			  is: ValueType
			  definition: The name of a person.

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  says: A member has borrowed each book that one of their loans lends.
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
			      field: pages
			      is above:
			        value: 1
			    - node: $book
			      does not equal:
			        value: book/dune
			    - node: $member
			      field: name
			      equals:
			        same as:
			          node: $member
			          field: name
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		It("accepts comparisons of one type", func(ctx SpecContext) {
			library := rules.Defs(comparisonsOfOneType)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
