// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD3 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD3"), func() {
		const narrowerKindWithTheFieldsAndCountsOfTheBroaderKindDefs = `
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

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.

			ShortLoan:
			  is: Kind
			  extends: Loan
			  definition: A loan of one day.
		`

		const narrowerKindWithTheFieldsAndCountsOfTheBroaderKindFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [ReferenceBook, ShortLoan, Member, lentBook, borrowedBy]

			book/atlas:
			  is: Fact
			  kind: ReferenceBook
			  fields:
			    title: Atlas

			loan/2:
			  is: Fact
			  kind: ShortLoan
			  links:
			    lentBook: book/atlas
			    borrowedBy: member/ana

			member/ana:
			  is: Fact
			  kind: Member
		`

		It("accepts a narrower kind with the fields and counts of the broader kind", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, narrowerKindWithTheFieldsAndCountsOfTheBroaderKindDefs),
				rules.File("docs/examples/busy-week.of.yaml", narrowerKindWithTheFieldsAndCountsOfTheBroaderKindFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.Pass())
		})
	})
})
