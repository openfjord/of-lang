// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL14 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FL14" comment marks each line that the
// tool must report.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL14"), func() {
		const importOfAFieldDefs = `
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

		const importOfAFieldFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [title, Book, Member, Loan, lentBook, borrowedBy]  # breaks FL14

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

		It("rejects an import of a field", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, importOfAFieldDefs),
				rules.File("docs/examples/busy-week.of.yaml", importOfAFieldFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL14",
				"FL10: title is not defined in file:../../defs/library.of.yaml",
			))
		})

		//
		// ---
		//

		const fieldsThatAFileUsesWithoutAnImportDefs = `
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

		const fieldsThatAFileUsesWithoutAnImportFacts = `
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

		const fieldsThatAFileUsesWithoutAnImportTests = `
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

		It("accepts fields that a file uses without an import", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fieldsThatAFileUsesWithoutAnImportDefs),
				rules.File("docs/examples/busy-week.of.yaml", fieldsThatAFileUsesWithoutAnImportFacts),
				rules.File("tests/loans.of.yaml", fieldsThatAFileUsesWithoutAnImportTests),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
