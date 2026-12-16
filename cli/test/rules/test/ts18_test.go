// SPDX-License-Identifier: Apache-2.0

package test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule TS18 in language/reference/test.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks TS18" comment marks each line that the
// tool must report.
var _ = Describe("test", func() {

	Describe(rules.Rule("TS18"), func() {
		const countInTheOtherDirectionDefs = `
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
			  definition: The book that the loan lends out.
		`

		const countInTheOtherDirectionTestsCountsOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Loan, Book, lentBook]

			aLoanOfNoBook:
			  is: Test
			  says: A loan lends no book.
			  facts:
			    - name: loan/1
			      kind: Loan
			  expect:
			    rejected:
			      - { kind: Book, link: lentBook }  # breaks TS18
		`

		It("rejects count in the other direction", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, countInTheOtherDirectionDefs),
				rules.File("tests/counts.of.yaml", countInTheOtherDirectionTestsCountsOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS18",
				"TS18: Book states no count for lentBook",
			))
		})

		//
		// ---
		//

		const countThatTheKindDoesNotStateDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			Loan:
			  is: Kind
			  definition: One book lent to one member.
			  links:
			    lentBook: exactly 1

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.
		`

		const countThatTheKindDoesNotStateTestsCountsOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Loan, borrowedBy]

			aLoanOfNoMember:
			  is: Test
			  says: A loan that no member borrows is rejected.
			  facts:
			    - name: loan/1
			      kind: Loan
			  expect:
			    rejected:
			      - { kind: Loan, link: borrowedBy }  # breaks TS18
		`

		It("rejects count that the kind does not state", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, countThatTheKindDoesNotStateDefs),
				rules.File("tests/counts.of.yaml", countThatTheKindDoesNotStateTestsCountsOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS18",
				"TS18: Loan states no count for borrowedBy",
			))
		})

		//
		// ---
		//

		const countWithAnotherKeyDefs = `
			Loan:
			  is: Kind
			  definition: One book lent to one member.

			renewsLoan:
			  is: Link
			  from: Loan
			  to: Loan
			  reads: "{from} renews {to}"
			  definition: The loan that this loan extends.
		`

		const countWithAnotherKeyTestsCountsOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Loan]

			aLoanOfNoBook:
			  is: Test
			  says: A loan lends no book.
			  facts:
			    - name: loan/1
			      kind: Loan
			  expect:
			    rejected:
			      - { kind: Loan, link: lentBook, count: 0 }  # breaks TS18
		`

		It("rejects count with another key", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, countWithAnotherKeyDefs),
				rules.File("tests/counts.of.yaml", countWithAnotherKeyTestsCountsOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS18",
				"TS18: a count under rejected has kind and link",
			))
		})

		//
		// ---
		//

		const countWithoutLinkDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.
			  links:
			    lentBook: exactly 1

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
		`

		const countWithoutLinkTestsCountsOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Loan]

			aLoanOfNoBook:
			  is: Test
			  says: A loan that lends no book is rejected, because each loan lends one book.
			  facts:
			    - name: loan/1
			      kind: Loan
			  expect:
			    rejected:
			      - { kind: Loan }  # breaks TS18
		`

		It("rejects count without link", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, countWithoutLinkDefs),
				rules.File("tests/counts.of.yaml", countWithoutLinkTestsCountsOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.BreakRule("TS18",
				"TS18: a count under rejected has kind and link",
			))
		})

		//
		// ---
		//

		const countWithKindAndLinkDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.
			  links:
			    lentBook: exactly 1

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
		`

		const countWithKindAndLinkTestsCountsOfYaml = `
			import:
			  - from: file:../defs/library.of.yaml
			    use: [Loan, lentBook]

			aLoanOfNoBook:
			  is: Test
			  says: A loan lends no book.
			  facts:
			    - name: loan/1
			      kind: Loan
			  expect:
			    rejected:
			      - { kind: Loan, link: lentBook }
		`

		It("accepts count with kind and link", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, countWithKindAndLinkDefs),
				rules.File("tests/counts.of.yaml", countWithKindAndLinkTestsCountsOfYaml),
			)
			result := rules.Test(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
