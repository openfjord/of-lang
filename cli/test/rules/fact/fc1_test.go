// SPDX-License-Identifier: Apache-2.0

package fact

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FC1 in language/reference/fact.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FC1" comment marks each line that the
// tool must report.
var _ = Describe("fact", func() {

	Describe(rules.Rule("FC1"), func() {
		const factOfAKindThatTheFileDoesNotImportDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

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

		const factOfAKindThatTheFileDoesNotImportFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book

			member/ana:
			  is: Fact
			  kind: Member

			loan/1:  # breaks FC1
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: book/dune
			    borrowedBy: member/ana
		`

		It("rejects a fact of a kind that the file does not import", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factOfAKindThatTheFileDoesNotImportDefs),
				rules.File("docs/examples/busy-week.of.yaml", factOfAKindThatTheFileDoesNotImportFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FC1",
				"FL9: Loan is not defined in this file or imported",
			))
		})

		//
		// ---
		//

		const factOfALinkDefs = `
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

		const factOfALinkFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [lentBook]

			loan/1:  # breaks FC1
			  is: Fact
			  kind: lentBook
		`

		It("rejects a fact of a link", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factOfALinkDefs),
				rules.File("docs/examples/busy-week.of.yaml", factOfALinkFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FC1",
				"FC1: lentBook is a Link, not a Kind",
			))
		})

		//
		// ---
		//

		const factWithoutAKindDefs = `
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

		const factWithoutAKindFacts = `
			book/dune:  # breaks FC1
			  is: Fact
		`

		It("rejects a fact without a kind", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factWithoutAKindDefs),
				rules.File("docs/examples/busy-week.of.yaml", factWithoutAKindFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FC1",
				"FC1: fact book/dune needs kind:",
			))
		})

		//
		// ---
		//

		const factsOfImportedKindsDefs = `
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

		const factsOfImportedKindsFacts = `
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

		It("accepts facts of imported kinds", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factsOfImportedKindsDefs),
				rules.File("docs/examples/busy-week.of.yaml", factsOfImportedKindsFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
