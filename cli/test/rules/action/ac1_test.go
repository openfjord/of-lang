// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AC1 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AC1" comment marks each line that the
// tool must report.
var _ = Describe("action", func() {

	Describe(rules.Rule("AC1"), func() {
		const actionWithNoDefinition = `
			Loan:
			  is: Kind
			  definition: One book lent to one member.

			Librarian:
			  is: Kind
			  extends: Identity
			  definition: A person who works at the desk.

			renewLoan:
			  is: Action  # breaks AC1
			  actsOn: Loan
			  takes: [lentBook]
			  by: [Librarian]
		`

		It("rejects an action with no definition", func(ctx SpecContext) {
			library := rules.Defs(actionWithNoDefinition)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC1",
				"AC1: renewLoan needs definition:",
			))
		})

		//
		// ---
		//

		const actionWithADefinition = `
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

		It("accepts an action with a definition", func(ctx SpecContext) {
			library := rules.Defs(actionWithADefinition)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
