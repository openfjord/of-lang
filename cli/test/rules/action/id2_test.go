// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule ID2 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks ID2" comment marks each line that the
// tool must report.
var _ = Describe("action", func() {

	Describe(rules.Rule("ID2"), func() {
		const kindThatDoesNotExtendIdentity = `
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

			Librarian:
			  is: Kind
			  extends: Identity
			  definition: A person who works at the desk.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  actsOn: Loan
			  takes: [lentBook]
			  by: [Member]  # breaks ID2
		`

		It("rejects an action by a kind that does not extend Identity", func(ctx SpecContext) {
			library := rules.Defs(kindThatDoesNotExtendIdentity)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("ID2",
				"AC5: Member is not an identity, so it cannot do renewLoan; a kind is an identity when it extends Identity",
			))
		})

		//
		// ---
		//

		const kindThatExtendsAnIdentity = `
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
			  by: [HeadLibrarian]

			HeadLibrarian:
			  is: Kind
			  extends: Librarian
			  definition: The librarian who runs the desk.
		`

		It("accepts an action by a kind that extends an identity", func(ctx SpecContext) {
			library := rules.Defs(kindThatExtendsAnIdentity)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
