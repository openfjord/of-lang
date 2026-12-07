// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// ID4 of language/reference/action.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("action", func() {

	Describe(rules.Rule("ID4"), func() {
		const unionThatListsIdentity = `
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

			Staff:
			  is: Kind  # breaks ID4
			  definition: Anyone who works here.
			  oneOf: [Librarian, Identity]
		`

		It("rejects a union that lists Identity", func(ctx SpecContext) {
			library := rules.Defs(unionThatListsIdentity)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("ID4",
				"ID4: Staff lists Identity; a union lists identity kinds, never Identity itself",
			))
		})

		//
		// ---
		//

		const unionOfIdentityKinds = `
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
			  by: [Staff]

			Staff:
			  is: Kind
			  definition: Anyone who works here.
			  oneOf: [Librarian, Porter]

			Porter:
			  is: Kind
			  extends: Identity
			  definition: A person who carries the books.
		`

		It("accepts a union of identity kinds that can do an action", func(ctx SpecContext) {
			library := rules.Defs(unionOfIdentityKinds)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
