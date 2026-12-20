// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC7 in language/reference/package.md.
// Each It() runs of-lang on the files in the constants just above it.
// A Markdown link with an id that is not made as GitHub makes it names no
// heading, so the tool reports it under DC8.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC7"), func() {
		const libraryDefs = `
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

		const idsAsGitHubMakesThemLending = `
			## Lending Rules

			## Late returns ##

			## The member's card

			## *Fines* and [fees](fees.of.md)

			` + "```" + `markdown
			## Not a heading
			` + "```" + `

			Reading rooms
			=============
		`

		const idsAsGitHubMakesThemFees = `
			# Fees
		`

		const idsAsGitHubMakesThemReadme = `
			# The library

			Read about [late returns](defs/lending.of.md#late-returns),
			[the card](defs/lending.of.md#the-members-card),
			[fines](defs/lending.of.md#fines-and-fees),
			[rooms](defs/lending.of.md#reading-rooms),
			[the desk](#the-renew_loan-desk) and [the notes](#notes), [more notes](#notes-1)
			and [the last notes](#notes-2).

			## The ` + "`renew_loan`" + ` desk

			## Notes

			### Notes

			Notes
			-----
		`

		It("accepts the ids that GitHub makes for headings", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, libraryDefs),
				rules.File("defs/lending.of.md", idsAsGitHubMakesThemLending),
				rules.File("defs/fees.of.md", idsAsGitHubMakesThemFees),
				rules.File("README.md", idsAsGitHubMakesThemReadme),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const idsNotAsGitHubMakesThemLending = `
			## Lending Rules

			## Late returns

			## The member's card

			` + "```" + `markdown
			## Not a heading
			` + "```" + `
		`

		const idsNotAsGitHubMakesThemReadme = `
			# The library

			Read about [late returns](defs/lending.of.md#Late-returns). <!-- breaks DC8 -->
			Read about [late returns](defs/lending.of.md#late_returns). <!-- breaks DC8 -->
			Read about [the card](defs/lending.of.md#the-member's-card). <!-- breaks DC8 -->
			Read about [code](defs/lending.of.md#not-a-heading). <!-- breaks DC8 -->
			Read about [the notes](#notes-1). <!-- breaks DC8 -->

			## Notes
		`

		It("rejects ids that GitHub does not make for headings", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, libraryDefs),
				rules.File("defs/lending.of.md", idsNotAsGitHubMakesThemLending),
				rules.File("README.md", idsNotAsGitHubMakesThemReadme),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC8",
				"DC8: defs/lending.of.md has no heading with the id Late-returns",
				"DC8: defs/lending.of.md has no heading with the id late_returns",
				"DC8: defs/lending.of.md has no heading with the id the-member's-card",
				"DC8: defs/lending.of.md has no heading with the id not-a-heading",
				"DC8: this doc has no heading with the id notes-1",
			))
		})
	})
})
