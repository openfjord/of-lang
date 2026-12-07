// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AC3 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AC3" comment marks each line that the
// tool must report.
var _ = Describe("action", func() {

	Describe(rules.Rule("AC3"), func() {
		const takesANameTheKindDoesNotHave = `
			Loan:
			  is: Kind
			  definition: One book lent to one member.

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
			  takes: [colour]  # breaks AC3
			  actors: [Librarian]
		`

		It("rejects takes with a name that the kind does not have", func(ctx SpecContext) {
			library := rules.Defs(takesANameTheKindDoesNotHave)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC3",
				"AC3: renewLoan takes colour, which is not a field or a link of Loan",
			))
		})

		//
		// ---
		//

		const takesANameTwoTimes = `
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
			  takes: [lentBook, lentBook]  # breaks AC3
			  actors: [Librarian]
		`

		It("rejects takes with a name two times", func(ctx SpecContext) {
			library := rules.Defs(takesANameTwoTimes)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC3",
				"AC3: renewLoan takes lentBook two times",
			))
		})

		//
		// ---
		//

		const takesAFieldOfTheKind = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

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
			  target: Book
			  takes: [title]
			  actors: [Librarian]
		`

		It("accepts takes with a field of the kind", func(ctx SpecContext) {
			library := rules.Defs(takesAFieldOfTheKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
