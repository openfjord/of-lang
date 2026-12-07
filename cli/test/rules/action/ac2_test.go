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
		const actionWithNoActsOn = `
			Librarian:
			  is: Kind
			  extends: Identity
			  definition: A person who works at the desk.

			renewLoan:
			  is: Action  # breaks AC2
			  definition: Gives a loan more time.
			  by: [Librarian]
		`

		It("rejects an action with no actsOn", func(ctx SpecContext) {
			library := rules.Defs(actionWithNoActsOn)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC2",
				"AC2: action renewLoan needs actsOn: the kind that it works on",
			))
		})

		//
		// ---
		//

		const actsOnAKindTheFileDoesNotHave = `
			Librarian:
			  is: Kind
			  extends: Identity
			  definition: A person who works at the desk.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  actsOn: Shelf  # breaks AC2
			  by: [Librarian]
		`

		It("rejects actsOn a kind that the file does not have", func(ctx SpecContext) {
			library := rules.Defs(actsOnAKindTheFileDoesNotHave)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC2",
				"FL9: Shelf is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const actsOnAUnion = `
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
			  is: Kind
			  extends: Identity
			  definition: A person who works at the desk.

			renewLoan:
			  is: Action
			  definition: Gives a loan more time.
			  actsOn: Reader
			  by: [Librarian]
		`

		It("accepts actsOn a union", func(ctx SpecContext) {
			library := rules.Defs(actsOnAUnion)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
