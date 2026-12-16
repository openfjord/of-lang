// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AP3 in language/reference/test.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AP3" comment marks each line that the
// tool must report.
var _ = Describe("test", func() {

	Describe(rules.Rule("AP3"), func() {

		const whenWithTwoEventsDefs = `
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

		const whenWithTwoEventsLending = `
			---
			doc: Lending
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book).
		`

		const whenWithTwoEventsTests = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]
			  - from: file:../../defs/lending.of.md
			    use: [Lending]

			aLoanEndsOnTime:
			  is: AcceptanceTest
			  says: A member who returns a book on time pays nothing.
			  covers: [Book, Lending]
			  given:
			    - a member who borrowed a book
			  when:  # breaks AP3
			    - the member returns the book
			    - the day ends
			  then:
			    - the member pays no fine
		`

		It("rejects a when that is a list", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, whenWithTwoEventsDefs),
				rules.File("defs/lending.of.md", whenWithTwoEventsLending),
				rules.File("tests/acceptance/lending.of.yaml", whenWithTwoEventsTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("AP3",
				"AP3: when is one sentence",
			))
		})

		//
		// ---
		//

		const givenThatIsNotAListDefs = `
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

		const givenThatIsNotAListLending = `
			---
			doc: Lending
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book).
		`

		const givenThatIsNotAListTests = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]
			  - from: file:../../defs/lending.of.md
			    use: [Lending]

			aLoanEndsOnTime:
			  is: AcceptanceTest
			  says: A member who returns a book on time pays nothing.
			  covers: [Book, Lending]
			  given: a member who borrowed a book  # breaks AP3
			  when: the member returns the book on time
			  then:
			    - the member pays no fine
		`

		It("rejects a given that is not a list", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, givenThatIsNotAListDefs),
				rules.File("defs/lending.of.md", givenThatIsNotAListLending),
				rules.File("tests/acceptance/lending.of.yaml", givenThatIsNotAListTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("AP3",
				"AP3: given is a list of one or more sentences",
			))
		})
	})
})
