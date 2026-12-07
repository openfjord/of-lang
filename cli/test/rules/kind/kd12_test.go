// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD12 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD12" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD12"), func() {
		const unionThatExtendsAKind = `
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
			  is: Kind  # breaks KD12
			  definition: Anyone who can take a loan.
			  oneOf: [Member, PartnerLibrary]
			  extends: Book
		`

		It("rejects a union that extends a kind", func(ctx SpecContext) {
			library := rules.Defs(unionThatExtendsAKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD12",
				"KD12: Reader is a union, so it extends no kind",
			))
		})

		//
		// ---
		//

		const unionWithoutExtends = `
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

		It("accepts a union without extends", func(ctx SpecContext) {
			library := rules.Defs(unionWithoutExtends)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
