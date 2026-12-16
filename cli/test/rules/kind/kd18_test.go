// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD18 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD18" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD18"), func() {
		const listedKindWithAWiderCountThanItsUnion = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.
			  links:
			    reservesBook: at most 5  # breaks KD18

			PartnerLibrary:
			  is: Kind
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]
			  links:
			    reservesBook: at most 3

			reservesBook:
			  is: Link
			  from: Reader
			  to: Book
			  reads: "{from} reserves {to}"
			  definition: The reader asks the desk to keep the book for them.
		`

		It("rejects a listed kind with a wider count than its union", func(ctx SpecContext) {
			library := rules.Defs(listedKindWithAWiderCountThanItsUnion)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD18",
				"KD18: Member has at most 5 of reservesBook, but Reader has at most 3; a narrower kind only makes a count stricter",
			))
		})

		//
		// ---
		//

		const narrowerKindWithAWiderCount = `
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

			ShortLoan:
			  is: Kind
			  extends: Loan
			  definition: A loan of one day.
			  links:
			    lentBook: at most 2  # breaks KD18
		`

		It("rejects a narrower kind with a wider count", func(ctx SpecContext) {
			library := rules.Defs(narrowerKindWithAWiderCount)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD18",
				"KD18: ShortLoan has at most 2 of lentBook, but Loan has exactly 1; a narrower kind only makes a count stricter",
			))
		})

		//
		// ---
		//

		const narrowerKindWithAStricterCountDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.
			  links:
			    reservesBook: at most 2

			PartnerLibrary:
			  is: Kind
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]
			  links:
			    reservesBook: at most 3

			reservesBook:
			  is: Link
			  from: Reader
			  to: Book
			  reads: "{from} reserves {to}"
			  definition: The reader asks the desk to keep the book for them.
		`

		const narrowerKindWithAStricterCountFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member]

			member/ana:
			  is: Fact
			  kind: Member
		`

		It("accepts a narrower kind with a stricter count", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, narrowerKindWithAStricterCountDefs),
				rules.File("docs/examples/busy-week.of.yaml", narrowerKindWithAStricterCountFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
