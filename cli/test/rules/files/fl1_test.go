// SPDX-License-Identifier: Apache-2.0

package files

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FL1 in language/reference/files.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FL1" comment marks each line that the
// tool must report.
var _ = Describe("files", func() {

	Describe(rules.Rule("FL1"), func() {
		const statementOfAnUnknownSort = `
			Shelf:  # breaks FL1
			  is: Thing
			  definition: A shelf.
		`

		It("rejects a statement of an unknown sort", func(ctx SpecContext) {
			library := rules.Defs(statementOfAnUnknownSort)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL1",
				"FL1: Shelf says is: Thing; a statement in defs/ is one of [Kind Link ValueType Rule Action Actor Doc]",
			))
		})

		//
		// ---
		//

		const topLevelKeyWithoutIs = `
			notes:  # breaks FL1
			  definition: Some notes.
		`

		It("rejects a top-level key without is", func(ctx SpecContext) {
			library := rules.Defs(topLevelKeyWithoutIs)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FL1",
				"FL1: notes does not say what it is: add an is: line",
			))
		})

		//
		// ---
		//

		const fileWithAnImportBlockAndStatementsDefs = `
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

		const fileWithAnImportBlockAndStatementsShelf = `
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

		It("accepts a file with an import block and statements", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fileWithAnImportBlockAndStatementsDefs),
				rules.File("defs/shelf.of.yaml", fileWithAnImportBlockAndStatementsShelf),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
