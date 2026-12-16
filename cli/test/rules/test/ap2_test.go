// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AP2 in language/reference/test.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AP2" comment marks each line that the
// tool must report.
var _ = Describe("test", func() {

	Describe(rules.Rule("AP2"), func() {

		const coverOfANameThatIsNotImportedDefs = `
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

		const coverOfANameThatIsNotImportedLending = `
			---
			doc: Lending
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book).
		`

		const coverOfANameThatIsNotImportedTests = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]
			  - from: file:../../defs/lending.of.md
			    use: [Lending]

			aLoanEndsOnTime:
			  is: AcceptanceTest
			  says: A member who returns a book on time pays nothing.
			  covers: [Book, Lending, Member]  # breaks AP2
			  given:
			    - a member who borrowed a book
			  when: the member returns the book on time
			  then:
			    - the member pays no fine
		`

		It("rejects a cover of a name that the file does not import", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, coverOfANameThatIsNotImportedDefs),
				rules.File("defs/lending.of.md", coverOfANameThatIsNotImportedLending),
				rules.File("tests/acceptance/lending.of.yaml", coverOfANameThatIsNotImportedTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("AP2",
				"AP2: Member is not imported by this file",
			))
		})

		//
		// ---
		//

		const emptyCoversDefs = `
			import:
			  - from: file:lending.of.md
			    use: [Lending]

			Book:
			  is: Kind
			  definition: A title the library holds.
			  docs: [Lending]

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const emptyCoversLending = `
			---
			doc: Lending
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book).
		`

		const emptyCoversTests = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: []

			aLoanEndsOnTime:
			  is: AcceptanceTest
			  says: A member who returns a book on time pays nothing.
			  covers: []  # breaks AP2
			  given:
			    - a member who borrowed a book
			  when: the member returns the book on time
			  then:
			    - the member pays no fine
		`

		It("rejects an empty covers", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, emptyCoversDefs),
				rules.File("defs/lending.of.md", emptyCoversLending),
				rules.File("tests/acceptance/lending.of.yaml", emptyCoversTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("AP2",
				"AP2: covers is a list of one or more names",
			))
		})
	})
})
