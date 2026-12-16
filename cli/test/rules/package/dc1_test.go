// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC1 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC1"), func() {
		const linkWithAPathFromTheTopOfThePackageDefs = `
			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md

			Fines:
			  is: Doc
			  path: file:../docs/fines.md

			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules, Fines]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const linkWithAPathFromTheTopOfThePackageFines = `
			# Fines

			A late book costs a fine.
		`

		const linkWithAPathFromTheTopOfThePackageLending = `
			# Lending

			See [the fines](docs/fines.md). <!-- breaks DC1 -->
		`

		It("rejects a link with a path from the top of the package", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkWithAPathFromTheTopOfThePackageDefs),
				rules.File("docs/fines.md", linkWithAPathFromTheTopOfThePackageFines),
				rules.File("docs/lending.md", linkWithAPathFromTheTopOfThePackageLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC1",
				"DC2: docs/fines.md does not exist",
			))
		})

		//
		// ---
		//

		const linksWithPathsRelativeToTheDocDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LendingRules]

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const linksWithPathsRelativeToTheDocFines = `
			# Fines

			A late book costs a fine.
		`

		const linksWithPathsRelativeToTheDocLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("accepts links with paths relative to the doc", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linksWithPathsRelativeToTheDocDefs),
				rules.File("docs/fines.md", linksWithPathsRelativeToTheDocFines),
				rules.File("docs/lending.md", linksWithPathsRelativeToTheDocLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
