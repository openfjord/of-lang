// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// FL19 of language/reference/files.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL19"), func() {
		const twoFilesThatImportEachOtherDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			import:
			  - from: file:shelf.of.yaml
			    use: [Shelf]

			onShelf:
			  is: Link
			  from: Book
			  to: Shelf
			  reads: "{from} stands on {to}"
			  definition: The shelf where the book stands.
		`

		const twoFilesThatImportEachOtherShelf = `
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

		It("accepts two files that import each other", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, twoFilesThatImportEachOtherDefs),
				rules.File("defs/shelf.of.yaml", twoFilesThatImportEachOtherShelf),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
