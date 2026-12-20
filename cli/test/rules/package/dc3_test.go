// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC3 in language/reference/package.md.
// Each It() runs of-lang on the files in the constants just above it.
// In those files, a "breaks DC3" comment marks each line that the tool must
// report. The first line of a doc with front matter is "---", so a comment
// "breaks DC3 on the first line" marks that line.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC3"), func() {
		const frontMatterDefs = `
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

		const frontMatterLending = `
			---
			doc: LendingRules  # breaks DC3 on the first line
			---
			## Lending Rules

			A loan lends [a book](library.of.yaml#Book).
		`

		It("rejects front matter", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, frontMatterDefs),
				rules.File("defs/lending.of.md", frontMatterLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC3",
				"DC3: a doc has no front matter: its sections have names",
			))
		})

		//
		// ---
		//

		const noFrontMatterLending = `
			## Lending Rules

			A loan lends [a book](library.of.yaml#Book).
		`

		It("accepts a doc with no front matter", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, frontMatterDefs),
				rules.File("defs/lending.of.md", noFrontMatterLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
