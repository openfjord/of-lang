// SPDX-License-Identifier: Apache-2.0

package kind

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule KD1 in language/reference/kind.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# breaks KD1" comment marks each line that the
// tool must report.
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

			nextTo:
			  is: Link
			  from: Shelf
			  to: Shelf
			  reads: "{from} is next to {to}"
			  definition: The shelf beside this shelf.
		`

		It("accepts a kind with a definition", func(ctx SpecContext) {
			library := rules.Defs(kindWithADefinition)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Pass())
		})
	})
})
