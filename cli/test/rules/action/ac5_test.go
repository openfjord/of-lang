// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AC5 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AC5" comment marks each line that the
// tool must report.
var _ = Describe("action", func() {

	Describe(rules.Rule("AC5"), func() {
		const actionByIdentityItself = `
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
			  by: [Identity]  # breaks AC5
		`

		It("rejects an action by Identity itself", func(ctx SpecContext) {
			library := rules.Defs(actionByIdentityItself)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC5",
				"AC5: renewLoan names Identity under by; name the identity kinds that can do it",
			))
		})

		//
		// ---
		//

		const identityNamedTwoTimes = `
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
			  by: [Librarian, Librarian]  # breaks AC5
		`

		It("rejects an identity named two times", func(ctx SpecContext) {
			library := rules.Defs(identityNamedTwoTimes)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC5",
				"AC5: renewLoan names Librarian two times under by",
			))
		})

		//
		// ---
		//

		const unionWithAKindThatIsNotAnIdentity = `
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
			  actsOn: Loan
			  takes: [lentBook]
			  by: [Reader]  # breaks AC5
		`

		It("rejects a union with a kind that is not an identity", func(ctx SpecContext) {
			library := rules.Defs(unionWithAKindThatIsNotAnIdentity)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC5",
				"AC5: Reader is a union with a kind that is not an identity, so it cannot do renewLoan; each listed kind must extend Identity",
			))
		})

		//
		// ---
		//

		const twoIdentities = `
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
			  by: [Librarian, Porter]

			Porter:
			  is: Kind
			  extends: Identity
			  definition: A person who carries the books.
		`

		It("accepts two identities", func(ctx SpecContext) {
			library := rules.Defs(twoIdentities)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
