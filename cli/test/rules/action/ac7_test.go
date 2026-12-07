// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AC7 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AC7" comment marks each line that the
// tool must report.
var _ = Describe("action", func() {

	Describe(rules.Rule("AC7"), func() {
		const actionNameOfOneWord = `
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

			renew:
			  is: Action  # breaks AC7
			  definition: Gives a loan more time.
			  target: Loan
			  takes: [lentBook]
			  actors: [Librarian]
		`

		It("rejects an action name of one word", func(ctx SpecContext) {
			library := rules.Defs(actionNameOfOneWord)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC7",
				"AC7: action renew needs two or more words in lowerCamelCase, such as retireService",
			))
		})

		//
		// ---
		//

		const actionNameOfTwoWords = `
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

		It("accepts an action name of two words", func(ctx SpecContext) {
			library := rules.Defs(actionNameOfTwoWords)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
