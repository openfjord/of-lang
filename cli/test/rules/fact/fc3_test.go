// SPDX-License-Identifier: Apache-2.0

package fact

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FC3 in language/reference/fact.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FC3" comment marks each line that the
// tool must report.
var _ = Describe("fact", func() {

	Describe(rules.Rule("FC3"), func() {
		const factWithoutARequiredFieldDefs = `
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

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			memberHasBorrowedBook:
			  is: Rule
			  type: derivative
			  says: A member has borrowed each book that one of their loans lends.
			  match:
			    - kind: { name: Member, as: $member }
			    - kind: { name: Book, as: $book }
			    - kind: { name: Loan, as: $loan }
			    - link: borrowedBy
			      from: $loan
			      to:   $member
			    - link: lentBook
			      from: $loan
			      to:   $book
			  derive:
			    - link: hasBorrowed
			      from: $member
			      to:   $book
		`

		const factWithoutARequiredFieldFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:  # breaks FC3
			  is: Fact
			  kind: Book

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

		It("rejects a fact without a required field", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factWithoutARequiredFieldDefs),
				rules.File("docs/examples/busy-week.of.yaml", factWithoutARequiredFieldFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.BreakRule("FC3",
				"FC3: book/dune needs title, which every Book has",
			))
		})

		//
		// ---
		//

		const requiredFieldThatADerivativeSetsAndAFieldWithADefaultDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			    genre:
			      enum: [fiction, history]
			      default: fiction
			    pages:
			      type: integer

			everyBookHasPages:
			  is: Rule
			  type: derivative
			  says: Each book has one hundred pages.
			  match:
			    - kind: { name: Book, as: $book }
			  derive:
			    - node: $book
			      field: pages
			      set to:
			        value: 100
		`

		const requiredFieldThatADerivativeSetsAndAFieldWithADefaultFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
		`

		It("accepts a required field that a derivative sets and a field with a default", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, requiredFieldThatADerivativeSetsAndAFieldWithADefaultDefs),
				rules.File("docs/examples/busy-week.of.yaml", requiredFieldThatADerivativeSetsAndAFieldWithADefaultFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.Pass())
		})
	})
})
