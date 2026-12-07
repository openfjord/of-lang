// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// AC9 of language/reference/action.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("action", func() {

	Describe(rules.Rule("AC9"), func() {
		const docsThatNameAKind = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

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
			  docs: [Book]  # breaks AC9
		`

		It("rejects docs that name a kind", func(ctx SpecContext) {
			library := rules.Defs(docsThatNameAKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("AC9",
				"AC9: Book is a Kind, not a Doc",
			))
		})

		//
		// ---
		//

		const docsThatNameADocDefs = `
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

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md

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
			  docs: [LendingRules]
		`

		const docsThatNameADocFines = `
			# Fines

			A late book costs a fine.
		`

		const docsThatNameADocLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("accepts docs that name a doc", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docsThatNameADocDefs),
				rules.File("docs/fines.md", docsThatNameADocFines),
				rules.File("docs/lending.md", docsThatNameADocLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
