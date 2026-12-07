// SPDX-License-Identifier: Apache-2.0

package link

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// LK5 of language/reference/link.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("link", func() {

	Describe(rules.Rule("LK5"), func() {
		const chainsBetweenTwoKinds = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Member:
			  is: Kind
			  definition: A person with a library card.

			hasBorrowed:
			  is: Link  # breaks LK5
			  from: Member
			  to: Book
			  reads: "{from} has borrowed {to}"
			  definition: The member took the book home on a loan.
			  chains: true
		`

		It("rejects chains between two kinds", func(ctx SpecContext) {
			library := rules.Defs(chainsBetweenTwoKinds)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("LK5",
				"LK5: hasBorrowed chains, so its to must be its from or a kind that extends it; it joins Member to Book",
			))
		})

		//
		// ---
		//

		const chainsFromAKindToAKindThatExtendsIt = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			ReferenceBook:
			  is: Kind
			  extends: Book
			  definition: A book that stays in the reading room.

			citesBook:
			  is: Link
			  from: Book
			  to: ReferenceBook
			  reads: "{from} cites {to}"
			  definition: The book refers to the reference book.
			  chains: true
		`

		It("accepts chains from a kind to a kind that extends it", func(ctx SpecContext) {
			library := rules.Defs(chainsFromAKindToAKindThatExtendsIt)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
