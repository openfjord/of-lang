// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC1 in language/reference/package.md.
// Each It() runs of-lang on the files in the constants just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC1"), func() {
		const linkWithAPathFromTheTopOfThePackageDefs = `
			import:
			  - from: file:lending.of.md
			    use: [LendingRules]
			  - from: file:fines.of.md
			    use: [Fines]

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
			---
			doc: Fines
			---
			# Fines

			A late book costs a fine.
		`

		const linkWithAPathFromTheTopOfThePackageLending = `
			---
			doc: LendingRules
			---
			# Lending

			See [the fines](defs/fines.of.md). <!-- breaks DC1 -->
		`

		It("rejects a link with a path from the top of the package", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkWithAPathFromTheTopOfThePackageDefs),
				rules.File("defs/fines.of.md", linkWithAPathFromTheTopOfThePackageFines),
				rules.File("defs/lending.of.md", linkWithAPathFromTheTopOfThePackageLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC1",
				"DC2: defs/fines.of.md does not exist",
			))
		})

		//
		// ---
		//

		const linksWithPathsRelativeToTheDocDefs = `
			import:
			  - from: file:lending.of.md
			    use: [LendingRules]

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

		const linksWithPathsRelativeToTheDocFines = `
			# Fines

			A late book costs a fine.
		`

		const linksWithPathsRelativeToTheDocLending = `
			---
			doc: LendingRules
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book). See [the fines](fines.of.md).
		`

		It("accepts links with paths relative to the doc", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linksWithPathsRelativeToTheDocDefs),
				rules.File("defs/fines.of.md", linksWithPathsRelativeToTheDocFines),
				rules.File("defs/lending.of.md", linksWithPathsRelativeToTheDocLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
