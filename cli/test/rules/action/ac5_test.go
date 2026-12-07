// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AC5 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AC5" comment marks each line that the
// tool must report.
var _ = Describe("action", func() {

	Describe(rules.Rule("AC5"), func() {
		const kindUnderActors = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			Librarian:
			  is: Actor
			  links:
			    worksAtDesk: exactly 1

			worksAtDesk:
			  is: Link
			  from: Librarian
			  to: Desk
			  reads: "{from} works at {to}"
			  definition: The desk where the librarian lends books.

			Desk:
			  is: Kind
			  definition: A counter where the library lends books.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  target: Loan
			  takes: [lentBook]
			  actors: [Book]  # breaks AC5
		`

		It("rejects a kind under actors", func(ctx SpecContext) {
			library := rules.Defs(kindUnderActors)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC5",
				"AC5: Book is a Kind, not an actor; actors lists actors only",
			))
		})

		//
		// ---
		//

		const actorNamedTwoTimes = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			Librarian:
			  is: Actor
			  links:
			    worksAtDesk: exactly 1

			worksAtDesk:
			  is: Link
			  from: Librarian
			  to: Desk
			  reads: "{from} works at {to}"
			  definition: The desk where the librarian lends books.

			Desk:
			  is: Kind
			  definition: A counter where the library lends books.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  target: Loan
			  takes: [lentBook]
			  actors: [Librarian, Librarian]  # breaks AC5
		`

		It("rejects an actor named two times", func(ctx SpecContext) {
			library := rules.Defs(actorNamedTwoTimes)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC5",
				"AC5: renewLoan names Librarian two times under actors",
			))
		})

		//
		// ---
		//

		const unionUnderActors = `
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

			PartnerLibrary:
			  is: Kind
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]

			Librarian:
			  is: Actor
			  links:
			    worksAtDesk: exactly 1

			worksAtDesk:
			  is: Link
			  from: Librarian
			  to: Desk
			  reads: "{from} works at {to}"
			  definition: The desk where the librarian lends books.

			Desk:
			  is: Kind
			  definition: A counter where the library lends books.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  target: Loan
			  takes: [lentBook]
			  actors: [Reader]  # breaks AC5
		`

		It("rejects a union under actors", func(ctx SpecContext) {
			library := rules.Defs(unionUnderActors)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC5",
				"AC5: Reader is a Kind, not an actor; actors lists actors only",
			))
		})

		//
		// ---
		//

		const twoActors = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			Librarian:
			  is: Actor
			  links:
			    worksAtDesk: exactly 1

			worksAtDesk:
			  is: Link
			  from: Librarian
			  to: Desk
			  reads: "{from} works at {to}"
			  definition: The desk where the librarian lends books.

			Desk:
			  is: Kind
			  definition: A counter where the library lends books.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  target: Loan
			  takes: [lentBook]
			  actors: [Librarian, Porter]

			Porter:
			  is: Actor
			  links:
			    servesDesk: at least 1

			servesDesk:
			  is: Link
			  from: Porter
			  to: Desk
			  reads: "{from} carries books for {to}"
			  definition: A desk that the porter carries books for.
		`

		It("accepts two actors", func(ctx SpecContext) {
			library := rules.Defs(twoActors)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
