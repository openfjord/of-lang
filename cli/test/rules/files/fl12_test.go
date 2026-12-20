// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL12 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FL12" comment marks each line that the
// tool must report.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL12"), func() {
		const importOfANameThatTheFileDefinesDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
		`

		const importOfANameThatTheFileDefinesShelf = `
			import:
			  - from: file:library.of.yaml
			    use: [{ name: Book, as: Shelf }]  # breaks FL12

			Shelf:
			  is: Kind
			  definition: A shelf.
		`

		It("rejects an import of a name that the file defines", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, importOfANameThatTheFileDefinesDefs),
				rules.File("defs/shelf.of.yaml", importOfANameThatTheFileDefinesShelf),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL12",
				"FL12: Shelf is already a name in this file; rename one with as:",
			))
		})

		//
		// ---
		//

		const importRenamedToANameThatTheFileImportsDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.
		`

		const importRenamedToANameThatTheFileImportsFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, { name: Member, as: Book }]  # breaks FL12

			book/dune:
			  is: Fact
			  kind: Book
		`

		It("rejects an import renamed to a name that the file imports", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, importRenamedToANameThatTheFileImportsDefs),
				rules.File("docs/examples/busy-week.of.yaml", importRenamedToANameThatTheFileImportsFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL12",
				"FL12: Book is already a name in this file; rename one with as:",
			))
		})

		//
		// ---
		//

		const importRenamedWithAsDefs = `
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

		const importRenamedWithAsFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [{ name: Book, as: Title }, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Title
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

		It("accepts an import renamed with as", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, importRenamedWithAsDefs),
				rules.File("docs/examples/busy-week.of.yaml", importRenamedWithAsFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
		//
		// ---
		//

		const importOfASectionWithTheNameOfAKindDefs = `
			import:
			  - from: file:lending.of.md
			    use: [LendingRules, Book]  # breaks FL12

			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const importOfASectionWithTheNameOfAKindLending = `
			## Lending Rules

			## Book

			A member borrows a book for three weeks.
		`

		It("rejects an import of a section with the name of a definition of the file", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, importOfASectionWithTheNameOfAKindDefs),
				rules.File("defs/lending.of.md", importOfASectionWithTheNameOfAKindLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL12",
				"FL12: Book is already a name in this file; rename one with as:",
			))
		})
	})
})
