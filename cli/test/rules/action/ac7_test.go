// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// AC7 of language/reference/action.md. The package of each case is a
// constant above the spec that runs it.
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
			  is: Kind
			  extends: Identity
			  definition: A person who works at the desk.

			renew:
			  is: Action  # breaks AC7
			  definition: Gives a loan more time.
			  actsOn: Loan
			  takes: [lentBook]
			  by: [Librarian]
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
			  is: Kind
			  extends: Identity
			  definition: A person who works at the desk.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  actsOn: Loan
			  takes: [lentBook]
			  by: [Librarian]
		`

		It("accepts an action name of two words", func(ctx SpecContext) {
			library := rules.Defs(actionNameOfTwoWords)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
