// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD26 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD26" comment marks each line that the
// tool must report.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD26"), func() {
		const unionWithTheMark = `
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
			  noFactsOfItsOwn: true  # breaks KD26
		`

		It("rejects a union with noFactsOfItsOwn", func(ctx SpecContext) {
			library := rules.Defs(unionWithTheMark)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD26",
				"KD26: Reader is a union, so it has no noFactsOfItsOwn; a union has no facts of its own",
			))
		})
	})
})
