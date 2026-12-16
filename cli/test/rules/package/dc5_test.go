// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule DC5 in language/reference/package.md.
// Each It() runs of-lang on the YAML in the constant just above it.
var _ = Describe("package", func() {

	Describe(rules.Rule("DC5"), func() {
		const docThatNothingNamesDefs = `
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

		const docThatNothingNamesFines = `
			# Fines

			A late book costs a fine.
		`

		const docThatNothingNamesHours = `
			# Hours <!-- breaks DC5 -->
		`

		const docThatNothingNamesLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("rejects a doc that nothing names", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docThatNothingNamesDefs),
				rules.File("docs/fines.md", docThatNothingNamesFines),
				rules.File("docs/hours.md", docThatNothingNamesHours),
				rules.File("docs/lending.md", docThatNothingNamesLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC5",
				"DC5: no Doc names this file, and no other doc refers to it",
			))
		})

		//
		// ---
		//

		const docThatOnlyADocRefersToDefs = `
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

		const docThatOnlyADocRefersToFines = `
			# Fines

			A late book costs a fine.
		`

		const docThatOnlyADocRefersToLending = `
			# Lending

			A loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).
		`

		It("accepts a doc that only a doc refers to", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docThatOnlyADocRefersToDefs),
				rules.File("docs/fines.md", docThatOnlyADocRefersToFines),
				rules.File("docs/lending.md", docThatOnlyADocRefersToLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const docThatOnlyTheReadmeRefersToReadmeMd = `
			# The library

			Read [the fines](docs/fines.md).
		`

		const docThatOnlyTheReadmeRefersToFines = `
			# Fines

			A late book costs a fine.
		`

		It("accepts a doc that only the README refers to", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("README.md", docThatOnlyTheReadmeRefersToReadmeMd),
				rules.File("docs/fines.md", docThatOnlyTheReadmeRefersToFines),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
