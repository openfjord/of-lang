// SPDX-License-Identifier: Apache-2.0

package fact

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FC6 in language/reference/fact.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks FC6" comment marks each line that the
// tool must report.
var _ = Describe("fact", func() {

	Describe(rules.Rule("FC6"), func() {
		const factThatDeclaresAFieldDefs = `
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

		const factThatDeclaresAFieldFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Member]

			member/ana:
			  is: Fact
			  definition: A reader.  # breaks FC6
			  kind: Member
		`

		It("rejects a fact that declares a field", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factThatDeclaresAFieldDefs),
				rules.File("docs/examples/busy-week.of.yaml", factThatDeclaresAFieldFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("FC6",
				"FL2: definition is not allowed here; a fact has is, kind, fields and links",
			))
		})

		//
		// ---
		//

		const factsWithKindsFieldsAndLinksDefs = `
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

		const factsWithKindsFieldsAndLinksFacts = `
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

		It("accepts facts with kinds, fields and links", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factsWithKindsFieldsAndLinksDefs),
				rules.File("docs/examples/busy-week.of.yaml", factsWithKindsFieldsAndLinksFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
