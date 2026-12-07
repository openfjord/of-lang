// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD19 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD19" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD19"), func() {
		const unionWithACountOfALinkThatAListedKindCannotHave = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			hasBorrowed:
			  is: Link
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.

			PartnerLibrary:
			  is: Kind
			  definition: A library that borrows books from this one.

			Reader:
			  is: Kind
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]
			  links:
			    hasBorrowed: at most 3  # breaks KD19
		`

		It("rejects a union with a count of a link that a listed kind cannot have", func(ctx SpecContext) {
			library := rules.Defs(unionWithACountOfALinkThatAListedKindCannotHave)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD19",
				"KD19: Reader counts hasBorrowed, which starts at Member, and PartnerLibrary is not a Member",
			))
		})

		//
		// ---
		//

		const unionWithACountOfItsOwnLink = `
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
			  links:
			    reservesBook: at most 3

			reservesBook:
			  is: Link
			  from: Reader
			  to: Book
			  reads: "{from} reserves {to}"
			  definition: The reader asks the desk to keep the book for them.
		`

		It("accepts a union with a count of its own link", func(ctx SpecContext) {
			library := rules.Defs(unionWithACountOfItsOwnLink)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
