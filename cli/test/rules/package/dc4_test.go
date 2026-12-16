// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC4 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks DC4" comment marks each line that the
// tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC4"), func() {
		const twoDocsWithOneFileDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules, LendingAgain]

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md

			LendingAgain:
			  is: Doc  # breaks DC4
			  path: file:../docs/lending.md

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const twoDocsWithOneFileFines = `
			# Fines

			A late book costs a fine.
		`

		const twoDocsWithOneFileLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("rejects two docs with one file", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, twoDocsWithOneFileDefs),
				rules.File("docs/fines.md", twoDocsWithOneFileFines),
				rules.File("docs/lending.md", twoDocsWithOneFileLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC4",
				"DC4: LendingRules and LendingAgain name the same file",
			))
		})

		//
		// ---
		//

		const twoDocsWithTwoFilesDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules, Fines]

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md

			Fines:
			  is: Doc
			  path: file:../docs/fines.md

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const twoDocsWithTwoFilesFines = `
			# Fines

			A late book costs a fine.
		`

		const twoDocsWithTwoFilesLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("accepts two docs with two files", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, twoDocsWithTwoFilesDefs),
				rules.File("docs/fines.md", twoDocsWithTwoFilesFines),
				rules.File("docs/lending.md", twoDocsWithTwoFilesLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
