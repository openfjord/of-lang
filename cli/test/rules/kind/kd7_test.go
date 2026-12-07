// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD7 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD7" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD7"), func() {
		const unionOfAKindAndAKindThatExtendsIt = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.

			Shelved:
			  is: Kind  # breaks KD7
			  definition: A thing on a shelf.
			  oneOf: [Book, ReferenceBook]
		`

		It("rejects a union of a kind and a kind that extends it", func(ctx SpecContext) {
			library := rules.Defs(unionOfAKindAndAKindThatExtendsIt)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD7",
				"KD7: Shelved lists ReferenceBook and Book, but ReferenceBook extends Book, so a thing would be two listed kinds",
			))
		})

		//
		// ---
		//

		const unionOfOneKind = `
			Member:
			  is: Kind
			  definition: A person with a library card.

			Reader:
			  is: Kind  # breaks KD7
			  definition: Anyone who can take a loan.
			  oneOf: [Member]
		`

		It("rejects a union of one kind", func(ctx SpecContext) {
			library := rules.Defs(unionOfOneKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD7",
				"KD7: oneOf of Reader lists one kind; a union lists two or more",
			))
		})

		//
		// ---
		//

		const unionThatListsALink = `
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

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, lentBook]  # breaks KD7
		`

		It("rejects a union that lists a link", func(ctx SpecContext) {
			library := rules.Defs(unionThatListsALink)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD7",
				"KD7: lentBook is a Link, not a Kind",
			))
		})

		//
		// ---
		//

		const unionOfTwoKinds = `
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
		`

		It("accepts a union of two kinds", func(ctx SpecContext) {
			library := rules.Defs(unionOfTwoKinds)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
