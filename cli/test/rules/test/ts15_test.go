// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule TS15 in language/reference/test.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks TS15" comment marks each line that the
// tool must report.
var _ = Describe("test", func() {

	Describe(rules.Rule("TS15"), func() {
		const termOfAnUnknownFormTestsTermsOfYaml = `
			booksAreLent:
			  is: Test
			  says: A book can be lent.
			  expect:
			    derived:
			      - kind: Book  # breaks TS15
			        is like: Member
		`

		It("rejects a term of an unknown form", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File("tests/terms.of.yaml", termOfAnUnknownFormTestsTermsOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS15",
				"TS15: an expected item is a fact (link, from, to; node, becomes; node, field, set to) or a term (kind with is a, never is or can have; link with implies, chains or inverse of)",
			))
		})

		//
		// ---
		//

		const testWithNoFactsAndAFactUnderDerivedDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.
		`

		const testWithNoFactsAndAFactUnderDerivedTestsTermsOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [hasBorrowed]

			booksAreLent:
			  is: Test
			  says: A book can be lent.
			  expect:
			    derived:
			      - { link: hasBorrowed, from: member/ana, to: book/dune }  # breaks TS15
		`

		It("rejects a test with no facts and a fact under derived", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, testWithNoFactsAndAFactUnderDerivedDefs),
				rules.File("tests/terms.of.yaml", testWithNoFactsAndAFactUnderDerivedTestsTermsOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS15",
				"TS15: a test with no facts lists only terms",
			))
		})

		//
		// ---
		//

		const testWithNoFactsAndRejectedDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  inverse: lentIn
			  definition: The book that the loan lends out.
		`

		const testWithNoFactsAndRejectedTestsTermsOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, lentIn]

			booksAreLent:
			  is: Test
			  says: A book can be lent.
			  expect:
			    derived:
			      - kind: Book
			        can have: lentIn
			    rejected: []  # breaks TS15
		`

		It("rejects a test with no facts and rejected", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, testWithNoFactsAndRejectedDefs),
				rules.File("tests/terms.of.yaml", testWithNoFactsAndRejectedTestsTermsOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS15",
				"TS15: a test with no facts lists only terms, and no rejected",
			))
		})

		//
		// ---
		//

		const testWithOnlyTermsDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  inverse: lentIn
			  definition: The book that the loan lends out.
		`

		const testWithOnlyTermsFacts = `
			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: book/dune
			    borrowedBy: member/ana
		`

		const testWithOnlyTermsTestsTermsOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Book, lentBook, lentIn]

			booksAreLent:
			  is: Test
			  says: A book can be lent.
			  expect:
			    derived:
			      - kind: Book
			        can have: lentIn
			      - link: lentIn
			        inverse of: lentBook
		`

		It("accepts a test with only terms", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, testWithOnlyTermsDefs),
				rules.File("docs/examples/busy-week.of.yaml", testWithOnlyTermsFacts),
				rules.File("tests/terms.of.yaml", testWithOnlyTermsTestsTermsOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
