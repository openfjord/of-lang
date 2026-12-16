// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC5 in language/reference/package.md.
// Each It() runs of-lang on the files in the constants just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC5"), func() {
		const docThatNothingNamesDefs = `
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

		const docThatNothingNamesFines = `
			# Fines

			A late book costs a fine.
		`

		const docThatNothingNamesHours = `
			# Hours <!-- breaks DC5 -->
		`

		const docThatNothingNamesLending = `
			---
			doc: LendingRules
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book). See [the fines](fines.of.md).
		`

		It("rejects a doc with no name that no other doc refers to", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docThatNothingNamesDefs),
				rules.File("defs/fines.of.md", docThatNothingNamesFines),
				rules.File("defs/hours.of.md", docThatNothingNamesHours),
				rules.File("defs/lending.of.md", docThatNothingNamesLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC5",
				"DC5: this doc has no name, and no other doc refers to it",
			))
		})

		//
		// ---
		//

		const docThatOnlyADocRefersToDefs = `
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

		const docThatOnlyADocRefersToFines = `
			# Fines

			A late book costs a fine.
		`

		const docThatOnlyADocRefersToLending = `
			---
			doc: LendingRules
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book). See [the fines](fines.of.md).
		`

		It("accepts a doc that only a doc refers to", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docThatOnlyADocRefersToDefs),
				rules.File("defs/fines.of.md", docThatOnlyADocRefersToFines),
				rules.File("defs/lending.of.md", docThatOnlyADocRefersToLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const docThatOnlyTheReadmeRefersToReadmeMd = `
			# The library

			Read [the fines](defs/fines.of.md).
		`

		const docThatOnlyTheReadmeRefersToFines = `
			# Fines

			A late book costs a fine.
		`

		It("accepts a doc that only the README refers to", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("README.md", docThatOnlyTheReadmeRefersToReadmeMd),
				rules.File("defs/fines.of.md", docThatOnlyTheReadmeRefersToFines),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
