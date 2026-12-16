// SPDX-License-Identifier: Apache-2.0

package link

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule LK3 in language/reference/link.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks LK3" comment marks each line that the
// tool must report.
var _ = Describe("link", func() {

	Describe(rules.Rule("LK3"), func() {
		const factThatLinksAThingOfAnotherKindDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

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
			  definition: The book that the loan lends out.

			borrowedBy:
			  is: Link
			  from: Loan
			  to: Member
			  reads: "{from} is borrowed by {to}"
			  definition: The member who took the book home.
		`

		const factThatLinksAThingOfAnotherKindFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune

			member/ana:  # breaks LK3
			  is: Fact
			  kind: Member

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: member/ana
			    borrowedBy: member/ana
		`

		It("rejects a fact that links a thing of another kind", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factThatLinksAThingOfAnotherKindDefs),
				rules.File("docs/examples/busy-week.of.yaml", factThatLinksAThingOfAnotherKindFacts),
			)
			result := rules.Run(ctx, library, "docs/examples/busy-week.of.yaml")
			Expect(result).To(rules.BreakRule("LK3",
				"FC5: lentBook links loan/1 to member/ana, but member/ana is not a Book",
			))
		})

		//
		// ---
		//

		const linkFromALink = `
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

			holdsBook:
			  is: Link
			  from: lentBook  # breaks LK3
			  to: Book
			  reads: "{from} holds {to}"
			  definition: A thing holds a book.
		`

		It("rejects a link from a link", func(ctx SpecContext) {
			library := rules.Defs(linkFromALink)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK3",
				"LK3: lentBook is a Link, not a kind or an actor",
			))
		})

		//
		// ---
		//

		const linkToANameThatNamesNothing = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			holdsBook:
			  is: Link
			  from: Member
			  to: Shelf  # breaks LK3
			  reads: "{from} holds {to}"
			  definition: A member holds a shelf.
		`

		It("rejects a link to a name that names nothing", func(ctx SpecContext) {
			library := rules.Defs(linkToANameThatNamesNothing)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK3",
				"FL9: Shelf is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const linkWithoutTo = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			holdsBook:
			  is: Link  # breaks LK3
			  from: Member
			  reads: "{from} holds {to}"
			  definition: A member holds a book.
		`

		It("rejects a link without to", func(ctx SpecContext) {
			library := rules.Defs(linkWithoutTo)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK3",
				"LK3: holdsBook needs to:",
			))
		})

		//
		// ---
		//

		const linkBetweenKindsThatTheFileDefinesAndImportsDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
		`

		const linkBetweenKindsThatTheFileDefinesAndImportsShelf = `
			import:
			  - from: file:library.of.yaml
			    use: [Book]

			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.

			holdsBook:
			  is: Link
			  from: Shelf
			  to: Book
			  reads: "{from} holds {to}"
			  definition: The book stands on the shelf.
		`

		It("accepts a link between kinds that the file defines and imports", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkBetweenKindsThatTheFileDefinesAndImportsDefs),
				rules.File("defs/shelf.of.yaml", linkBetweenKindsThatTheFileDefinesAndImportsShelf),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
