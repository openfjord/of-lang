// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD20 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD20" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD20"), func() {
		const braceWithNoEnd = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  id: "book/{title"  # breaks KD20
			  fields:
			    title: { type: string }
		`

		It("rejects a brace with no end", func(ctx SpecContext) {
			library := rules.Defs(braceWithNoEnd)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD20",
				"KD20: id \"book/{title\" has a { with no } after it",
			))
		})

		//
		// ---
		//

		const idWithNoPart = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  id: "book"  # breaks KD20
			  fields:
			    title: { type: string }
		`

		It("rejects an id with no part", func(ctx SpecContext) {
			library := rules.Defs(idWithNoPart)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD20",
				"KD20: id \"book\" has no part in braces; an id names one field or link or more",
			))
		})

		//
		// ---
		//

		const partThatNamesNothing = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  id: "book/{name}"  # breaks KD20
			  fields:
			    title: { type: string }

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		It("rejects part that names nothing", func(ctx SpecContext) {
			library := rules.Defs(partThatNamesNothing)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD20",
				"KD20: the id of Book names name, which is not a field of Book and not a link that it counts as exactly 1",
			))
		})

		//
		// ---
		//

		const idOfAFieldAndALinkDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  id: "book/{title}"
			  fields:
			    title: { type: string }

			Member:
			  is: Kind
			  definition: A person with a library card.

			Loan:
			  is: Kind
			  definition: One book lent to one member.
			  id: "{lentBook}/loan"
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

		const idOfAFieldAndALinkFacts = `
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

		It("accepts an id of a field and a link", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, idOfAFieldAndALinkDefs),
				rules.File("docs/examples/busy-week.of.yaml", idOfAFieldAndALinkFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
