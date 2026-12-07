// SPDX-License-Identifier: Apache-2.0

package derivative

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DV13 in language/reference/derivative.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks DV13" comment marks each line that the
// tool must report.
var _ = Describe("derivative", func() {

	Describe(rules.Rule("DV13"), func() {
		const derivedFieldFromAFieldOfAnotherType = `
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
			  derive:
			    - node: $book  # breaks DV13
			      field: pages
			      set to:
			        same as:
			          node: $member
			          field: name
		`

		It("rejects a derived field from a field of another type", func(ctx SpecContext) {
			library := rules.Defs(derivedFieldFromAFieldOfAnotherType)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV13",
				"DV13: pages is a number and name is a Name; a field takes a value of its own type",
			))
		})

		//
		// ---
		//

		const derivedFieldThatTheKindDoesNotHave = `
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
			  derive:
			    - node: $member  # breaks DV13
			      field: title
			      set to:
			        value: Ana
		`

		It("rejects a derived field that the kind does not have", func(ctx SpecContext) {
			library := rules.Defs(derivedFieldThatTheKindDoesNotHave)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV13",
				"DV13: title is not a field of Member",
			))
		})

		//
		// ---
		//

		const derivedFieldValueThatTheFieldDoesNotAllow = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    pages: { type: integer }

			bookHasManyPages:
			  is: Rule
			  type: derivative
			  says: Each book has many pages.
			  match:
			    - kind: { name: Book, as: $book }
			  derive:
			    - node: $book  # breaks DV13
			      field: pages
			      set to:
			        value: many
		`

		It("rejects a derived field value that the field does not allow", func(ctx SpecContext) {
			library := rules.Defs(derivedFieldValueThatTheFieldDoesNotAllow)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV13",
				"DV13: pages does not allow many: many is not of type integer",
			))
		})

		//
		// ---
		//

		const derivedKindThatDoesNotExtendTheKindOfTheVariable = `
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

			ReferenceBook:
			  is: Kind
			  definition: A book that stays in the reading room.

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
			  derive:
			    - node: $member  # breaks DV13
			      becomes: ReferenceBook
		`

		It("rejects a derived kind that does not extend the kind of the variable", func(ctx SpecContext) {
			library := rules.Defs(derivedKindThatDoesNotExtendTheKindOfTheVariable)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV13",
				"DV13: ReferenceBook does not extend Member, the kind of $member",
			))
		})

		//
		// ---
		//

		const derivedLinkBetweenKindsThatTheLinkDoesNotJoin = `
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
			  derive:
			    - link: hasBorrowed  # breaks DV13
			      from: $book
			      to:   $member
		`

		It("rejects a derived link between kinds that the link does not join", func(ctx SpecContext) {
			library := rules.Defs(derivedLinkBetweenKindsThatTheLinkDoesNotJoin)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DV13",
				"DV13: hasBorrowed joins a Member to a Book, not a Book to a Member",
			))
		})

		//
		// ---
		//

		const derivedLinkKindAndField = `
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

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.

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
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
			    - node: $book
			      becomes: ReferenceBook
			    - node: $book
			      field: pages
			      set to:
			        value: 100
		`

		It("accepts a derived link, kind and field", func(ctx SpecContext) {
			library := rules.Defs(derivedLinkKindAndField)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
