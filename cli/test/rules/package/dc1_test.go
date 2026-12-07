// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// DC1 of language/reference/package.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC1"), func() {
		const linkWithAPathFromTheTopOfThePackageDefs = `
			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md

			Fines:
			  is: Doc
			  path: file:../docs/fines.md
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

			LendingRules:
			  is: Doc
			  path: file:../docs/lending.md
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
