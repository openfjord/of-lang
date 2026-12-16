// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD10 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD10" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD10"), func() {
		const derivativeThatBecomesAUnionKind = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			PartnerLibrary:
			  is: Kind
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]

			everyMemberIsAReader:
			  is: Rule
			  type: derivative
			  says: Each member is a reader.
			  match:
			    - kind: { name: Member, as: $member }
			  derive:
			    - node: $member  # breaks KD10
			      becomes: Reader
		`

		It("rejects a derivative that becomes a union kind", func(ctx SpecContext) {
			library := rules.Defs(derivativeThatBecomesAUnionKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD10",
				"KD10: Reader is a union; becomes names one of its listed kinds",
			))
		})

		//
		// ---
		//

		const factOfAUnionKindDefs = `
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

			PartnerLibrary:
			  is: Kind
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]
		`

		const factOfAUnionKindFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Reader, Member, Loan, lentBook, borrowedBy]

			book/dune:
			  is: Fact
			  kind: Book

			reader/zoe:  # breaks KD10
			  is: Fact
			  kind: Reader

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

		It("rejects a fact of a union kind", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factOfAUnionKindDefs),
				rules.File("docs/examples/busy-week.of.yaml", factOfAUnionKindFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD10",
				"KD10: Reader is a union; a fact names one of its listed kinds",
			))
		})

		//
		// ---
		//

		const factOfAListedKindLinkedAsTheUnionDefs = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			PartnerLibrary:
			  is: Kind
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]

			reservesBook:
			  is: Link
			  from: Reader
			  to: Book
			  reads: "{from} reserves {to}"
			  definition: The reader asks the desk to keep the book for them.
		`

		const factOfAListedKindLinkedAsTheUnionFacts = `
			import:
			  - from: file:../../defs/library.of.yaml
			    use: [Book, Member, reservesBook]

			book/dune:
			  is: Fact
			  kind: Book

			member/ana:
			  is: Fact
			  kind: Member
			  links:
			    reservesBook: book/dune
		`

		It("accepts a fact of a listed kind linked as the union", func(ctx SpecContext) {
			library := rules.Pkg(
				rules.File(rules.DefsPath, factOfAListedKindLinkedAsTheUnionDefs),
				rules.File("docs/examples/busy-week.of.yaml", factOfAListedKindLinkedAsTheUnionFacts),
			)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
