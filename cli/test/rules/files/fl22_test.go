// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL22 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FL22" comment marks each line that the
// tool must report.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL22"), func() {
		const twoFilesInACircleBooks = `
			import:
			  - from: file:shelves.of.yaml  # breaks FL22
			    use: [Shelf]

			Book:
			  is: Kind
			  definition: A title the library holds.

			onShelf:
			  is: Link
			  from: Book
			  to: Shelf
			  reads: "{from} stands on {to}"
			  definition: The shelf where the book stands.
		`

		const twoFilesInACircleShelves = `
			import:
			  - from: file:books.of.yaml
			    use: [Book]

			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.

			holdsBook:
			  is: Link
			  from: Shelf
			  to: Book
			  reads: "{from} holds {to}"
			  definition: The book stands on the shelf.
		`

		It("rejects two files that import from each other", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("defs/books.of.yaml", twoFilesInACircleBooks),
				rules.File("defs/shelves.of.yaml", twoFilesInACircleShelves),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL22",
				"FL22: files import each other in a circle: defs/books.of.yaml → defs/shelves.of.yaml → defs/books.of.yaml",
			))
		})

		//
		// ---
		//

		const threeFilesInACircleBooks = `
			import:
			  - from: file:members.of.yaml  # breaks FL22
			    use: [Member]

			Book:
			  is: Kind
			  definition: A title the library holds.

			wantedBy:
			  is: Link
			  from: Book
			  to: Member
			  reads: "{from} is wanted by {to}"
			  definition: The member asked the library to keep the book.
		`

		const threeFilesInACircleMembers = `
			import:
			  - from: file:loans/loans.of.yaml
			    use: [Loan]

			Member:
			  is: Kind
			  definition: A person with a library card.

			hasLoan:
			  is: Link
			  from: Member
			  to: Loan
			  reads: "{from} has {to}"
			  definition: The member took a book home on the loan.
		`

		const threeFilesInACircleLoans = `
			import:
			  - from: file:../books.of.yaml
			    use: [Book]

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
		`

		It("rejects three files that import from each other in a circle", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("defs/books.of.yaml", threeFilesInACircleBooks),
				rules.File("defs/members.of.yaml", threeFilesInACircleMembers),
				rules.File("defs/loans/loans.of.yaml", threeFilesInACircleLoans),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL22",
				"FL22: files import each other in a circle: defs/books.of.yaml → defs/members.of.yaml → defs/loans/loans.of.yaml → defs/books.of.yaml",
			))
		})

		//
		// ---
		//

		const fileThatImportsFromItself = `
			import:
			  - from: file:library.of.yaml  # breaks FL22
			    use: [Book]

			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			wantedBy:
			  is: Link
			  from: Book
			  to: Member
			  reads: "{from} is wanted by {to}"
			  definition: The member asked the library to keep the book.
		`

		It("rejects a file that imports from itself", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fileThatImportsFromItself),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL22",
				"FL22: defs/library.of.yaml imports from itself",
			))
		})

		//
		// ---
		//

		const filesWithNoCircleNames = `
			Name:
			  is: ValueType
			  type: string
			  definition: The name of a thing, as people write it.
		`

		const filesWithNoCircleBooks = `
			import:
			  - from: file:names.of.yaml
			    use: [Name]

			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: Name }
		`

		const filesWithNoCircleShelves = `
			import:
			  - from: file:names.of.yaml
			    use: [Name]
			  - from: file:books.of.yaml
			    use: [Book]

			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.
			  fields:
			    label: { type: Name }

			holdsBook:
			  is: Link
			  from: Shelf
			  to: Book
			  reads: "{from} holds {to}"
			  definition: The book stands on the shelf.
		`

		It("accepts files that import from each other with no circle", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("defs/names.of.yaml", filesWithNoCircleNames),
				rules.File("defs/books.of.yaml", filesWithNoCircleBooks),
				rules.File("defs/shelves.of.yaml", filesWithNoCircleShelves),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
