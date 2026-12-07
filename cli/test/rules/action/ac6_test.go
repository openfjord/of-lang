// SPDX-License-Identifier: Apache-2.0

package action

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AC6 in language/reference/action.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AC6" comment marks each line that the
// tool must report.
var _ = Describe("action", func() {

	Describe(rules.Rule("AC6"), func() {
		const actionAmongTheExamplesDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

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

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.
		`

		const actionAmongTheExamplesFacts = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune

			renewAll:  # breaks AC6
			  is: Action
			  definition: Gives each loan more time.
			  actsOn: Loan
			  by: [Member]

			member/ana:
			  is: Fact
			  kind: Member

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: book/dune
			    borrowedBy: member/ana
		`

		It("rejects an action among the examples", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, actionAmongTheExamplesDefs),
				rules.File("examples/busy-week.of.yaml", actionAmongTheExamplesFacts),
			)
			result := rules.Run(ctx, library, "examples/busy-week.of.yaml")
			Expect(result).To(rules.BreakRule("AC6",
				"FL4: renewAll says is: Action; a file of facts holds only facts",
			))
		})

		//
		// ---
		//

		const actionAmongTheDefinitions = `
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

		It("accepts an action among the definitions", func(ctx SpecContext) {
			library := rules.Defs(actionAmongTheDefinitions)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
