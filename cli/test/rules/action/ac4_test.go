// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// AC4 of language/reference/action.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("action", func() {

	Describe(rules.Rule("AC4"), func() {
		const actionWithNoBy = `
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
			  is: Action  # breaks AC4
			  definition: Gives a loan more time.
			  actsOn: Loan
			  takes: [lentBook]
		`

		It("rejects an action with no by", func(ctx SpecContext) {
			library := rules.Defs(actionWithNoBy)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC4",
				"AC4: action renewLoan needs by, with one identity kind or more: an action that no identity can do is an error",
			))
		})

		//
		// ---
		//

		const actionWithAnEmptyBy = `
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
			  is: Action  # breaks AC4
			  definition: Gives a loan more time.
			  actsOn: Loan
			  takes: [lentBook]
			  by: []
		`

		It("rejects an action with an empty by", func(ctx SpecContext) {
			library := rules.Defs(actionWithAnEmptyBy)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC4",
				"AC4: action renewLoan needs by, with one identity kind or more: an action that no identity can do is an error",
			))
		})

		//
		// ---
		//

		const actionWithBy = `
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

		It("accepts an action with by", func(ctx SpecContext) {
			library := rules.Defs(actionWithBy)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
