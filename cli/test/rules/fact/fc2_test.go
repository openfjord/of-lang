// SPDX-License-Identifier: Apache-2.0

package fact

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FC2 in language/reference/fact.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FC2" comment marks each line that the
// tool must report.
var _ = Describe("fact", func() {

	Describe(rules.Rule("FC2"), func() {
		const fieldThatTheKindDoesNotHaveDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.
			  fields:
			    title: { type: string }

			sequelOf:
			  is: Link
			  from: Book
			  to: Book
			  reads: "{from} is a sequel of {to}"
			  definition: The book that this book continues.
		`

		const fieldThatTheKindDoesNotHaveFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book]

			book/dune:
			  is: Fact
			  kind: Book
			  fields:
			    title: Dune
			    color: red  # breaks FC2
		`

		It("rejects a field that the kind does not have", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fieldThatTheKindDoesNotHaveDefs),
				rules.File("docs/examples/busy-week.of.yaml", fieldThatTheKindDoesNotHaveFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FC2",
				"FC2: color is not a field of Book",
			))
		})

		//
		// ---
		//

		const linkThatTheFileDoesNotImportDefs = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			referredBy:
			  is: Link
			  from: Member
			  to: Member
			  reads: "{from} was referred by {to}"
			  definition: The member who brought this member to the library.
		`

		const linkThatTheFileDoesNotImportFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member]

			member/ana:
			  is: Fact
			  kind: Member
			  links:
			    hasBorrowed: book/dune  # breaks FC2
		`

		It("rejects a link that the file does not import", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkThatTheFileDoesNotImportDefs),
				rules.File("docs/examples/busy-week.of.yaml", linkThatTheFileDoesNotImportFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FC2",
				"FC2: hasBorrowed is not a link that this file imports",
			))
		})

		//
		// ---
		//

		const linkThatTheKindCannotHaveDefs = `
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

		const linkThatTheKindCannotHaveFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book

			member/ana:
			  is: Fact
			  kind: Member
			  links:
			    lentBook: book/dune  # breaks FC2

			loan/1:
			  is: Fact
			  kind: Loan
			  links:
			    lentBook: book/dune
			    borrowedBy: member/ana
		`

		It("rejects a link that the kind cannot have", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, linkThatTheKindCannotHaveDefs),
				rules.File("docs/examples/busy-week.of.yaml", linkThatTheKindCannotHaveFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FC2",
				"FC2: lentBook starts at a Loan, so a Member cannot have it",
			))
		})

		//
		// ---
		//

		const fieldAndLinkOfABroaderKindDefs = `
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

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.

			ShortLoan:
			  is: Kind
			  extends: Loan
			  definition: A loan of one day.
		`

		const fieldAndLinkOfABroaderKindFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [ReferenceBook, ShortLoan, Member, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: ReferenceBook
			  fields:
			    title: Dune

			member/ana:
			  is: Fact
			  kind: Member

			loan/1:
			  is: Fact
			  kind: ShortLoan
			  links:
			    lentBook: book/dune
			    borrowedBy: member/ana
		`

		It("accepts a field and link of a broader kind", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, fieldAndLinkOfABroaderKindDefs),
				rules.File("docs/examples/busy-week.of.yaml", fieldAndLinkOfABroaderKindFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
