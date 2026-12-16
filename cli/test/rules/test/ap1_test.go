// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule AP1 in language/reference/test.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks AP1" comment marks each line that the
// tool must report.
var _ = Describe("test", func() {

	Describe(rules.Rule("AP1"), func() {

		const acceptanceTestWithoutWhenDefs = `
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

		const acceptanceTestWithoutWhenLending = `
			---
			doc: Lending
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book).
		`

		const acceptanceTestWithoutWhenTests = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]
			  - from: file:../../defs/lending.of.md
			    use: [Lending]

			aLoanEndsOnTime:
			  is: AcceptanceTest  # breaks AP1
			  says: A member who returns a book on time pays nothing.
			  covers: [Book, Lending]
			  given:
			    - a member who borrowed a book
			  then:
			    - the member pays no fine
		`

		It("rejects an acceptance test with no when", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, acceptanceTestWithoutWhenDefs),
				rules.File("defs/lending.of.md", acceptanceTestWithoutWhenLending),
				rules.File("tests/acceptance/lending.of.yaml", acceptanceTestWithoutWhenTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("AP1",
				"AP1: acceptance test aLoanEndsOnTime needs when:",
			))
		})

		//
		// ---
		//

		const acceptanceTestWithExpectDefs = `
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

		const acceptanceTestWithExpectLending = `
			---
			doc: Lending
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book).
		`

		const acceptanceTestWithExpectTests = `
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
			  when: the member returns the book on time
			  then:
			    - the member pays no fine
			  expect: {}  # breaks AP1
		`

		It("rejects an acceptance test with expect", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, acceptanceTestWithExpectDefs),
				rules.File("defs/lending.of.md", acceptanceTestWithExpectLending),
				rules.File("tests/acceptance/lending.of.yaml", acceptanceTestWithExpectTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("AP1",
				"AP1: expect is not allowed here; an acceptance test has is, says, covers, given, when and then",
			))
		})

		//
		// ---
		//

		const wholeAcceptanceTestDefs = `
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

		const wholeAcceptanceTestLending = `
			---
			doc: Lending
			---
			# Lending

			A loan lends [a book](library.of.yaml#Book).
		`

		const wholeAcceptanceTestTests = `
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
			  when: the member returns the book on time
			  then:
			    - the member pays no fine
		`

		It("accepts an acceptance test with all its keys", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, wholeAcceptanceTestDefs),
				rules.File("defs/lending.of.md", wholeAcceptanceTestLending),
				rules.File("tests/acceptance/lending.of.yaml", wholeAcceptanceTestTests),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
