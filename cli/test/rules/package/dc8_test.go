// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC8 in language/reference/package.md.
// Each It() runs of-lang on the files in the constants just above it.
// A "# breaks DC8" comment in YAML, or "<!-- breaks DC8 -->" in Markdown,
// marks each line that the tool must report.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC8"), func() {
		const lendingDoc = `
			## Lending Rules

			## Loan periods

			A member keeps a book for three weeks.

			## Late returns

			A member who returns a book late pays a fine.
		`

		const linksToSectionsDefs = `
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

		const linksToSectionsFines = `
			# Fines

			A fine is for a [late return](lending.of.md#late-returns).

			## Paying

			See [how long a loan is](lending.of.md#loan-periods), and [paying](#paying).
		`

		const linksToSectionsReadme = `
			# The library

			Read [the fines](defs/fines.of.md#paying).
		`

		It("accepts Markdown links to sections of a doc", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linksToSectionsDefs),
				rules.File("defs/lending.of.md", lendingDoc),
				rules.File("defs/fines.of.md", linksToSectionsFines),
				rules.File("README.md", linksToSectionsReadme),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const brokenLinksToSectionsFines = `
			# Fines

			A fine is for a [late return](lending.of.md#late-fees). <!-- breaks DC8 -->

			## Paying

			See [paying](#payment). <!-- breaks DC8 -->
		`

		const brokenLinksToSectionsReadme = `
			# The library

			Read [the fines](defs/fines.of.md#fines-1). <!-- breaks DC8 -->
		`

		It("rejects a Markdown link to a heading that the doc does not have", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linksToSectionsDefs),
				rules.File("defs/lending.of.md", lendingDoc),
				rules.File("defs/fines.of.md", brokenLinksToSectionsFines),
				rules.File("README.md", brokenLinksToSectionsReadme),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC8",
				"DC8: defs/fines.of.md has no heading with the id fines-1",
				"DC8: lending.of.md has no heading with the id late-fees",
				"DC8: this doc has no heading with the id payment",
			))
		})

		//
		// ---
		//

		const linkInCodeFines = `
			# Fines

			A doc links to a section as in this example:

			` + "```" + `markdown
			See [paying](#paying-a-fine).
			` + "```" + `
		`

		const linkInCodeReadme = `
			# The library

			Read [the fines](defs/fines.of.md).
		`

		It("accepts a link in fenced code, which is not a link", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linksToSectionsDefs),
				rules.File("defs/lending.of.md", lendingDoc),
				rules.File("defs/fines.of.md", linkInCodeFines),
				rules.File("README.md", linkInCodeReadme),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
