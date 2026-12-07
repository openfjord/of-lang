// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AC2 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AC2" comment marks each line that the
// tool must report.
var _ = Describe("action", func() {

	Describe(rules.Rule("AC2"), func() {
		const actionWithNoTarget = `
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
			  is: Action  # breaks AC2
			  definition: Gives a loan more time.
			  actors: [Librarian]
		`

		It("rejects an action with no target", func(ctx SpecContext) {
			library := rules.Defs(actionWithNoTarget)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC2",
				"AC2: action renewLoan needs target: the kind that it works on",
			))
		})

		//
		// ---
		//

		const targetTheFileDoesNotHave = `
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
			  target: Shelf  # breaks AC2
			  actors: [Librarian]
		`

		It("rejects a target that the file does not have", func(ctx SpecContext) {
			library := rules.Defs(targetTheFileDoesNotHave)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC2",
				"FL9: Shelf is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const unionAsTheTarget = `
			Member:
			  is: Kind
			  definition: A person with a library card.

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
			  target: Reader
			  actors: [Librarian]
		`

		It("accepts a union as the target", func(ctx SpecContext) {
			library := rules.Defs(unionAsTheTarget)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
