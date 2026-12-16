// SPDX-License-Identifier: Apache-2.0

package fact

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FC5 in language/reference/fact.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FC5" comment marks each line that the
// tool must report.
var _ = Describe("fact", func() {

	Describe(rules.Rule("FC5"), func() {
		const linkToAFactOfAnotherKindDefs = `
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

		const linkToAFactOfAnotherKindFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune

			member/ana:  # breaks FC5
			  is: Fact
			  kind: Member

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: member/ana
			    borrowedBy: member/ana
		`

		It("rejects a link to a fact of another kind", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkToAFactOfAnotherKindDefs),
				rules.File("docs/examples/busy-week.of.yaml", linkToAFactOfAnotherKindFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.BreakRule("FC5",
				"FC5: lentBook links loan/1 to member/ana, but member/ana is not a Book",
			))
		})

		//
		// ---
		//

		const linkToAFactOfAnotherTestDefs = `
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
		`

		const linkToAFactOfAnotherTestTests = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy, hasBorrowed]

			anaBorrowsNothing:
			  is: Test
			  says: Ana has no loan, so she has borrowed nothing. The facts of the other test do not count here.
			  facts:
			    - name: member/ana
			      kind: Member
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: loan/2
			      kind: Loan
			      links:
			        lentBook: book/dune
			        borrowedBy: member/ben  # breaks FC5
			  expect:
			    notDerived:
			      - { link: hasBorrowed, from: member/ana, to: book/dune }

			whoHasBorrowedDune:
			  is: Test
			  says: Ana borrows Dune, so only Ana has borrowed Dune.
			  facts:
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
			    - name: member/ana
			      kind: Member
			    - name: loan/1
			      kind: Loan
			      links:
			        lentBook: book/dune
			        borrowedBy: member/ana
			  expect:
			    matches:
			      - match:
			          - kind: { name: Member, as: $member }
			        are:
			          - $member: member/ana
		`

		It("rejects a link to a fact of another test", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkToAFactOfAnotherTestDefs),
				rules.File("tests/loans.of.yaml", linkToAFactOfAnotherTestTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("FC5",
				"FC5: member/ben is not a fact of anaBorrowsNothing",
			))
		})

		//
		// ---
		//

		const linkToAFactThatIsNotInTheFileDefs = `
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

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.
		`

		const linkToAFactThatIsNotInTheFileFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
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
			    borrowedBy: member/ben  # breaks FC5
		`

		It("rejects a link to a fact that is not in the file", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkToAFactThatIsNotInTheFileDefs),
				rules.File("docs/examples/busy-week.of.yaml", linkToAFactThatIsNotInTheFileFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FC5",
				"FC5: member/ben is not a fact in this file",
			))
		})

		//
		// ---
		//

		const linksToFactsInTheFileAsAListAndByAnInverseNameDefs = `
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
			  inverse: lentIn
			  definition: The book that the loan lends out.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.
		`

		const linksToFactsInTheFileAsAListAndByAnInverseNameFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentIn, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
			  links:
			    lentIn: [loan/1]

			member/ana:
			  is: Fact
			  kind: Member

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    borrowedBy: member/ana
		`

		It("accepts links to facts in the file as a list and by an inverse name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linksToFactsInTheFileAsAListAndByAnInverseNameDefs),
				rules.File("docs/examples/busy-week.of.yaml", linksToFactsInTheFileAsAListAndByAnInverseNameFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.Pass())
		})
	})
})
