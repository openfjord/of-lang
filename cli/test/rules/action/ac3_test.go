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
			  is: Kind
			  extends: Identity
			  definition: A person who works at the desk.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  actsOn: Loan
			  takes: [colour]  # breaks AC3
			  by: [Librarian]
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
			  is: Kind
			  extends: Identity
			  definition: A person who works at the desk.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  actsOn: Loan
			  takes: [lentBook, lentBook]  # breaks AC3
			  by: [Librarian]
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
			  is: Kind
			  extends: Identity
			  definition: A person who works at the desk.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  actsOn: Book
			  takes: [title]
			  by: [Librarian]
		`

		It("accepts takes with a field of the kind", func(ctx SpecContext) {
			library := rules.Defs(takesAFieldOfTheKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
