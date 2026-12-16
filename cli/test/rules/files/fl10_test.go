// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL10 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FL10" comment marks each line that the
// tool must report.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL10"), func() {
		const fileOutsideThePackageDefs = `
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

		const fileOutsideThePackageFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]
			  - from: file:../../../org/defs/org.of.yaml  # breaks FL10
			    use: [Team]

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
			    borrowedBy: member/ana
		`

		const fileOutsideThePackageOrgDefs = `
			Team:
			  is: Kind
			  definition: A team.
		`

		It("rejects a file outside the package", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fileOutsideThePackageDefs),
				rules.File("docs/examples/busy-week.of.yaml", fileOutsideThePackageFacts),
				rules.File("../org/defs/org.of.yaml", fileOutsideThePackageOrgDefs),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL10",
				"FL10: file:../../../org/defs/org.of.yaml is outside package @acme/library; import from another package with pkg:",
			))
		})

		//
		// ---
		//

		const fileThatDoesNotExistDefs = `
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

		const fileThatDoesNotExistFacts = `
			import:
			  - from: file:../../defs/books.of.yaml  # breaks FL10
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
			    borrowedBy: member/ana
		`

		It("rejects a file that does not exist", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fileThatDoesNotExistDefs),
				rules.File("docs/examples/busy-week.of.yaml", fileThatDoesNotExistFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL10",
				"FL10: file:../../defs/books.of.yaml does not exist",
			))
		})

		//
		// ---
		//

		const nameThatTheFileDoesNotDefineDefs = `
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

		const nameThatTheFileDoesNotDefineFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Shelf, Book, Member, Loan, lentBook, borrowedBy]  # breaks FL10

			book/dune:
			  is: Fact
			  kind: Book

			shelf/1:
			  is: Fact
			  kind: Shelf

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

		It("rejects a name that the file does not define", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, nameThatTheFileDoesNotDefineDefs),
				rules.File("docs/examples/busy-week.of.yaml", nameThatTheFileDoesNotDefineFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL10",
				"FL10: Shelf is not defined in file:../../defs/library.of.yaml",
			))
		})

		//
		// ---
		//

		const fileInAFolderAboveDefs = `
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

		const fileInAFolderAboveFacts = `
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

		const fileInAFolderAboveTests = `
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

		It("accepts a file in a folder above", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fileInAFolderAboveDefs),
				rules.File("docs/examples/busy-week.of.yaml", fileInAFolderAboveFacts),
				rules.File("tests/loans.of.yaml", fileInAFolderAboveTests),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
