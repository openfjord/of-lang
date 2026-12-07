// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// FL5 of language/reference/files.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL5"), func() {
		const inverseNameImport = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			borrowedBy:  # breaks FL5
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  inverse: import
			  definition: The member who took the book home.
		`

		It("rejects an inverse name import", func(ctx SpecContext) {
			library := rules.Defs(inverseNameImport)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL5",
				"FL5: import cannot name a statement",
			))
		})

		//
		// ---
		//

		const fileWithAnImportBlockDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
		`

		const fileWithAnImportBlockShelf = `
			import:
			  - from: file:library.of.yaml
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

		It("accepts a file with an import block", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fileWithAnImportBlockDefs),
				rules.File("defs/shelf.of.yaml", fileWithAnImportBlockShelf),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
