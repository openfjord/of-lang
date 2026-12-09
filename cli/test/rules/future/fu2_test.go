// SPDX-License-Identifier: Apache-2.0

package future

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/test/rules"
)

// Specs for rule FU2 in language/reference/future.md.
// Each It() runs of-lang on the YAML in the constant just above it.
// In that YAML, a "# warns" comment marks each line that the tool must
// report as a warning.
var _ = Describe("future", func() {

	Describe(rules.Rule("FU2"), func() {
		const placeholdersWithoutRequiredKeys = `
			Book:
			  is: Kind
			  definition: A title the library holds.

			Shelf:
			  is: Kind  # warns
			  future: true

			holdsBook:
			  is: Link  # warns
			  from: Shelf
			  to: Book
			  future: true
		`

		It("warns about placeholders without required keys", func(ctx SpecContext) {
			library := rules.Defs(placeholdersWithoutRequiredKeys)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.Warn(
				"warning KD1: Shelf needs definition:",
				"warning LK2: holdsBook needs definition:",
				"warning LK2: holdsBook needs reads:",
			))
		})

		//
		// ---
		//

		const statementWithoutRequiredKeys = `
			Shelf:
			  is: Kind  # breaks KD1
		`

		It("rejects a statement that is not future without required keys", func(ctx SpecContext) {
			library := rules.Defs(statementWithoutRequiredKeys)
			result := rules.Check(ctx, library)
			Expect(result).To(rules.BreakRule("KD1",
				"KD1: Shelf needs definition:",
			))
		})
	})
})
