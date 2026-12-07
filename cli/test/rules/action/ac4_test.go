// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AC4 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AC4" comment marks each line that the
// tool must report.
var _ = Describe("action", func() {

	Describe(rules.Rule("AC4"), func() {
		const actionWithNoActors = `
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
			  is: Action  # breaks AC4
			  definition: Gives a loan more time.
			  target: Loan
			  takes: [lentBook]
		`

		It("rejects an action with no actors", func(ctx SpecContext) {
			library := rules.Defs(actionWithNoActors)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC4",
				"AC4: action renewLoan needs actors, with one actor or more: an action that no actor can do is an error",
			))
		})

		//
		// ---
		//

		const actionWithAnEmptyListOfActors = `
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
			  is: Action  # breaks AC4
			  definition: Gives a loan more time.
			  target: Loan
			  takes: [lentBook]
			  actors: []
		`

		It("rejects an action with an empty list of actors", func(ctx SpecContext) {
			library := rules.Defs(actionWithAnEmptyListOfActors)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC4",
				"AC4: action renewLoan needs actors, with one actor or more: an action that no actor can do is an error",
			))
		})

		//
		// ---
		//

		const actionWithActors = `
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
			  actors: [Librarian]
		`

		It("accepts an action with actors", func(ctx SpecContext) {
			library := rules.Defs(actionWithActors)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
