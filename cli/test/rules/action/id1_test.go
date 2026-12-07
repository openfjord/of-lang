// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule ID1 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks ID1" comment marks each line that the
// tool must report.
var _ = Describe("action", func() {

	Describe(rules.Rule("ID1"), func() {
		const kindNamedIdentity = `
			IDENTITY:  # breaks ID1
			  is: Kind
			  definition: A kind with a name that the language keeps.
		`

		It("rejects a kind named IDENTITY", func(ctx SpecContext) {
			library := rules.Defs(kindNamedIdentity)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("ID1",
				"ID1: IDENTITY is the name of a kind that the language gives; choose a different name",
			))
		})

		//
		// ---
		//

		const extendsIdentityWithNoImport = `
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

		It("accepts a kind that extends Identity with no import", func(ctx SpecContext) {
			library := rules.Defs(extendsIdentityWithNoImport)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
