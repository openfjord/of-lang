// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD15 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD15" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD15"), func() {
		const countOfALinkThatStartsAtAnotherKind = `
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
			    hasBorrowed: at most 1  # breaks KD15

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.
		`

		It("rejects count of a link that starts at another kind", func(ctx SpecContext) {
			library := rules.Defs(countOfALinkThatStartsAtAnotherKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD15",
				"KD15: Loan counts hasBorrowed, which starts at Member, and Loan is not a Member",
			))
		})

		//
		// ---
		//

		const countOfANameThatIsNotALink = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Loan:
			  is: Kind
			  definition: One book lent to one member.
			  links:
			    lentBook: exactly 1
			    Book: at most 1  # breaks KD15

			lentBook:
			  is: Link
			  from: Loan
			  to: Book
			  reads: "{from} is for {to}"
			  definition: The book that the loan lends out.
		`

		It("rejects count of a name that is not a link", func(ctx SpecContext) {
			library := rules.Defs(countOfANameThatIsNotALink)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD15",
				"KD15: Book is a Kind, not a Link",
			))
		})

		//
		// ---
		//

		const countOfAnInverseNameThatEndsAtAnotherKind = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.
			  links:
			    lentIn: at most 1  # breaks KD15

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

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.
		`

		It("rejects count of an inverse name that ends at another kind", func(ctx SpecContext) {
			library := rules.Defs(countOfAnInverseNameThatEndsAtAnotherKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD15",
				"KD15: Member counts lentIn, which ends at Book, and Member is not a Book",
			))
		})

		//
		// ---
		//

		const countOfALinkThatStartsAtABroaderKind = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			Loan:
			  is: Kind
			  definition: One book lent to one member.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.

			ShortLoan:
			  is: Kind
			  extends: Loan
			  definition: A loan of one day.
			  links:
			    borrowedBy: exactly 1
		`

		It("accepts count of a link that starts at a broader kind", func(ctx SpecContext) {
			library := rules.Defs(countOfALinkThatStartsAtABroaderKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})

		//
		// ---
		//

		const countsOfALinkAndOfAnInverseNameDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }
			  links:
			    lentIn: at most 1

			Member:
			  is: Kind
			  definition: A person with a library card.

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

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.
		`

		const countsOfALinkAndOfAnInverseNameFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune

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

		It("accepts counts of a link and of an inverse name", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, countsOfALinkAndOfAnInverseNameDefs),
				rules.File("docs/examples/busy-week.of.yaml", countsOfALinkAndOfAnInverseNameFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
