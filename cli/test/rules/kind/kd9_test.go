// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD9 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD9" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD9"), func() {
		const kindThatExtendsAUnion = `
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

			Student:
			  is: Kind  # breaks KD9
			  extends: Reader
			  definition: A reader who studies.
		`

		It("rejects a kind that extends a union", func(ctx SpecContext) {
			library := rules.Defs(kindThatExtendsAUnion)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD9",
				"KD9: Student extends Reader, which is a union; no kind extends a union",
			))
		})

		//
		// ---
		//

		const kindThatExtendsAListedKind = `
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

			Student:
			  is: Kind
			  extends: Member
			  definition: A member who studies.
		`

		It("accepts a kind that extends a listed kind", func(ctx SpecContext) {
			library := rules.Defs(kindThatExtendsAListedKind)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
