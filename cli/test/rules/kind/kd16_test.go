// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD16 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD16" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD16"), func() {
		const countOfZero = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.
			  links:
			    lentBook: at least 0  # breaks KD16

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
		`

		It("rejects count of zero", func(ctx SpecContext) {
			library := rules.Defs(countOfZero)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD16",
				"KD16: the count of lentBook is \"at least 0\"; a count is exactly N, at least N, at most N or none, where N is 1 or more",
			))
		})

		//
		// ---
		//

		const countThatIsAWord = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.
			  links:
			    lentBook: one  # breaks KD16

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
		`

		It("rejects count that is a word", func(ctx SpecContext) {
			library := rules.Defs(countThatIsAWord)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD16",
				"KD16: the count of lentBook is \"one\"; a count is exactly N, at least N, at most N or none, where N is 1 or more",
			))
		})

		//
		// ---
		//

		const countsOfEachFormDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.
			  links:
			    hasBorrowed: none

			Loan:
			  is: Kind
			  definition: One book lent to one member.
			  links:
			    lentBook: at least 1
			    borrowedBy: at most 1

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

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.
		`

		const countsOfEachFormFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book

			member/ana:
			  is: Fact
			  kind: Member

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: book/dune
			    borrowedBy: member/ana
		`

		It("accepts counts of each form", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, countsOfEachFormDefs),
				rules.File("docs/examples/busy-week.of.yaml", countsOfEachFormFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
