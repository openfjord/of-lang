// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule PK8 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks PK8" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("PK8"), func() {
		const kindWithAuthorsOfItsOwn = `
			Member:
			  is: Kind
			  definition: A person with a library card.
			  authors: [Ben Okafor]  # breaks PK8
		`

		It("rejects a kind with authors of its own", func(ctx SpecContext) {
			library := rules.Defs(kindWithAuthorsOfItsOwn)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("PK8",
				"FL2: authors is not allowed here; allowed: [is definition extends oneOf noFactsOfItsOwn examples notExamples fields links id tags docs]",
			))
		})

		//
		// ---
		//

		const authorsInTheManifestOnlyDefs = `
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

		const authorsInTheManifestOnlyFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune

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

		const authorsInTheManifestOnlyTests = `
			anaBorrowsDune:
			  is: Test
			  says: Ana borrows Dune, so she has borrowed it.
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
			    derived:
			      - { link: hasBorrowed, from: member/ana, to: book/dune }

			anaBorrowsNothing:
			  is: Test
			  says: Ana has no loan, so she has borrowed nothing. The facts of the other test do not count here.
			  facts:
			    - name: member/ana
			      kind: Member
			    - name: book/dune
			      kind: Book
			      fields: { title: Dune }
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
			          - link: hasBorrowed
			            from: $member
			            to:   book/dune
			        are:
			          - $member: member/ana
		`

		It("accepts authors in the manifest only", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, authorsInTheManifestOnlyDefs),
				rules.File("docs/examples/busy-week.of.yaml", authorsInTheManifestOnlyFacts),
				rules.File("tests/loans.of.yaml", authorsInTheManifestOnlyTests),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
