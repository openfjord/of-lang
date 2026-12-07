// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// KD1 of language/reference/kind.md. The package of each case is a
// constant above the spec that runs it.
var _ = Describe("kind", func() {

	Describe(rules.Rule("KD1"), func() {
		const kindWithoutADefinition = `
			Shelf:
			  is: Kind  # breaks KD1
		`

		It("rejects a kind without a definition", func(ctx SpecContext) {
			library := rules.Defs(kindWithoutADefinition)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD1",
				"KD1: Shelf needs definition:",
			))
		})

		//
		// ---
		//

		const kindWithADefinition = `
			Shelf:
			  is: Kind
			  definition: A shelf in the reading room.
		`

		It("accepts a kind with a definition", func(ctx SpecContext) {
			library := rules.Defs(kindWithADefinition)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
