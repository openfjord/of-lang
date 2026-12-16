// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AC9 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AC9" comment marks each line that the
// tool must report.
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
			  target: Loan
			  takes: [lentBook]
			  actors: [Librarian]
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
			import:
			  - from: file:lending.of.md
			    use: [LendingRules]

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
			  target: Loan
			  takes: [lentBook]
			  actors: [Librarian]
			  docs: [LendingRules]
		`

		const docsThatNameADocFines = `
			# Fines

			A late book costs a fine.
		`

		const docsThatNameADocLending = `
			---
			doc: LendingRules
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book). See [the fines](fines.of.md).
		`

		It("accepts docs that name a doc", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docsThatNameADocDefs),
				rules.File("defs/fines.of.md", docsThatNameADocFines),
				rules.File("defs/lending.of.md", docsThatNameADocLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
