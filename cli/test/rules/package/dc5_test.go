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

		const lendingDoc = `
			## Lending Rules

			A loan lends [a book](library.of.yaml#Book). See [the fines](fines.of.md).
		`

		const finesDoc = `
			# Fines

			A late book costs a fine.
		`

		const docThatNothingConnectsHours = `
			# Hours <!-- breaks DC5 -->

			The library opens at nine.
		`

		It("rejects a doc that nothing connects", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, libraryDefs),
				rules.File("defs/fines.of.md", finesDoc),
				rules.File("defs/hours.of.md", docThatNothingConnectsHours),
				rules.File("defs/lending.of.md", lendingDoc),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC5",
				"DC5: this doc connects to nothing: no kind, action or acceptance test lists one of its names, and no other doc refers to it",
			))
		})

		//
		// ---
		//

		const docWithNoHeadingHours = `
			The library opens at nine. <!-- breaks DC5 -->
		`

		It("rejects a doc with no heading that nothing connects", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, libraryDefs),
				rules.File("defs/fines.of.md", finesDoc),
				rules.File("defs/hours.of.md", docWithNoHeadingHours),
				rules.File("defs/lending.of.md", lendingDoc),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("DC5",
				"DC5: this doc connects to nothing: no kind, action or acceptance test lists one of its names, and no other doc refers to it",
			))
		})

		//
		// ---
		//

		const docThatAKindListsBySectionDefs = `
			import:
			  - from: file:lending.of.md
			    use: [LateReturns]

			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [LateReturns]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const docThatAKindListsBySectionLending = `
			## Lending Rules

			## Late Returns

			A member who returns a book late pays a fine.
		`

		It("accepts a doc that a kind connects through the name of one of its sections", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docThatAKindListsBySectionDefs),
				rules.File("defs/lending.of.md", docThatAKindListsBySectionLending),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const docCoveredByAnAcceptanceTestDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const docCoveredByAnAcceptanceTestLending = `
			## Lending Rules

			A member can borrow a book for three weeks.
		`

		const docCoveredByAnAcceptanceTestTests = `
			import:
			  - from: file:../../defs/lending.of.md
			    use: [{ name: LendingRules, as: Rules }]

			aLoanEndsOnTime:
			  is: AcceptanceTest
			  says: A member who returns a book on time pays nothing.
			  covers: [Rules]
			  given:
			    - a member who borrowed a book
			  when: the member returns the book on time
			  then:
			    - the member pays no fine
		`

		It("accepts a doc that only an acceptance test covers, through the name that its file imports", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, docCoveredByAnAcceptanceTestDefs),
				rules.File("defs/lending.of.md", docCoveredByAnAcceptanceTestLending),
				rules.File("tests/acceptance/lending.of.yaml", docCoveredByAnAcceptanceTestTests),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		It("accepts a doc that only a doc refers to", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, libraryDefs),
				rules.File("defs/fines.of.md", finesDoc),
				rules.File("defs/lending.of.md", lendingDoc),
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

		It("accepts a doc that only the README refers to", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("README.md", docThatOnlyTheReadmeRefersToReadmeMd),
				rules.File("defs/fines.of.md", finesDoc),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
